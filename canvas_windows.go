package main

import (
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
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
	for _, id := range []int{10, 11, 12, 13, 14, 15, 16, 20} {
		show := 0
		if (p == 1 && id == 20) || (p == 2 && id != 20) {
			show = 5
		}
		w("ShowWindow", ui[id], H(show))
	}
	w("SetFocus", win)
	redraw()
}
func state() screen {
	s := screen{Wiki: autoWiki, Clock: counter, KeySaved: savedKey != "", HasSeed: len(seed) > 0, Page: page, Count: len(queue), Busy: busy, Running: current != nil, Hover: hover, Focus: focus, Status: get(ui[31]), Preset: max(0, choice(17)), Size: max(0, choice(18)), Require: msg(ui[19], 0xf0, 0, 0) == 1, Percent: percent}
	if selected >= 0 {
		j := queue[selected]
		s.First = selected / 5 * 5
		s.HasSub = j.Sub != "" && j.Block == ""
		s.Source = filepath.Base(j.Path)
		s.Info = j.note
		s.Output = filename(j.Job)
		s.Track = subtitleLabel(j.Job)
		s.Embedded = strings.HasPrefix(j.Sub, "#")
		s.SelectedName = j.Name
		s.SelectedInfo = j.Info
		s.Done = j.done
		s.Block = j.Block
		if j.Block != "" {
			s.Info = j.Block
		} else if j.Sub == "" {
			s.Info = "Adaugă un SRT sau alege o pistă din Detalii."
		} else if s.Info == "" && reason(j) == "Date RO lipsă" {
			s.Info = "Lipsesc metadatele RO. Le poți completa în Detalii."
		} else if s.Info == "" && j.Year == "" {
			s.Info = "An necunoscut. Îl poți adăuga în Detalii."
		}
		if j.done {
			s.Info = "Salvat în RO HD   ·   Durată: " + j.elapsed
		}
	}
	for i, j := range queue {
		why := reason(j)
		ready := why == ""
		if ready {
			s.Ready++
			why = "Pregătit"
		}
		if why == "Date RO lipsă" {
			s.Missing++
		}
		if i < s.First || i >= s.First+5 {
			continue
		}
		if j == current {
			why = "În curs"
		}
		subtitle := subtitleLabel(j.Job)
		name := j.Name
		if j.Year != "" {
			name += "  (" + j.Year + ")"
		}
		s.Rows = append(s.Rows, row{i, name, j.Info, subtitle, why, i == selected, ready, j.done})
	}
	return s
}
func canvas(h H) {
	var ps [12]uint64
	dc := w("BeginPaint", h, ptr(&ps))
	defer w("EndPaint", h, ptr(&ps))
	mem := call(g, "CreateCompatibleDC", dc)
	bmp := call(g, "CreateCompatibleBitmap", dc, 950, 630)
	orig := call(g, "SelectObject", mem, bmp)
	call(g, "SetBkMode", mem, 1)
	call(g, "SelectObject", mem, call(g, "GetStockObject", 8))
	zones = layout(state())
	for _, q := range zones {
		x, y, ww, hh := H(q.X), H(q.Y), H(q.W), H(q.H)
		if ww == 0 {
			continue
		}
		if q.R < 0 {
			drawBrand(mem, x, y)
			continue
		}
		if q.Size == 0 {
			b := brush(H(q.Color))
			r := rect{int32(x), int32(y), int32(x + ww), int32(y + hh)}
			if q.R == 0 {
				w("FillRect", mem, ptr(&r), b)
			} else {
				prev := call(g, "SelectObject", mem, b)
				call(g, "RoundRect", mem, x, y, x+ww, y+hh, H(q.R*2), H(q.R*2))
				call(g, "SelectObject", mem, prev)
			}
			call(g, "DeleteObject", b)
			continue
		}
		if q.Text == "" {
			continue
		}
		if fonts[q.Size] == 0 {
			weight := H(400)
			if q.Size >= 17 || q.Size == 15 {
				weight = 600
			}
			fonts[q.Size] = makefont(H(q.Size), weight)
		}
		call(g, "SelectObject", mem, fonts[q.Size])
		call(g, "SetTextColor", mem, rgb(H(q.Color)))
		r := rect{int32(x), int32(y), int32(x + ww), int32(y + hh)}
		v := syscall.StringToUTF16(strings.ReplaceAll(q.Text, "\x00", ""))
		w("DrawTextW", mem, ptr(&v[0]), H(len(v)-1), ptr(&r), 0x8824|H(q.Align))
		runtime.KeepAlive(v)
	}
	call(g, "BitBlt", dc, 0, 0, 950, 630, mem, 0, 0, 0xcc0020)
	call(g, "SelectObject", mem, orig)
	call(g, "DeleteObject", bmp)
	call(g, "DeleteDC", mem)
}
func hit(b H) int {
	x, y := int(int16(b)), int(int16(b>>16))
	for _, q := range zones {
		if q.ID > 0 && x >= q.X && x < q.X+q.W && y >= q.Y && y < q.Y+q.H {
			return q.ID
		}
	}
	return 0
}
func click(id int) {
	if id == 0 || busy && id != 30 {
		return
	}
	save()
	defer redraw()
	focus = 0
	switch {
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
	case id == 42:
		if page == 1 && (!applyKey() || !savePreferences()) {
			return
		}
		switchPage(0)
	case id == 44 || id == 45:
		if len(queue) > 0 {
			d := -5
			if id == 45 {
				d = 5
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
	case id == 58:
		async(checkUpdates)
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
	edit(20, 88, 428, 772, 26, 0xa0)
	ctrl(19, "BUTTON", "", 3, 0, 0, 1, 1)
	msg(ui[19], 0xf1, 0, 0)
	edit(10, 68, 174, 490, 26, 128)
	edit(11, 570, 174, 108, 26, 128)
	edit(12, 68, 257, 502, 26, 128)
	edit(14, 582, 257, 300, 26, 128)
	edit(13, 68, 340, 814, 73, 0x200044)
	combo(15, 68, 470, 542)
	combo(16, 630, 470, 252, "Automat", "UTF-8", "Windows-1250")
	combo(17, 0, 0, 1, "P3", "P1", "CPU", "Turbo")
	msg(ui[17], 0x14e, 3, 0)
	combo(18, 0, 0, 1, "M", "S", "L")
	ctrl(31, "STATIC", "", 0, 0, 0, 1, 1)
	ctrl(32, "STATIC", "", 0, 0, 0, 1, 1)
	for _, h := range ui {
		w("ShowWindow", h, 0)
	}
	switchPage(0)
}
func keyboard(key H) bool {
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
	if key == 13 && page == 1 {
		click(42)
		return true
	}
	if key == 27 {
		if page == 1 {
			put(ui[20], savedKey)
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
	pt := [2]int32{540, 359}
	if page == 2 {
		pt = [2]int32{68, 558}
	}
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
