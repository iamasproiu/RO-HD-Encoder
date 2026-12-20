package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type H = uintptr

var u = syscall.NewLazyDLL("user32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var sh = syscall.NewLazyDLL("shell32.dll")

func call(d *syscall.LazyDLL, n string, a ...H) H { v, _, _ := d.NewProc(n).Call(a...); return v }
func w(n string, a ...H) H                        { return call(u, n, a...) }

// Keep native buffer addresses stable across stack growth during callbacks.
var heapPointer = func(p unsafe.Pointer) H { return H(p) }

func ptr[T any](p *T) H { return heapPointer(unsafe.Pointer(p)) }
func str(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func msg(h, m, a, b H) H { return w("SendMessageW", h, m, a, b) }
func put(h H, s string)  { p := str(s); w("SetWindowTextW", h, ptr(p)); runtime.KeepAlive(p) }
func get(h H) string {
	b := make([]uint16, w("GetWindowTextLengthW", h)+1)
	w("GetWindowTextW", h, H(len(b)), ptr(&b[0]))
	return strings.TrimSpace(syscall.UTF16ToString(b))
}
func alert(s string) {
	p, t := str(s), str("RO HD Encoder")
	w("MessageBoxW", win, ptr(p), ptr(t), 0x40)
	runtime.KeepAlive(p)
	runtime.KeepAlive(t)
}

var win, inst, font, back, panel, logo H
var ui = map[int]H{}

// placed keeps each child control's position at 100 % for rescale.
var placed = map[H][4]int{}

func ctrl(id int, cl, s string, style H, x, y, width, height int) H {
	c, t := str(cl), str(s)
	h := w("CreateWindowExW", 0, ptr(c), ptr(t), style|0x50000000, H(px(x)), H(px(y)), H(px(width)), H(px(height)), win, H(id), inst, 0)
	placed[h] = [4]int{x, y, width, height}
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	if id != 0 {
		ui[id] = h
	}
	msg(h, 0x30, font, 1)
	// Dark scroll bars and drop-down lists (Windows 10 1809 and later).
	theme := "DarkMode_Explorer"
	if cl == "COMBOBOX" {
		theme = "DarkMode_CFD"
	}
	tp := str(theme)
	call(syscall.NewLazyDLL("uxtheme.dll"), "SetWindowTheme", h, ptr(tp), 0)
	runtime.KeepAlive(tp)
	return h
}
func edit(id int, x, y, width, height int, extra H) {
	ctrl(id, "EDIT", "", 0x10000|extra, x, y, width, height)
	msg(ui[id], 0xd3, 3, H(px(7))|H(px(7))<<16)
}
func combo(id int, x, y, width int, choices ...string) {
	h := ctrl(id, "COMBOBOX", "", 0x211003, x, y, width, 300)
	for _, v := range choices {
		add(h, 0x143, v)
	}
	msg(h, 0x14e, 0, 0)
}
func add(h, m H, v string) { p := str(v); msg(h, m, 0, ptr(p)); runtime.KeepAlive(p) }
func choice(id int) int    { return int(int32(msg(ui[id], 0x147, 0, 0))) }

type item struct {
	Job
	note    string
	done    bool
	elapsed string
}

var queue []*item
var selected = -1
var tracks []string
var busy, halt, loading, allowMissing bool
var next int
var startTime time.Time
var counter clockView
var previewing bool
var current *item
var events = make(chan func(), 4)

func async(work func() func()) {
	busy = true
	redraw()
	for id, h := range ui {
		if id != 30 && id != 31 {
			w("EnableWindow", h, 0)
		}
	}

	go func() {
		var finish func()
		defer func() {
			if e := recover(); e != nil {
				finish = func() { alert(fmt.Sprint(e)) }
			}
			events <- func() {
				busy = false
				redraw()
				for id, h := range ui {
					if id != 30 {
						w("EnableWindow", h, 1)
					}
				}

				put(ui[31], "")
				if finish != nil {
					finish()
				}
				flushPending()
			}
			w("PostMessageW", win, 0x8031, 0, 0)
		}()
		finish = work()
	}()
}
func save() {
	if page != 2 || loading || busy || selected < 0 {
		return
	}
	j := queue[selected]
	if v := get(ui[10]); v != "" {
		j.Name = v
	}
	if v := get(ui[11]); v != "" {
		j.Year = v
	}
	repair(&j.Job)
	j.Title = get(ui[12])
	j.Desc = get(ui[13])
	j.Genre = get(ui[14])
	if k := choice(15); k >= 0 && k < len(tracks) {
		j.Sub = tracks[k]
	}
	j.Encoding = []string{"", "utf8", "1250"}[max(0, choice(16))]
	if k := choice(21); k >= 0 && k < len(audioKeys) {
		j.Audio = audioKeys[k]
		j.AudioChannels, j.AudioKbps = 0, j.AudioRates[j.Audio]
		// Label: "LANG Title · codec · layout[ Atmos]".
		parts := strings.Split(j.AudioTracks[fmt.Sprintf("#%d", j.Audio)], " · ")
		layout := parts[len(parts)-1]
		j.Atmos = strings.HasSuffix(layout, " Atmos")
		layout = strings.TrimSuffix(layout, " Atmos")
		if len(parts) >= 3 {
			j.AudioCodec = parts[len(parts)-2]
		}
		j.AudioChannels = map[string]int{"mono": 1, "stereo": 2, "5.1": 6, "7.1": 8}[layout]
		if j.AudioChannels == 0 {
			fmt.Sscanf(layout, "%d", &j.AudioChannels)
		}
		j.CopyAudio = j.AudioCodec == "aac" && j.AudioChannels == 2
	}
}
func reason(j *item) string {
	switch {
	case j.done:
		return "Salvat"
	case blocked(j) != "":
		return blocked(j)
	case j.Sub == "":
		return "Alege subtitrarea"
	case j.Year != "" && !validYear.MatchString(j.Year):
		return "Verifică titlul și anul"
	case !allowMissing && msg(ui[19], 0xf0, 0, 0) == 1 && (j.Title == "" || j.Desc == ""):
		return "Date RO lipsă"
	}
	return ""
}
func show(i int) {
	loading = true
	defer func() { loading = false }()
	selected = i
	j := &item{}
	if i >= 0 {
		j = queue[i]
		repair(&j.Job)
	}
	for k, s := range []string{j.Name, j.Year, j.Title, j.Desc, j.Genre} {
		put(ui[10+k], s)
	}
	tracks = []string{""}
	for k := range j.Tracks {
		tracks = append(tracks, k)
	}
	sort.Strings(tracks[1:])
	h := ui[15]
	msg(h, 0x14b, 0, 0)
	idx := 0
	for n, k := range tracks {
		s := j.Tracks[k]
		if strings.HasPrefix(k, "#") {
			tmp := j.Job
			tmp.Sub = k
			s = subtitleLabel(tmp) + "   " + s
		}
		if n == 0 {
			s = "Alege subtitrarea…"
		}
		if k == j.Sub {
			idx = n
		}
		add(h, 0x143, s)
	}
	msg(h, 0x14e, H(idx), 0)
	msg(ui[16], 0x14e, H(map[string]int{"utf8": 1, "1250": 2}[j.Encoding]), 0)
	// Audio tracks, in stream order.
	msg(ui[21], 0x14b, 0, 0)
	audioKeys = audioKeys[:0]
	for k := range j.AudioTracks {
		var n int
		fmt.Sscanf(k, "#%d", &n)
		audioKeys = append(audioKeys, n)
	}
	sort.Ints(audioKeys)
	pick := 0
	for i, n := range audioKeys {
		add(ui[21], 0x143, j.AudioTracks[fmt.Sprintf("#%d", n)])
		if n == j.Audio {
			pick = i
		}
	}
	if len(audioKeys) == 0 {
		add(ui[21], 0x143, "Fără sunet")
	}
	msg(ui[21], 0x14e, H(pick), 0)
	put(ui[32], j.Info+"   "+j.note)
}
func refresh() { saveQueue(); redraw() }
func meta(j *item, key string) {
	defer func() {
		if e := recover(); e != nil {
			j.note = fmt.Sprint(e)
		}
	}()
	j.Job = metadata(j.Job, key)
	j.note = ""
}
func importFiles(paths []string) {
	if isSettings(page) {
		return
	}
	if len(paths) == 0 {
		return
	}
	save()
	if len(paths) == 1 && isSub(paths[0]) {
		if selected < 0 {
			alert("Alege întâi filmul.")
			return
		}
		j := queue[selected]
		j.Tracks[paths[0]] = filepath.Base(paths[0])
		j.Sub = paths[0]
		j.note = ""
		show(selected)
		refresh()
		return
	}
	ff = tool("ffmpeg")
	probe = tool("ffprobe")
	if ff == "" || probe == "" {
		alert("Lipsesc FFmpeg sau FFprobe. Pune ambele executabile în folderul aplicației sau reinstalează RO HD Encoder.")
		return
	}
	key := tmdbKey(savedKey)
	osk := osKey(savedOSKey)
	start := autoStart
	autoStart = false
	put(ui[31], "Analizez filmele…")
	async(func() func() {
		var items []*item
		seen := map[string]bool{}
		for _, j := range queue {
			seen[strings.ToLower(j.Path)] = true
		}
		for _, p := range paths {
			if seen[strings.ToLower(p)] || isSub(p) {
				continue
			}
			seen[strings.ToLower(p)] = true
			if st, e := os.Stat(p); e != nil || st.IsDir() {
				continue
			}
			j := &item{Job: scan(p)}
			if autoWiki && (j.Year != "" || j.Episode > 0) && j.Block == "" {
				meta(j, key)
			}
			defer func(j *item, p string) {
				// No Romanian subtitle with the film: look on OpenSubtitles.
				if j.Sub == "" && j.Block == "" && !opts.NoAutoSubs && osk != "" {
					fetchOnline(j, osk)
				}
			}(j, p)
			for _, s := range paths {
				if isSub(s) {
					stem := strings.TrimSuffix(p, filepath.Ext(p))
					base := strings.TrimSuffix(s, filepath.Ext(s))
					if strings.EqualFold(base, stem) || strings.EqualFold(base, stem+".ro") {
						j.Tracks[s] = filepath.Base(s)
						if strings.EqualFold(base, stem+".ro") {
							j.Sub = s
						}
					}
				}
			}
			items = append(items, j)
		}
		return func() {
			if len(items) > 0 {
				idx := len(queue)
				queue = append(queue, items...)
				show(idx)
			}
			refresh()
			if start {
				// Watched folder: export now (after this import releases the UI).
				events <- startQueue
				w("PostMessageW", win, 0x8031, 0, 0)
			}
		}
	})
}
func isSub(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".srt", ".ass", ".ssa", ".vtt":
		return true
	}
	return false
}
func choose(sub bool) []string {
	type ofn struct {
		Size                           uint32
		Owner, Inst                    H
		Filter, Custom                 *uint16
		Max, Index                     uint32
		File                           *uint16
		N                              uint32
		Title                          *uint16
		T                              uint32
		Dir, Caption                   *uint16
		Flags                          uint32
		Off, Ext                       uint16
		Def                            *uint16
		Data, Hook, Template, Reserved H
		R, F                           uint32
	}
	b := make([]uint16, 65536)
	f := "Filme|*.mkv;*.mp4;*.avi;*.mov;*.ts;*.m4v;*.webm|"
	flags := uint32(0x81808 | 0x200)
	if sub {
		f = "Subtitrări|*.srt;*.ass;*.ssa;*.vtt|"
		flags &^= 0x200
	}
	filter := syscall.StringToUTF16(f)
	for i, c := range filter {
		if c == '|' {
			filter[i] = 0
		}
	}
	o := ofn{Owner: win, Filter: &filter[0], File: &b[0], N: uint32(len(b)), Flags: flags, Index: 1}
	o.Size = uint32(unsafe.Sizeof(o))
	ok := call(syscall.NewLazyDLL("comdlg32.dll"), "GetOpenFileNameW", ptr(&o))
	runtime.KeepAlive(o)
	if ok == 0 {
		return nil
	}
	parts := []string{}
	for len(b) > 0 && b[0] != 0 {
		n := 0
		for b[n] != 0 {
			n++
		}
		parts = append(parts, syscall.UTF16ToString(b[:n]))
		b = b[n+1:]
	}
	if len(parts) < 2 {
		return parts
	}
	for i := 1; i < len(parts); i++ {
		parts[i] = filepath.Join(parts[0], parts[i])
	}
	return parts[1:]
}
func execute(j *item, preview bool) {
	percent = 0
	current = j
	startTime = time.Now()
	previewing = preview
	counter = clockAt(startTime, startTime, j.Duration, "")
	status("Pregătire…")
	applyOptions(&j.Job)
	if preview {
		previewItem = j
	}
	async(func() (finish func()) {
		var result, err string
		defer func() {
			if x := recover(); x != nil {
				err = fmt.Sprint(x)
			}
			finish = func() {
				current = nil
				paused = false
				if err != "" {
					j.note = err
					if !preview {
						runFailed++
					}
					if !halt {
						alert(err)
					}
				} else if preview {
					img, info, _ := strings.Cut(result, "\n")
					b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(img, "data:image/jpeg;base64,"))
					if e == nil {
						openImage(b, info)
					}
				} else {
					runDone++
					j.done = true
					j.elapsed = hhmmss(int(time.Since(startTime).Seconds()))
					dest, extra, _ := strings.Cut(result, "\n")
					j.note = extra
					record(j, dest, int(time.Since(startTime).Seconds()), extra)
				}
				show(selected)
				refresh()
				if halt {
					allowMissing = false
				}
				if !preview && !halt {
					advance()
				}
			}
		}()
		action := "encode"
		if preview {
			action = "preview"
		}
		result = api(Request{Action: action, J: j.Job}).(string)
		return
	})
}
func advance() {
	for next < len(queue) {
		i := next
		next++
		if reason(queue[i]) == "" {
			show(i)
			refresh()
			execute(queue[i], false)
			return
		}
	}
	allowMissing = false
	refresh()
	if runDone+runFailed > 0 {
		text := fmt.Sprintf("%d filme salvate în folderul RO HD.", runDone)
		if runDone == 1 {
			text = "Filmul a fost salvat în folderul RO HD."
		}
		if runFailed > 0 {
			text += fmt.Sprintf(" %d cu erori.", runFailed)
		}
		notify("Export finalizat", text)
		taskbarProgress(-1)
		if runDone > 0 {
			switchPage(7) // the report of this run
		}
		ok := runDone > 0
		runDone, runFailed = 0, 0
		if shutdownAfter && ok {
			shutdownAfter = false
			redraw()
			shutdownPC()
		}
	}
}

var runDone, runFailed int
var previewItem *item

// previewStep moves the preview window to another cue (arrows, PageUp/Down).
func previewStep(d int) {
	if busy || previewItem == nil {
		return
	}
	previewItem.Cue += d
	halt = false
	execute(previewItem, true)
}
func action(id, code int) {
	if id >= 10 && id <= 20 && id != 15 {
		return
	}
	if id == 30 && code == 0 {
		halt, paused = true, false
		api(Request{Action: "stop"})
		return
	}
	if busy || loading {
		return
	}
	if id == 15 && code == 1 {
		save()
		refresh()
		return
	}
	if code != 0 {
		return
	}
	save()
	switch id {
	case 2:
		importFiles(choose(false))
	case 3:
		if selected >= 0 {
			queue = append(queue[:selected], queue[selected+1:]...)
			show(min(selected, len(queue)-1))
			refresh()
		}
	case 4:
		subtitleMenu()
	case 5:
		if selected >= 0 {
			j := queue[selected]
			key := tmdbKey(savedKey)

			copyJob := *j
			async(func() func() { meta(&copyJob, key); return func() { *j = copyJob; show(selected); refresh() } })
		}
	case 6:
		if selected >= 0 {
			j := queue[selected]
			if j.Sub == "" || blocked(j) != "" {
				alert("Verifică sursa și subtitrarea.")
				return
			}
			halt = false
			execute(j, true)
		}
	case 7:
		allowMissing = false
		missing := 0
		ready := 0
		for _, j := range queue {
			switch reason(j) {
			case "Date RO lipsă":
				missing++
			case "":
				ready++
			}
		}
		if missing > 0 {
			txt := str(fmt.Sprintf("Pentru %d filme lipsesc datele în română.\n\nDa  –  Include și aceste filme fără metadatele lipsă.\nNu  –  Procesează doar filmele complete.\nAnulare  –  Revino la listă.", missing))
			title := str("Metadate în română")
			res := w("MessageBoxW", win, ptr(txt), ptr(title), 0x123)
			runtime.KeepAlive(txt)
			runtime.KeepAlive(title)
			if res == 2 {
				return
			}
			if res == 6 {
				allowMissing = true
			} else if ready == 0 {
				switchPage(2)
				return
			}
		}
		refresh()
		for _, j := range queue {
			if reason(j) == "" {
				halt = false
				next = 0
				runMark = len(history)
				advance()
				return
			}
		}
		alert("Niciun film pregătit. Verifică subtitrarea, anul și datele în română.")
	}
}

type rect struct{ L, T, R, B int32 }

func rgb(hex H) H   { return hex>>16 | hex&0xff00 | (hex&255)<<16 }
func brush(hex H) H { return call(g, "CreateSolidBrush", rgb(hex)) }

var faces = map[bool]string{}

// uiFace prefers Segoe UI Variable (Windows 11) and falls back to Segoe UI.
func uiFace(display bool) string {
	if f, ok := faces[display]; ok {
		return f
	}
	want := "Segoe UI Variable Text"
	if display {
		want = "Segoe UI Variable Display"
	}
	f := "Segoe UI"
	if hasFace(want) {
		f = want
	}
	faces[display] = f
	return f
}

var installed = map[string]bool{}

// hasFace reports whether GDI really has this font (it substitutes silently).
func hasFace(want string) bool {
	if v, ok := installed[want]; ok {
		return v
	}
	p := str(want)
	probe := call(g, "CreateFontW", ^H(15), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, ptr(p))
	runtime.KeepAlive(p)
	dc := w("GetDC", 0)
	prev := call(g, "SelectObject", dc, probe)
	buf := make([]uint16, 64)
	call(g, "GetTextFaceW", dc, 64, ptr(&buf[0]))
	call(g, "SelectObject", dc, prev)
	w("ReleaseDC", 0, dc)
	call(g, "DeleteObject", probe)
	installed[want] = syscall.UTF16ToString(buf) == want
	return installed[want]
}

// iconFont: Segoe Fluent Icons on Windows 11, Segoe MDL2 Assets on Windows 10.
func iconFont(size H) H {
	face := "Segoe MDL2 Assets"
	if hasFace("Segoe Fluent Icons") {
		face = "Segoe Fluent Icons"
	}
	p := str(face)
	v := call(g, "CreateFontW", ^(size - 1), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, ptr(p))
	runtime.KeepAlive(p)
	return v
}
func makefont(size, weight H) H {
	p := str(uiFace(size >= H(px(20))))
	v := call(g, "CreateFontW", ^(size - 1), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, ptr(p))
	runtime.KeepAlive(p)
	return v
}
func proc(h, m, a, b H) H {
	switch m {
	case 0x111:
		if win != 0 {
			action(int(a&65535), int(a>>16))
		}
		return 0
	case 15:
		if win != 0 {
			canvas(h)
			return 0
		}
	case 20:
		return 1
	case 0x200:
		id := hit(b)
		if hover != id {
			hover = id
			redraw()
		}
		if id != 0 {
			w("SetCursor", w("LoadCursorW", 0, 32649))
		}
		return 0
	case 0x205:
		if page == 0 && !busy {
			if id := hit(b); id >= 100 {
				click(id)
				click(4)
			}
		}
		return 0
	case 0x202:
		id := hit(b)
		click(id)
		return 0
	case 0x20a:
		if page == 0 && len(queue) > 5 {
			if int16(a>>16) > 0 {
				click(44)
			} else {
				click(45)
			}
		}
		return 0
	case 0x138, 0x133, 0x134:
		call(g, "SetTextColor", a, rgb(white))
		if m == 0x138 {
			call(g, "SetBkColor", a, rgb(bg))
			return back
		}
		call(g, "SetBkColor", a, rgb(field))
		return panel
	case 0x2e0:
		if h == win && win != 0 {
			var r rect
			call(syscall.NewLazyDLL("kernel32.dll"), "RtlMoveMemory", ptr(&r), b, 16)
			rescale(a&0xffff, &r)
		}
		return 0
	case 0x8031:
		(<-events)()
		return 0
	case 0x113:
		if a == 2 {
			watchTick()
			return 0
		}
		if current != nil && paused {
			return 0
		}
		if current != nil {
			s := api(Request{Action: "status"}).(string)
			counter = clockAt(startTime, time.Now(), current.Duration, s)
			if testingSpeed {
				counter.Remaining = "Test NVENC"
				counter.Finish = "—"
			} else if previewing {
				counter.Remaining = "Previzualizare"
				counter.Finish = "—"
				counter.Percent = 0
			}
			percent = counter.Percent
			if !previewing {
				taskbarProgress(percent)
			}
			redraw()
		} else {
			taskbarProgress(-1)
		}
		return 0
	case 0x4a:
		openPaths(receiveFiles(b))
		return 1
	case 0x233:
		n := call(sh, "DragQueryFileW", a, 0xffffffff, 0, 0)
		var paths []string
		for i := H(0); i < n; i++ {
			buf := make([]uint16, 32768)
			call(sh, "DragQueryFileW", a, i, ptr(&buf[0]), 32768)
			paths = append(paths, syscall.UTF16ToString(buf))
		}
		call(sh, "DragFinish", a)
		if page == 0 || page == 2 && len(paths) == 1 && isSub(paths[0]) {
			openPaths(paths)
		}
		return 0
	case 16:
		if busy {
			alert("Așteaptă finalizarea operației sau apasă Oprește.")
			return 0
		}
		save()
		saveQueue()
	case 2:
		removeTray()
		w("PostQuitMessage", 0)
		return 0
	}
	return w("DefWindowProcW", h, m, a, b)
}

type class struct {
	Style                         uint32
	Proc                          H
	Extra, Wnd                    int32
	Instance, Icon, Cursor, Brush H
	Menu, Name                    *uint16
}

func register(name string, fn func(H, H, H, H) H) *uint16 {
	p := str(name)
	c := class{Proc: syscall.NewCallback(fn), Instance: inst, Icon: logo, Cursor: w("LoadCursorW", 0, 32512), Brush: back, Name: p}
	w("RegisterClassW", ptr(&c))
	runtime.KeepAlive(c)
	return p
}

// create opens a window with a client area of width × height device pixels,
// centred on the screen's work area.
func create(name *uint16, title string, parent H, width, height int) H {
	p := str(title)
	style := H(0x2ca0000)
	width, height = adjust(style, width, height)
	var area rect
	w("SystemParametersInfoW", 0x30, 0, ptr(&area), 0)
	x := int(area.L) + max(0, (int(area.R-area.L)-width)/2)
	y := int(area.T) + max(0, (int(area.B-area.T)-height)/2)
	h := w("CreateWindowExW", 0, ptr(name), ptr(p), style, H(x), H(y), H(width), H(height), parent, 0, inst, 0)
	runtime.KeepAlive(p)
	runtime.KeepAlive(name)
	styleWindow(h)
	setIcons(h)
	return h
}
func main() {
	runtime.LockOSThread()
	inst = call(syscall.NewLazyDLL("kernel32.dll"), "GetModuleHandleW", 0)
	if forwardToRunning() {
		return
	}
	enableDPI()
	logo = w("LoadImageW", inst, 1, 1, 0, 0, 0x40)
	back = brush(bg)
	panel = brush(field)
	font = makefont(H(px(15)), 400)
	win = create(register("ROHDEncoderMain", proc), "RO HD Encoder   •   "+version, 0, px(winW), px(winH))
	if win == 0 {
		alert("Fereastra nu a putut fi creată.")
		return
	}
	previewClass = register("ROHDFrame", previewProc)
	// Find Netflix Sans without delaying the first paint.
	go func() {
		f := subtitleFont()
		events <- func() {
			fontStatus = f.Face
			if f.Path != "" {
				fontStatus += " (" + f.Where + ")"
			}
			redraw()
		}
		w("PostMessageW", win, 0x8031, 0, 0)
	}()
	initUI()
	loadKey()
	loadOSKey()
	loadPreferences()
	loadHistory()
	ff, probe = tool("ffmpeg"), tool("ffprobe")
	loadQueue()
	if len(queue) > 0 {
		show(0)
	} else {
		show(-1)
	}
	refresh()
	openPaths(os.Args[1:])
	backgroundUpdateCheck()
	call(sh, "DragAcceptFiles", win, 1)
	w("SetTimer", win, 1, 600, 0)
	w("SetTimer", win, 2, 15000, 0) // watched folder
	w("ShowWindow", win, 5)
	w("UpdateWindow", win)
	var data [8]uint64
	for int32(w("GetMessageW", ptr(&data), 0, 0, 0)) > 0 {
		if data[1]&0xffffffff == 0x100 && keyboard(H(data[2])) {
			continue
		}
		if w("IsDialogMessageW", win, ptr(&data)) == 0 {
			w("TranslateMessage", ptr(&data))
			w("DispatchMessageW", ptr(&data))
		}
	}
}

var fontStatus string
var previewClass *uint16
var pixels []byte
var bitmap [10]uint32
var pw, ph, photo H

func openImage(data []byte, info string) {
	im, e := jpeg.Decode(bytes.NewReader(data))
	if e != nil {
		alert(e.Error())
		return
	}
	if photo != 0 {
		w("DestroyWindow", photo)
	}
	x, y := im.Bounds().Dx(), im.Bounds().Dy()
	pixels = make([]byte, x*y*4)
	for j := 0; j < y; j++ {
		for i := 0; i < x; i++ {
			r, g, b, _ := im.At(i, j).RGBA()
			k := (j*x + i) * 4
			pixels[k] = byte(b >> 8)
			pixels[k+1] = byte(g >> 8)
			pixels[k+2] = byte(r >> 8)
		}
	}
	bitmap = [10]uint32{40, uint32(x), uint32(-y), 32<<16 | 1}
	pw = H(min(x, px(920)))
	ph = pw * H(y) / H(x)
	if ph > H(px(540)) {
		ph = H(px(540))
		pw = ph * H(x) / H(y)
	}
	title := "RO HD   ·   Previzualizare"
	if p := strings.SplitN(info, "/", 3); len(p) == 3 {
		title = "Replica " + p[0] + " din " + p[1] + "   ·   " + p[2] + "   ·   ← → altă replică   ·   PgUp PgDn salt 25"
	}
	photo = create(previewClass, title, win, int(pw), int(ph))
	w("ShowWindow", photo, 5)
}
func previewProc(h, m, a, b H) H {
	if m == 15 && len(pixels) > 0 {
		var ps [12]uint64
		dc := w("BeginPaint", h, ptr(&ps))
		call(g, "SetStretchBltMode", dc, 4)
		call(g, "StretchDIBits", dc, 0, 0, pw, ph, 0, 0, H(bitmap[1]), H(-bitmap[2]), ptr(&pixels[0]), ptr(&bitmap), 0, 0xcc0020)
		w("EndPaint", h, ptr(&ps))
		return 0
	}
	if m == 2 {
		photo = 0
		pixels = nil
	}
	return w("DefWindowProcW", h, m, a, b)
}
