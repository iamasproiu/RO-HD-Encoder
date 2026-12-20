package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")

// ---- Taskbar progress (ITaskbarList3) ----

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var taskbar H

func taskbarList() H {
	if taskbar != 0 {
		return taskbar
	}
	call(ole, "CoInitializeEx", 0, 2)
	clsid := guid{0x56FDF344, 0xFD6D, 0x11d0, [8]byte{0x95, 0x8A, 0x00, 0x60, 0x97, 0xC9, 0xA0, 0x90}}
	iid := guid{0xea1afb91, 0x9e28, 0x4b86, [8]byte{0x90, 0xe9, 0x9e, 0x9f, 0x8a, 0x5e, 0xef, 0xaf}}
	var obj H
	if call(ole, "CoCreateInstance", ptr(&clsid), 0, 1, ptr(&iid), ptr(&obj)) != 0 || obj == 0 {
		return 0
	}
	method(obj, 3) // HrInit
	taskbar = obj
	return obj
}

// method calls slot n of a COM object's vtable.
func method(obj H, n int, args ...H) H {
	var vtbl H
	call(kernel, "RtlMoveMemory", ptr(&vtbl), obj, unsafe.Sizeof(vtbl))
	var fn H
	call(kernel, "RtlMoveMemory", ptr(&fn), vtbl+H(n)*unsafe.Sizeof(fn), unsafe.Sizeof(fn))
	r, _, _ := syscall.SyscallN(fn, append([]H{obj}, args...)...)
	return r
}

var lastTaskbar = -2

// taskbarState: 2 normal (green), 8 paused (yellow).
func taskbarState(state H) {
	if t := taskbarList(); t != 0 {
		method(t, 10, win, state)
	}
}

// taskbarProgress shows the export on the taskbar button: -1 hides it.
func taskbarProgress(p int) {
	if p == lastTaskbar {
		return
	}
	lastTaskbar = p
	t := taskbarList()
	if t == 0 {
		return
	}
	if p < 0 {
		method(t, 10, win, 0) // SetProgressState NOPROGRESS
		return
	}
	method(t, 10, win, 2) // NORMAL
	method(t, 9, win, H(max(1, p)), 100)
}

// ---- Notifications ----

type notifyIcon struct {
	Size                uint32
	Wnd                 H
	ID, Flags, Callback uint32
	Icon                H
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	BalloonIcon         H
}

var trayAdded bool

// notify shows a Windows notification (a toast on Windows 10 and 11) and
// flashes the taskbar button when the app is in the background.
func notify(title, text string) {
	n := notifyIcon{Wnd: win, ID: 1, Flags: 0x1 | 0x2 | 0x4 | 0x10, Callback: 0x8032, Icon: logo, BalloonIcon: logo, InfoFlags: 4 | 0x20}
	n.Size = uint32(unsafe.Sizeof(n))
	copy(n.Tip[:127], syscall.StringToUTF16("RO HD Encoder"))
	copy(n.Info[:255], syscall.StringToUTF16(text))
	copy(n.InfoTitle[:63], syscall.StringToUTF16(title))
	op := H(0) // NIM_ADD
	if trayAdded {
		op = 1 // NIM_MODIFY
	}
	if call(sh, "Shell_NotifyIconW", op, ptr(&n)) != 0 {
		trayAdded = true
	}
	runtime.KeepAlive(n)
	if w("GetForegroundWindow") != win {
		info := struct {
			Size         uint32
			Wnd          H
			Flags, Count uint32
			Timeout      uint32
		}{Wnd: win, Flags: 0x3 | 0xc, Count: 3}
		info.Size = uint32(unsafe.Sizeof(info))
		w("FlashWindowEx", ptr(&info))
	}
}
func removeTray() {
	if trayAdded {
		n := notifyIcon{Wnd: win, ID: 1}
		n.Size = uint32(unsafe.Sizeof(n))
		call(sh, "Shell_NotifyIconW", 2, ptr(&n))
	}
}

// ---- Shut down after the queue ----

var shutdownAfter bool

func shutdownPC() {
	cmd := exec.Command("shutdown.exe", "/s", "/t", "90", "/c", "RO HD Encoder a terminat exportul. Calculatorul se oprește în 90 de secunde.")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if cmd.Run() != nil {
		alert("Nu am putut programa oprirea calculatorului.")
		return
	}
	t, q := str("Oprire calculator"), str("Exportul s-a terminat. Calculatorul se oprește în 90 de secunde.\n\nApasă Anulare ca să rămână pornit.")
	if w("MessageBoxW", win, ptr(q), ptr(t), 0x31|0x40000) == 2 {
		c := exec.Command("shutdown.exe", "/a")
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		c.Run()
	}
	runtime.KeepAlive(t)
	runtime.KeepAlive(q)
}

// ---- Queue saved between runs ----

type savedItem struct {
	Job
	Done          bool
	Note, Elapsed string
}

func queueFile() string {
	if vault == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(vault), "queue.json")
}
func saveQueue() {
	f := queueFile()
	if f == "" {
		return
	}
	items := []savedItem{}
	for _, j := range queue {
		items = append(items, savedItem{j.Job, j.done, j.note, j.elapsed})
	}
	b, e := json.Marshal(items)
	if e != nil || os.MkdirAll(filepath.Dir(f), 0700) != nil {
		return
	}
	tmp := f + ".tmp"
	if os.WriteFile(tmp, b, 0600) == nil {
		os.Rename(tmp, f)
	}
}
func loadQueue() {
	f := queueFile()
	if f == "" {
		return
	}
	b, e := os.ReadFile(f)
	var items []savedItem
	if e != nil || json.Unmarshal(b, &items) != nil {
		return
	}
	for _, it := range items {
		if _, e := os.Stat(it.Path); e != nil {
			continue
		}
		if it.Tracks == nil {
			it.Tracks = map[string]string{}
		}
		if !it.Done && (it.VCodec == "" || strings.HasPrefix(it.Block, "HDR / Dolby")) {
			it.Job = rescan(it.Job) // saved by 0.14 or older: read codec, HDR and sound again
		}
		queue = append(queue, &item{Job: it.Job, done: it.Done, note: it.Note, elapsed: it.Elapsed})
	}
}

// ---- One window: files opened from Explorer go to the running app ----

const copyMagic = 0x524f4844 // "ROHD"

var pendingFiles []string

// forwardToRunning hands the command-line files to a window that is already
// open and reports whether this process should exit.
func forwardToRunning() bool {
	name := str("Local\\ROHDEncoderSingleInstance")
	_, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, ptr(name))
	runtime.KeepAlive(name)
	if err != syscall.Errno(183) { // ERROR_ALREADY_EXISTS
		return false
	}
	cls := str("ROHDEncoderMain")
	var other H
	for i := 0; i < 50 && other == 0; i++ {
		if other = w("FindWindowW", ptr(cls), 0); other == 0 {
			time.Sleep(100 * time.Millisecond)
		}
	}
	runtime.KeepAlive(cls)
	if other == 0 {
		return false
	}
	if len(os.Args) > 1 {
		data := syscall.StringToUTF16(strings.Join(os.Args[1:], "\x00"))
		cds := struct {
			Data H
			Size uint32
			Ptr  *uint16
		}{copyMagic, uint32(len(data) * 2), &data[0]}
		w("SendMessageW", other, 0x4a, 0, ptr(&cds))
		runtime.KeepAlive(data)
	}
	w("ShowWindow", other, 9)
	w("SetForegroundWindow", other)
	return true
}

// receiveFiles reads a WM_COPYDATA sent by forwardToRunning.
func receiveFiles(l H) []string {
	var cds struct {
		Data H
		Size uint32
		Ptr  H
	}
	call(kernel, "RtlMoveMemory", ptr(&cds), l, unsafe.Sizeof(cds))
	if cds.Data != copyMagic || cds.Size == 0 || cds.Size > 1<<20 {
		return nil
	}
	buf := make([]uint16, cds.Size/2)
	call(kernel, "RtlMoveMemory", ptr(&buf[0]), cds.Ptr, H(cds.Size))
	return strings.Split(strings.TrimRight(syscall.UTF16ToString(buf), "\x00"), "\x00")
}

// openPaths adds films now, or once the current export step is over.
func openPaths(paths []string) {
	clean := []string{}
	for _, p := range paths {
		if p = strings.Trim(p, "\" "); p != "" {
			clean = append(clean, p)
		}
	}
	if len(clean) == 0 {
		return
	}
	if busy || isSettings(page) {
		pendingFiles = append(pendingFiles, clean...)
		return
	}
	if page == 2 && !(len(clean) == 1 && isSub(clean[0])) {
		switchPage(0)
	}
	importFiles(clean)
}
func flushPending() {
	if len(pendingFiles) > 0 && !busy && !isSettings(page) {
		p := pendingFiles
		pendingFiles = nil
		openPaths(p)
	}
}

// ---- Open the export folder ----

func revealFile(path string) {
	p, verb := str("/select,\""+path+"\""), str("explorer.exe")
	if call(sh, "ShellExecuteW", win, 0, ptr(verb), ptr(p), 0, 1) <= 32 {
		alert("Nu am putut deschide folderul.")
	}
	runtime.KeepAlive(p)
	runtime.KeepAlive(verb)
}

// ---- Updates ----

var updateTag, updateURL string

type releaseInfo struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func latestRelease() (releaseInfo, error) {
	var r releaseInfo
	err := fetchJSON("https://api.github.com/repos/"+repo+"/releases/latest", &r)
	return r, err
}
func setupAsset(r releaseInfo) string {
	for _, a := range r.Assets {
		u, e := url.Parse(a.URL)
		if a.Name == "ROHD-Encoder-Setup.exe" && e == nil && u.Scheme == "https" && u.Host == "github.com" {
			return a.URL
		}
	}
	return ""
}

// backgroundUpdateCheck runs once at start; a newer version lights up the
// update button in the navigation pane.
func backgroundUpdateCheck() {
	go func() {
		time.Sleep(3 * time.Second)
		r, err := latestRelease()
		if err != nil || !newer(r.Tag, version) || setupAsset(r) == "" {
			return
		}
		events <- func() {
			updateTag, updateURL = r.Tag, setupAsset(r)
			redraw()
		}
		w("PostMessageW", win, 0x8031, 0, 0)
	}()
}

// installUpdate downloads the new installer, starts it and closes the app so
// the installer can replace it.
func installUpdate() {
	if busy || current != nil {
		alert("Așteaptă finalizarea exportului, apoi instalează actualizarea.")
		return
	}
	t, q := str("Actualizare RO HD Encoder"), str("Versiunea "+updateTag+" este disponibilă.\n\nO descarc și o instalez acum? Aplicația se închide și pornește din nou după instalare. Lista de filme rămâne salvată.")
	ok := w("MessageBoxW", win, ptr(q), ptr(t), 0x24) == 6
	runtime.KeepAlive(t)
	runtime.KeepAlive(q)
	if !ok {
		return
	}
	link, tag := updateURL, updateTag
	put(ui[31], "Descarc actualizarea "+tag+"…")
	async(func() func() {
		dest := filepath.Join(os.TempDir(), "ROHD-Encoder-Setup-"+strings.TrimPrefix(tag, "v")+".exe")
		err := download(link, dest)
		return func() {
			if err != nil {
				alert("Descărcarea a eșuat: " + err.Error())
				return
			}
			saveQueue()
			p := str(dest)
			if call(sh, "ShellExecuteW", win, 0, ptr(p), 0, 0, 1) <= 32 {
				alert("Nu am putut porni installerul. Îl găsești în " + dest)
				return
			}
			runtime.KeepAlive(p)
			w("DestroyWindow", win)
		}
	})
}
func download(link, dest string) error {
	c := &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 8 {
			return fmt.Errorf("redirecționare nesigură")
		}
		return nil
	}}
	req, e := http.NewRequest("GET", link, nil)
	if e != nil {
		return e
	}
	req.Header.Set("User-Agent", "RO-HD-Encoder/"+version)
	r, e := c.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s", r.Status)
	}
	f, e := os.Create(dest + ".part")
	if e != nil {
		return e
	}
	n, e := io.Copy(f, io.LimitReader(r.Body, 200<<20))
	if ce := f.Close(); e == nil {
		e = ce
	}
	if e == nil && n < 1<<20 {
		e = fmt.Errorf("fișier incomplet")
	}
	if e != nil {
		os.Remove(dest + ".part")
		return e
	}
	os.Remove(dest)
	return os.Rename(dest+".part", dest)
}

func isSettings(p int) bool { return p == 1 || p >= 3 && p <= 6 }

var audioKeys []int

// chooseFolder shows the Windows folder picker; "" when cancelled.
func chooseFolder(prompt string) string {
	call(ole, "CoInitializeEx", 0, 2)
	title := str(prompt)
	name := make([]uint16, 260)
	info := struct {
		Owner, Root H
		Name, Title *uint16
		Flags       uint32
		Callback    H
		Param       H
		Image       int32
	}{Owner: win, Name: &name[0], Title: title, Flags: 0x1 | 0x40} // BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE
	list := call(sh, "SHBrowseForFolderW", ptr(&info))
	runtime.KeepAlive(title)
	runtime.KeepAlive(name)
	if list == 0 {
		return ""
	}
	defer call(ole, "CoTaskMemFree", list)
	buf := make([]uint16, 32768)
	if call(sh, "SHGetPathFromIDListEx", list, ptr(&buf[0]), H(len(buf)), 0) == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
