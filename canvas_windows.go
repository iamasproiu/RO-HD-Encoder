package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var page, hover, focus, percent int
var zones []tile
var fonts = map[int]H{}

func redraw() {
	if win != 0 {
		w("InvalidateRect", win, 0, 0)
	}
}
func switchPage(p int) {
	page = p
	focus = 0
	hover = 0
	for _, id := range []int{10, 11, 12, 13, 14, 15, 16, 20, 21, 22} {
		show := 0
		if (p == 4 && (id == 20 || id == 22)) || (p == 2 && id != 20 && id != 22) {
			show = 5
		}
		w("ShowWindow", ui[id], H(show))
	}
	w("SetFocus", win)
	redraw()
}
func state() screen {
	s := screen{Wiki: autoWiki, Clock: counter, KeySaved: savedKey != "", Builtin: builtinKey != "", HasSeed: len(seed) > 0, Page: page, Count: len(queue), Busy: busy, Running: current != nil, Hover: hover, Focus: focus, Status: get(ui[31]), Preset: max(0, choice(17)), Size: max(0, choice(18)), Require: msg(ui[19], 0xf0, 0, 0) == 1, Percent: percent, Font: fontStatus, Version: version, Codec: codec, Shutdown: shutdownAfter, Update: strings.TrimPrefix(updateTag, "v"), Offset: offsetLabel(0), SizeCap: opts.SizeCap, OutDir: opts.OutDir, Tidy: opts.Tidy, Dialog: opts.Dialog, SubHigh: opts.SubHigh, SubYellow: opts.SubYellow, SubBox: opts.SubBox, ToSDR: opts.HDRToSDR, Surround: !opts.NoSurround, Res720: opts.Res720, SoftSub: opts.SoftSub, AutoSync: !opts.NoAutoSync, AutoSubs: !opts.NoAutoSubs, WatchDir: opts.WatchDir, NameStyle: max(0, indexOf(nameStyles, opts.NameStyle)), Paused: paused, OSKeySaved: savedOSKey != "", OSBuiltin: builtinOSKey != ""}
	s.NameExample = filename(Job{Path: "Interstellar.2014.mkv", Name: "Interstellar", Year: "2014", NameStyle: opts.NameStyle})
	if page == 7 {
		historyView(&s)
	}
	if selected >= 0 {
		j := queue[selected]
		s.First = selected / perPage * perPage
		s.HasSub = j.Sub != "" && blocked(j) == ""
		s.Source = filepath.Base(j.Path)
		s.Info = j.note
		s.Output = filename(j.Job)
		s.Track = subtitleLabel(j.Job)
		s.Embedded = strings.HasPrefix(j.Sub, "#")
		s.SelectedName = displayName(j.Job)
		s.SelectedInfo = j.Info
		s.Video = strings.ReplaceAll(j.Info, " · ", "  ·  ")
		s.Runtime = runtimeLabel(j.Duration)
		if s.Runtime == "" {
			s.Runtime = "Necunoscută"
		}
		s.Done = j.done
		s.Offset = offsetLabel(j.Offset)
		preview := j.Job
		applyOptions(&preview)
		s.Output = filename(j.Job)
		if preview.OutDir != "" {
			s.Output = outputPath(preview)
		}
		if mb := estimateMB(preview); mb > 0 {
			s.Estimate = "cel mult " + sizeLabel(mb)
			if preview.SizeCap > 0 {
				s.Estimate = "aproximativ " + sizeLabel(mb)
			}
			if st, e := os.Stat(j.Path); e == nil {
				s.Estimate += "  ·  original " + sizeLabel(int(st.Size()/1000000))
			}
		} else {
			s.Estimate = "Necunoscută"
		}
		s.Block = blockReason(preview)
		s.SrcBadges, s.OutBadges = badges(preview)
		s.NameExample = filename(preview)
		if s.Block != "" {
			s.Info = s.Block
		} else if j.Sub == "" {
			s.Info = "Adaugă un SRT sau alege o pistă din Detalii."
		} else if s.Info == "" && reason(j) == "Date RO lipsă" {
			s.Info = "Lipsesc metadatele RO. Le poți completa în Detalii."
		} else if s.Info == "" && j.Year == "" {
			s.Info = "An necunoscut. Îl poți adăuga în Detalii."
		}
		if s.Info == "" && j.Sub != "" {
			s.Info = cachedCheck(j.Job)
		}

		if j.done {
			s.Info = strings.Join(nonEmpty("Salvat în "+filepath.Base(filepath.Dir(outputPath(preview)))+"   ·   Durată: "+j.elapsed, j.note), "   ·   ")
		}
	}
	for i, j := range queue {
		if j.done {
			s.DoneCount++
		}
		why := reason(j)
		ready := why == ""
		if ready {
			s.Ready++
			why = "Pregătit"
		}
		if why == "Date RO lipsă" {
			s.Missing++
		}
		if i < s.First || i >= s.First+perPage {
			continue
		}
		if j == current {
			why = "În curs"
		}
		subtitle := subtitleLabel(j.Job)
		name := displayName(j.Job)
		s.Rows = append(s.Rows, row{i, name, j.Info, subtitle, why, i == selected, ready, j.done, runtimeLabel(j.Duration)})
	}
	return s
}

var dibDC, dib H
var dibBits unsafe.Pointer
var dibW, dibH int

// canvas paints the whole window into a DIB: shapes are drawn with
// anti-aliasing in Go, text with ClearType by GDI, then one copy to screen.
func offsetLabel(v float64) string {
	if v == 0 {
		return "0 s"
	}
	return strings.ReplaceAll(fmt.Sprintf("%+.1f s", v), ".", ",")
}

var syncCache = map[string]string{}

// cachedCheck: the Romanian check and, unless the sync was decided, the
// length check, once per file, encoding and offset.
func cachedCheck(j Job) string {
	if strings.HasPrefix(j.Sub, "#") {
		return ""
	}
	k := fmt.Sprint(j.Sub, j.Encoding, j.Offset, j.Duration, j.Synced)
	if v, ok := syncCache[k]; ok {
		return v
	}
	text := subtitleText(j)
	_, report := roCheck(text)
	sync := ""
	if !j.Synced {
		sync = syncWarning(text, j.Duration, j.Offset)
	}
	v := strings.Join(nonEmpty(sync, report.String()), "  ·  ")
	syncCache[k] = v
	return v
}

func canvas(h H) {
	var ps [12]uint64
	dc := w("BeginPaint", h, ptr(&ps))
	defer w("EndPaint", h, ptr(&ps))
	W, Ht := px(winW), px(winH)
	if dib == 0 || dibW != W || dibH != Ht {
		if dib != 0 {
			call(g, "DeleteDC", dibDC)
			call(g, "DeleteObject", dib)
		}
		info := [10]uint32{40, uint32(W), uint32(-Ht), 32<<16 | 1}
		dibDC = call(g, "CreateCompatibleDC", dc)
		dib = call(g, "CreateDIBSection", dc, ptr(&info), 0, ptr(&dibBits), 0, 0)
		if dib == 0 || dibBits == nil {
			call(g, "DeleteDC", dibDC)
			dib, dibDC = 0, 0
			return
		}
		call(g, "SelectObject", dibDC, dib)
		call(g, "SetBkMode", dibDC, 1)
		dibW, dibH = W, Ht
	}
	buf := surfaceBuf{unsafe.Slice((*byte)(dibBits), W*Ht*4), W, Ht}
	mem := dibDC
	zones = layout(state())
	for _, q := range zones {
		if q.W == 0 {
			continue
		}
		if q.R < 0 {
			call(g, "GdiFlush")
			size := px(q.W)
			buf.blend(brandIcon(size), size, size, px(q.X), px(q.Y))
			continue
		}
		if q.Size == 0 {
			call(g, "GdiFlush")
			buf.fillRound(float64(q.X)*scale, float64(q.Y)*scale, float64(q.W)*scale, float64(q.H)*scale, float64(q.R)*scale, uint32(q.Color))
			continue
		}
		if q.Text == "" {
			continue
		}
		weight := q.Weight
		if weight == 0 {
			weight = 400
		}
		key := q.Size*10000 + weight
		if q.Icon {
			key = -q.Size
		}
		if fonts[key] == 0 {
			if q.Icon {
				fonts[key] = iconFont(H(px(q.Size)))
			} else {
				fonts[key] = makefont(H(px(q.Size)), H(weight))
			}
		}
		call(g, "SelectObject", mem, fonts[key])
		call(g, "SetTextColor", mem, rgb(H(q.Color)))
		r := rect{int32(px(q.X)), int32(px(q.Y)), int32(px(q.X + q.W)), int32(px(q.Y + q.H))}
		v := syscall.StringToUTF16(strings.ReplaceAll(q.Text, "\x00", ""))
		flags := 0x8824 | H(q.Align) // one line, centred vertically, "…" at the end
		if q.Align&4 != 0 {
			flags = 0xa810 | H(q.Align&3) // wrapped (Align 4), "…" on the last line
		}
		w("DrawTextW", mem, ptr(&v[0]), H(len(v)-1), ptr(&r), flags)
		runtime.KeepAlive(v)
	}
	call(g, "GdiFlush")
	call(g, "BitBlt", dc, 0, 0, H(W), H(Ht), mem, 0, 0, 0xcc0020)
}

// rescale follows Windows when the window moves to a monitor with another
// scale or the user changes the display scale.
func rescale(newDPI H, suggested *rect) {
	scale = float64(newDPI) / 96
	for k, f := range fonts {
		call(g, "DeleteObject", f)
		delete(fonts, k)
	}
	old := font
	font = makefont(H(px(15)), 400)
	for h, r := range placed {
		w("MoveWindow", h, H(px(r[0])), H(px(r[1])), H(px(r[2])), H(px(r[3])), 0)
		msg(h, 0x30, font, 0)
	}
	for _, id := range []int{10, 11, 12, 13, 14, 20, 22} {
		msg(ui[id], 0xd3, 3, H(px(7))|H(px(7))<<16)
	}
	call(g, "DeleteObject", old)
	brandCache = map[int][]byte{}
	if suggested != nil {
		w("SetWindowPos", win, 0, H(suggested.L), H(suggested.T), H(suggested.R-suggested.L), H(suggested.B-suggested.T), 0x14)
	}
	setIcons(win)
	redraw()
}
func hit(b H) int {
	x, y := unpx(int(int16(b))), unpx(int(int16(b>>16)))
	for _, q := range zones {
		if q.ID > 0 && x >= q.X && x < q.X+q.W && y >= q.Y && y < q.Y+q.H {
			return q.ID
		}
	}
	return 0
}
func click(id int) {
	if id == 0 || busy && id != 30 && id != 68 && id != 35 {
		return
	}
	save()
	defer redraw()
	focus = 0
	switch {
	case id >= 200 && page == 7:
		if k := len(history) - 1 - (id - 200); k >= 0 && k < len(history) {
			revealFile(history[k].Dest)
		}
	case id == 36:
		switchPage(7)
	case id == 37:
		clearHistory()
	case id >= 100:
		if id-100 < len(queue) {
			show(id - 100)
		}
	case id == 40:
		switchPage(1)
	case id == 43 && selected >= 0:
		queue[selected].Sub = ""
		queue[selected].note = ""
		show(selected)
	case id == 41 && selected >= 0:
		switchPage(2)
	case id == 46 && page == 0:
		return
	case id == 42 || id == 46:
		if isSettings(page) && (!applyKey() || !applyOSKey() || !savePreferences()) {
			return
		}
		switchPage(0)
	case id == 80:
		switchPage(3)
	case id == 81:
		switchPage(4)
	case id == 33:
		switchPage(5)
	case id == 34:
		switchPage(6)
	case id == 91:
		codec = 2
	case id == 92 || id == 93:
		opts.Res720 = id == 93
	case id == 94 || id == 95:
		opts.SoftSub = id == 95
	case id == 96:
		opts.NoAutoSync = !opts.NoAutoSync
	case id == 97:
		opts.NoAutoSubs = !opts.NoAutoSubs
	case id >= 24 && id <= 27:
		opts.NameStyle = nameStyles[id-24]
	case id == 47:
		if dir := chooseFolder("Alege folderul urmărit: filmele puse aici se encodează singure"); dir != "" {
			if strings.EqualFold(filepath.Clean(dir), filepath.Clean(opts.OutDir)) {
				alert("Folderul urmărit trebuie să fie altul decât folderul de export.")
			} else {
				opts.WatchDir = dir
				watchSizes = map[string]int64{}
			}
		}
	case id == 48:
		opts.WatchDir = ""
	case id == 35:
		togglePause()
	case id == 65 && selected >= 0:
		syncNow()
	case id == 66 && selected >= 0:
		searchOnline()
	case id >= 72 && id <= 75:
		opts.SizeCap = id - 72
	case id == 76:
		if dir := chooseFolder("Alege folderul în care se salvează filmele encodate"); dir != "" {
			opts.OutDir = dir
		}
	case id == 77:
		opts.OutDir = ""
	case id == 78:
		opts.Tidy = !opts.Tidy
	case id == 79:
		opts.Dialog = !opts.Dialog
	case id == 88 || id == 89:
		opts.HDRToSDR = id == 89
	case id == 90:
		opts.NoSurround = !opts.NoSurround
	case id >= 82 && id <= 87:
		v := (id-82)%2 == 1
		switch (id - 82) / 2 {
		case 0:
			opts.SubHigh = v
		case 1:
			opts.SubYellow = v
		default:
			opts.SubBox = v
		}
	case id == 44 || id == 45:
		if len(queue) > 0 {
			d := -perPage
			if id == 45 {
				d = perPage
			}
			show(max(0, min(len(queue)-1, selected+d)))
		}
	case id >= 50 && id <= 55:
		k := 17
		if id > 52 {
			k = 18
		}
		msg(ui[k], 0x14e, H((id-50)%3), 0)
	case id == 59 && selected >= 0:
		startBenchmark(queue[selected])
	case id == 61:
		msg(ui[17], 0x14e, 3, 0)
	case id == 58 && updateTag != "":
		installUpdate()
	case id == 58:
		async(checkUpdates)
	case id == 70 || id == 71:
		codec = id - 70
	case id == 68:
		shutdownAfter = !shutdownAfter
	case id == 69:
		kept := queue[:0]
		for _, j := range queue {
			if !j.done {
				kept = append(kept, j)
			}
		}
		queue = kept
		show(min(len(queue)-1, max(0, selected)))
		refresh()
	case id == 67 && selected >= 0:
		j := queue[selected]
		revealFile(outputPath(j.Job))
	case (id == 62 || id == 63 || id == 64) && selected >= 0:
		j := queue[selected]
		j.Synced = true // decided by hand
		switch id {
		case 62:
			j.Offset -= 0.5
		case 63:
			j.Offset += 0.5
		default:
			j.Offset, j.Stretch, j.Shifts = 0, 0, nil
		}
		refresh()
	case id == 57:
		put(ui[20], "")
		applyKey()
	case id == 60:
		autoWiki = !autoWiki
	case id == 56:
		msg(ui[19], 0xf1, 1-msg(ui[19], 0xf0, 0, 0), 0)
	default:
		action(id, 0)
	}
}
func initUI() {
	x0 := navW + 32
	for _, k := range keyFields() {
		edit(k.id, x0+k.x+8, k.y+4, k.w-16, k.h-8, 0xa0)
	}
	ctrl(19, "BUTTON", "", 3, 0, 0, 1, 1)
	msg(ui[19], 0xf1, 0, 0)
	for _, f := range detailFields() {
		style := H(128)
		if f.id == 13 {
			style = 0x200044
		}
		edit(f.id, x0+f.x+8, f.y+4, f.w-16, f.h-8, style)
	}
	cw := winW - navW - 64
	combo(15, x0+16, 450, 368)
	combo(21, x0+400, 450, 200)
	combo(16, x0+cw-216, 450, 200, "Automat", "UTF-8", "Windows-1250")
	combo(17, 0, 0, 1, "P3", "P1", "CPU", "Turbo")
	msg(ui[17], 0x14e, 3, 0)
	combo(18, 0, 0, 1, "M", "S", "L")
	w("ShowWindow", ui[21], 0)
	ctrl(31, "STATIC", "", 0, 0, 0, 1, 1)
	ctrl(32, "STATIC", "", 0, 0, 0, 1, 1)
	for _, h := range ui {
		w("ShowWindow", h, 0)
	}
	switchPage(0)
}
func keyboard(key H) bool {
	if photo != 0 && w("GetForegroundWindow") == photo {
		switch key {
		case 37, 39, 33, 34:
			previewStep(map[H]int{37: -1, 39: 1, 33: -25, 34: 25}[key])
			return true
		case 27:
			w("DestroyWindow", photo)
			return true
		}
		return false
	}
	if busy {
		return false
	}
	if page == 0 && w("GetKeyState", 17)&0x8000 != 0 {
		switch key {
		case 79:
			click(2)
			return true
		case 83:
			click(4)
			return true
		case 80:
			if selected >= 0 {
				click(6)
			}
			return true
		}
	}
	if key == 13 && isSettings(page) {
		click(42)
		return true
	}
	if key == 27 {
		if isSettings(page) {
			put(ui[20], savedKey)
			put(ui[22], savedOSKey)
		}
		click(42)
		return true
	}
	if w("GetFocus") != win {
		return false
	}
	if page == 0 && len(queue) > 0 && (key == 38 || key == 40) {
		d := 1
		if key == 38 {
			d = -1
		}
		click(100 + max(0, min(len(queue)-1, selected+d)))
		return true
	}
	if key == 13 || key == 32 {
		click(focus)
		return true
	}
	if key == 9 {
		first, next := 0, 0
		for _, q := range zones {
			if q.ID > 0 {
				if first == 0 {
					first = q.ID
				}
				if next == -1 {
					next = q.ID
					break
				}
				if q.ID == focus {
					next = -1
				}
			}
		}
		if next <= 0 {
			next = first
		}
		focus = next
		redraw()
		return true
	}
	return false
}

// Use a native Windows popup for the source track and external imports.
func subtitleMenu() {
	if selected < 0 || busy {
		return
	}
	j := queue[selected]
	if len(tracks) < 2 {
		importFiles(choose(true))
		return
	}
	menu := w("CreatePopupMenu")
	if menu == 0 {
		return
	}
	defer w("DestroyMenu", menu)
	entry := func(id int, label string, flags H) {
		p := str(strings.ReplaceAll(label, "&", "&&"))
		w("AppendMenuW", menu, flags, H(id), ptr(p))
		runtime.KeepAlive(p)
	}
	entry(1, "Importă subtitrare din fișier…", 0)
	w("AppendMenuW", menu, 0x800, 0, 0)
	for idx, k := range tracks {
		if k == "" {
			continue
		}
		tmp := j.Job
		tmp.Sub = k
		label := subtitleLabel(tmp)
		if strings.HasPrefix(k, "#") {
			label += "   ·   " + j.Tracks[k]
		} else {
			label += "   ·   Externă"
		}
		flags := H(0)
		if j.Sub == k {
			flags = 8
		}
		entry(idx+1, label, flags)
	}
	pt := [2]int32{winW - 368, 446}
	if page == 2 {
		pt = [2]int32{navW + 48, 518}
	}
	pt = [2]int32{int32(px(int(pt[0]))), int32(px(int(pt[1])))}
	w("ClientToScreen", win, ptr(&pt))
	res := int(w("TrackPopupMenu", menu, 0x182, H(pt[0]), H(pt[1]), 0, win, 0))
	if res == 1 {
		importFiles(choose(true))
	} else if res > 1 && res <= len(tracks) {
		j.Sub = tracks[res-1]
		j.note = ""
		show(selected)
		refresh()
	}
}

var nameStyles = []string{"", "plex", "dash", "under"}

func indexOf(list []string, v string) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return -1
}
