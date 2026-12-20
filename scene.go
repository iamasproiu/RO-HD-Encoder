package main

import "fmt"

// Design tokens. Dark Windows 11 surfaces with the gold of the RO HD logo as
// the single accent.
const (
	bg       = 0x121214 // content background
	rail     = 0x0b0b0d // navigation pane
	surface  = 0x1b1b1f // cards
	raised   = 0x232328 // hover, controls
	pressed  = 0x2c2c32 // selected control
	line     = 0x2e2e34 // dividers, card borders
	stroke   = 0x3a3a41 // control borders
	gold     = 0xf5c158 // accent
	goldHi   = 0xffd47e // accent hover
	goldInk  = 0x1d1606 // text on accent
	goldTint = 0x2a2416 // selected row
	white    = 0xf4f4f6 // primary text
	subtle   = 0xa4a4ae // secondary text
	faint    = 0x6e6e78 // disabled, captions
	green    = 0x6fdc9f
	greenBg  = 0x15291f
	amber    = 0xf3b14b
	amberBg  = 0x2d2413
	red      = 0xff8a80
	field    = 0x1f1f24 // text boxes
)

// Window size at 100 % scale; Windows scales it for 125 %, 150 %, 200 %.
const (
	winW    = 1120
	winH    = 680
	perPage = 6
	navW    = 232
)

// Segoe Fluent Icons (Windows 11) / Segoe MDL2 Assets (Windows 10) glyphs.
const (
	icAdd      = "\ue710"
	icSettings = "\ue713"
	icPlay     = "\ue768"
	icStop     = "\ue71a"
	icDelete   = "\ue74d"
	icFilm     = "\ue8b2"
	icInfo     = "\ue946"
	icSearch   = "\ue721"
	icCaption  = "\ue7f0"
	icSpeed    = "\uec4a"
	icSync     = "\ue895"
	icBack     = "\ue72b"
	icPrev     = "\ue76b"
	icNext     = "\ue76c"
	icCheck    = "\ue73e"
	icView     = "\ue890"
	icFont     = "\ue8d2"
	icClock    = "\ue823"
	icVideo    = "\ue714"
	icFolder   = "\ue8b7"
	icDown     = "\ue70d"
	icClose    = "\ue711"
)

type tile struct {
	X, Y, W, H, R, Color, Size, Align, ID, Weight int
	Icon                                          bool
	Text                                          string
}
type row struct {
	Index                    int
	Name, Source, Sub, State string
	Selected, Ready, Done    bool
	Runtime                  string
}
type screen struct {
	Clock                                                 clockView
	Wiki, KeySaved, HasSeed, Builtin                      bool
	SelectedName, SelectedInfo, Track, Output, Block      string
	Runtime, Video                                        string
	Missing                                               int
	Embedded, Done                                        bool
	Page, Focus, Hover, Count, First, Ready, Preset, Size int
	Busy, Running, Require, HasSub                        bool
	Status, Info, Source, Font, Version                   string
	Update, Offset                                        string
	Codec, DoneCount                                      int
	Shutdown, SubHigh, SubYellow, SubBox, Tidy, Dialog    bool
	ToSDR, Surround                                       bool
	SizeCap                                               int
	OutDir, Estimate, Audio                               string
	Rows                                                  []row
	Percent                                               int
}

var presetNames = []string{"Echilibrat · NVENC P3", "Rapid · NVENC P1", "Procesor · x264", "Turbo · NVENC P1"}

func layout(s screen) []tile {
	a := []tile{}
	box := func(x, y, w, h, r, c int) { a = append(a, tile{X: x, Y: y, W: w, H: h, R: r, Color: c}) }
	text := func(x, y, w, h, n, c, align int, v string) {
		a = append(a, tile{X: x, Y: y, W: w, H: h, Size: n, Color: c, Align: align, Text: v})
	}
	bold := func(x, y, w, h, n, c, align int, v string) {
		text(x, y, w, h, n, c, align, v)
		a[len(a)-1].Weight = 600
	}
	icon := func(x, y, w, h, n, c int, glyph string) {
		a = append(a, tile{X: x, Y: y, W: w, H: h, Size: n, Color: c, Align: 1, Icon: true, Text: glyph})
	}
	label := func(x, y, w int, v string) { text(x, y, w, 20, 13, subtle, 0, v) }
	// card: 1 px border drawn as an outer box.
	card := func(x, y, w, h, c int) {
		box(x, y, w, h, 8, line)
		box(x+1, y+1, w-2, h-2, 7, c)
	}
	dot := func(x, y, c int) { box(x, y, 8, 8, 4, c) }
	// kind: 0 standard, 1 accent, 2 subtle (no fill until hover), 3 selected segment
	button := func(id, x, y, w, h int, v, glyph string, kind int) {
		fill, ink, border := raised, white, stroke
		switch kind {
		case 1:
			fill, ink, border = gold, goldInk, gold
		case 2:
			fill, border = bg, bg
		case 3:
			fill, ink, border = goldTint, gold, gold
		}
		if s.Busy && id != 30 {
			id = 0
		}
		if id == 0 {
			fill, ink, border = 0x1a1a1d, faint, 0x232327
			if kind == 2 {
				fill, border = bg, bg
			}
		} else if s.Hover == id || s.Focus == id {
			switch kind {
			case 1:
				fill, border = goldHi, goldHi
			case 3:
				fill = 0x332c1a
			default:
				fill, border = pressed, stroke
			}
		}
		if s.Focus == id && id != 0 {
			box(x-2, y-2, w+4, h+4, 8, white)
			box(x-1, y-1, w+2, h+2, 7, bg)
		}
		box(x, y, w, h, 6, border)
		box(x+1, y+1, w-2, h-2, 5, fill)
		a[len(a)-1].ID = id
		if glyph == "" {
			bold(x, y, w, h, 14, ink, 1, v)
			return
		}
		if v == "" {
			text(x, y, w, h, 14, ink, 1, " ")
			icon(x, y, w, h, 16, ink, glyph)
			return
		}
		// icon + label, centred together
		tw := len([]rune(v))*7 + 26
		x0 := x + max(12, (w-tw)/2)
		bold(x0+26, y, w-(x0-x)-26, h, 14, ink, 0, v)
		icon(x0, y, 18, h, 16, ink, glyph)
	}
	toggle := func(id, x, y, w int, title, hint string, on bool) {
		c := surface
		if s.Hover == id || s.Focus == id {
			c = raised
		}
		card(x, y, w, 64, c)
		a[len(a)-1].ID = id
		text(x+20, y+12, w-170, 22, 14, white, 0, title)
		text(x+20, y+34, w-170, 18, 12, subtle, 0, hint)
		tx := x + w - 64
		if on {
			box(tx, y+22, 40, 20, 10, gold)
			box(tx+23, y+25, 14, 14, 7, goldInk)
			text(tx-60, y+21, 54, 22, 13, subtle, 2, "Activat")
		} else {
			box(tx, y+22, 40, 20, 10, subtle)
			box(tx+1, y+23, 38, 18, 9, field)
			box(tx+5, y+27, 10, 10, 5, subtle)
			text(tx-70, y+21, 64, 22, 13, subtle, 2, "Dezactivat")
		}
	}
	chip := func(x, y, w int, v string, c, fill int) {
		box(x, y, w, 24, 12, fill)
		dot(x+10, y+8, c)
		text(x+24, y, w-30, 24, 12, c, 0, v)
	}

	// Navigation pane, as in Windows 11 apps.
	box(0, 0, winW, winH, 0, bg)
	box(0, 0, navW, winH, 0, rail)
	box(navW, 0, 1, winH, 0, line)
	box(20, 20, 40, 40, -1, 0)
	bold(72, 20, 150, 22, 15, white, 0, "RO HD Encoder")
	text(72, 42, 150, 18, 12, subtle, 0, "Subtitrări imprimate")
	nav := func(id, y int, v, glyph string, on bool) {
		c := rail
		if on {
			c = pressed
		} else if s.Hover == id || s.Focus == id {
			c = raised
		}
		box(12, y, navW-24, 40, 6, c)
		a[len(a)-1].ID = id
		ink := subtle
		if on {
			ink = white
		}
		text(56, y, 150, 40, 14, ink, 0, v)
		icon(26, y, 20, 40, 16, ink, glyph)
		if on {
			box(12, y+12, 3, 16, 2, gold)
		}
	}
	settings := s.Page == 1 || s.Page == 3 || s.Page == 4
	for i, n := range []struct {
		id     int
		v, g   string
		active bool
	}{{46, "Filme", icFilm, !settings}, {40, "Export video", icVideo, s.Page == 1}, {80, "Subtitrare și sunet", icCaption, s.Page == 3}, {81, "General", icSettings, s.Page == 4}} {
		id := n.id
		if s.Busy {
			id = 0
		}
		if i == 1 {
			text(24, 140, 180, 20, 12, faint, 0, "SETĂRI")
		}
		y := 88 + i*44
		if i > 0 {
			y += 28
		}
		nav(id, y, n.v, n.g, n.active)
	}
	box(24, winH-112, navW-48, 1, 0, line)
	if s.Update != "" {
		button(58, 20, winH-96, navW-40, 36, "Instalează "+s.Update, icSync, 1)
	} else {
		button(58, 20, winH-96, navW-40, 36, "Actualizări", icSync, 2)
	}
	text(24, winH-52, navW-48, 20, 12, faint, 0, "Versiunea "+s.Version)
	text(24, winH-34, navW-48, 18, 12, faint, 0, "Windows x64")

	x0, cw := navW+32, winW-navW-64 // content column
	segment := func(ids []int, labels []string, sel, x, y, w, h int) {
		step := w / len(labels)
		for i, v := range labels {
			kind := 0
			if sel == i {
				kind = 3
			}
			button(ids[i], x+i*step, y, step-8, h, v, "", kind)
		}
	}
	if settings {
		bold(x0, 28, 500, 40, 28, white, 0, map[int]string{1: "Export video", 3: "Subtitrare și sunet", 4: "General"}[s.Page])
		button(42, x0+cw-120, 30, 120, 36, "Gata", icCheck, 1)
	}
	switch s.Page {
	case 0:
		films(&a, s, x0, cw, box, text, bold, icon, label, card, button, chip)
	case 1:
		y := 92
		label(x0, y, 400, "Encoder")
		card(x0, y+26, cw, 140, surface)
		segment([]int{50, 51, 52, 61}, []string{"Echilibrat", "Rapid", "Procesor", "Turbo"}, s.Preset, x0+16, y+42, cw-24, 36)
		segment([]int{70, 71}, []string{"H.264 · compatibil cu orice", "H.265 · fișier cu ~40% mai mic"}, s.Codec, x0+16, y+88, cw-24, 34)
		text(x0+16, y+130, cw-32, 22, 12, subtle, 0, []string{
			"NVENC P3 · cea mai bună imagine pe placa video NVIDIA",
			"NVENC P1 · mai rapid, aceeași calitate",
			"Procesor · fără placă video NVIDIA (H.265 pe procesor e lent)",
			"NVENC P1 low-latency · cel mai rapid, fără faststart"}[s.Preset])
		y += 184
		label(x0, y, 400, "Mărimea fișierului")
		card(x0, y+26, cw, 92, surface)
		segment([]int{72, 73, 74, 75}, []string{"Cel mult cât originalul", "4 GB · stick USB", "2 GB", "1 GB"}, s.SizeCap, x0+16, y+42, cw-24, 36)
		text(x0+16, y+84, cw-32, 22, 12, subtle, 0, []string{
			"Calitate constantă, dar bitrate-ul video nu depășește sursa: MP4-ul nu iese mai mare decât filmul original.",
			"Încape pe stick-uri FAT32 (limita de 4 GB). Filmele lungi pierd puțin din calitate.",
			"Bun pentru telefon și tabletă.",
			"Fișier mic, pentru trimis; calitate mai slabă la filmele lungi."}[s.SizeCap])
		y += 136
		label(x0, y, 400, "Folder de export")
		card(x0, y+26, cw, 64, surface)
		icon(x0+16, y+26, 20, 64, 16, subtle, icFolder)
		where := s.OutDir
		if where == "" {
			where = "Folderul „RO HD” de lângă fiecare film"
		}
		text(x0+44, y+26, cw-380, 64, 14, white, 0, where)
		button(76, x0+cw-328, y+42, 160, 32, "Alege folder", icFolder, 0)
		kind := 0
		if s.OutDir == "" {
			kind = 3
		}
		button(77, x0+cw-160, y+42, 144, 32, "Lângă film", "", kind)
		y += 108
		label(x0, y, 400, "Filme HDR și Dolby Vision")
		card(x0, y+26, cw, 92, surface)
		segment([]int{88, 89}, []string{"Păstrează HDR · H.265 10-bit", "Convertește în SDR · merge pe orice ecran"}, b2i(s.ToSDR), x0+16, y+42, cw-24, 36)
		text(x0+16, y+84, cw-32, 22, 12, subtle, 0, []string{
			"Doar la filmele HDR: culori și luminozitate ca în original, pentru televizoare și monitoare HDR.",
			"Doar la filmele HDR: conversie corectă a culorilor pentru ecrane obișnuite (encodare ceva mai lentă)."}[b2i(s.ToSDR)])
	case 3:
		y := 92
		label(x0, y, 400, "Subtitrare")
		card(x0, y+26, cw, 140, surface)
		segment([]int{53, 54, 55}, []string{"Medie", "Mică", "Mare"}, s.Size, x0+16, y+42, 390, 36)
		icon(x0+420, y+42, 20, 36, 16, subtle, icFont)
		text(x0+446, y+42, cw-462, 36, 13, white, 0, fontLabel(s.Font))
		segment([]int{82, 83}, []string{"Jos", "Mai sus"}, b2i(s.SubHigh), x0+16, y+88, 260, 34)
		segment([]int{84, 85}, []string{"Alb", "Galben"}, b2i(s.SubYellow), x0+284, y+88, 260, 34)
		segment([]int{86, 87}, []string{"Contur", "Fundal"}, b2i(s.SubBox), x0+552, y+88, 264, 34)
		text(x0+16, y+130, cw-32, 22, 12, subtle, 0, "Poziție  ·  culoare  ·  contur fin sau fundal semitransparent (bun pentru scene luminoase)")
		y += 184
		toggle(78, x0, y, cw, "Corectare automată a subtitrării", "Replici în ordine, fără suprapuneri, destul timp pe ecran ca să le poți citi", s.Tidy)
		y += 76
		toggle(79, x0, y, cw, "Dialog clar", "La filmele 5.1 vocile sunt aduse în față, exploziile mai încet, volum egal", s.Dialog)
		y += 76
		toggle(90, x0, y, cw, "Păstrează sunetul surround original", "Doar la filmele 5.1, 7.1 sau Atmos: a doua pistă, lângă cea stereo (E-AC-3 Atmos copiat întocmai)", s.Surround)
		y += 76
		text(x0, y, cw, 22, 12, subtle, 0, "Piesa audio se alege la fiecare film în Detalii. Sunetul AAC stereo se copiază fără pierderi când nu e nevoie de Dialog clar.")
	case 4:
		y := 92
		hint := "Opțional: cheia ta TMDB (v3 sau token v4)"
		if s.Builtin {
			hint = "TMDB este inclus în aplicație. Opțional, poți folosi cheia ta TMDB."
		} else if s.HasSeed {
			hint = "Introdu codul de activare TMDB și apasă Gata"
		}
		if s.KeySaved {
			hint = "Cheia ta TMDB este salvată, protejată de Windows"
		}
		label(x0, y, 400, "Detalii film · TMDB și Wikipedia RO")
		card(x0, y+26, cw, 70, surface)
		text(x0+16, y+34, cw-32, 20, 12, subtle, 0, hint)
		k := keyField()
		box(x0+k.x, k.y, k.w, k.h, 4, stroke)
		box(x0+k.x+1, k.y+1, k.w-2, k.h-2, 3, field)
		box(x0+k.x+1, k.y+k.h-1, k.w-2, 1, 0, subtle)
		if s.KeySaved {
			button(57, x0+cw-152, y+56, 136, 32, "Șterge cheia", "", 0)
		}
		y += 108
		toggle(60, x0, y, cw, "Căutare automată", "Titlu, an, gen, descriere și poster când adaugi filme", s.Wiki)
		y += 76
		toggle(56, x0, y, cw, "Cere titlu și descriere RO", "Avertizează înainte de export dacă lipsesc", s.Require)
	case 2:
		button(42, x0, 28, 40, 36, "", icBack, 2)
		bold(x0+52, 26, cw-260, 40, 24, white, 0, "Detalii film")
		text(x0+52, 62, cw-260, 20, 13, subtle, 0, s.Source)
		button(5, x0+cw-180, 30, 180, 36, "Caută detalii", icSearch, 1)
		card(x0, 100, cw, 300, surface)
		for _, f := range detailFields() {
			label(x0+f.x, f.y-24, f.w, f.t)
			box(x0+f.x, f.y, f.w, f.h, 4, stroke)
			box(x0+f.x+1, f.y+1, f.w-2, f.h-2, 3, field)
			box(x0+f.x+1, f.y+f.h-1, f.w-2, 1, 0, subtle)
		}
		card(x0, 416, cw, 110, surface)
		label(x0+16, 428, 360, "Pistă de subtitrare")
		label(x0+400, 428, 200, "Pistă audio")
		label(x0+cw-216, 428, 200, "Codificarea textului")
		button(4, x0+16, 486, 210, 32, "Adaugă subtitrare", icAdd, 0)
		button(6, x0+234, 486, 176, 32, "Previzualizare", icView, 0)
		text(x0+cw-412, 486, 140, 32, 13, subtle, 2, "Decalaj "+s.Offset)
		button(62, x0+cw-264, 486, 72, 32, "−0,5 s", "", 0)
		button(63, x0+cw-184, 486, 72, 32, "+0,5 s", "", 0)
		button(64, x0+cw-104, 486, 88, 32, "Resetează", "", 0)
		c := subtle
		if s.Info != "" {
			c = amber
		}
		text(x0, 540, cw, 22, 13, c, 0, s.Info)
	}
	return a
}

type formField struct {
	id, x, y, w, h int
	t              string
}

// detailFields: the text boxes of the film details page, x relative to the
// content column. The native edit controls sit inside these frames.
func detailFields() []formField {
	cw := winW - navW - 64
	return []formField{{10, 16, 140, 520, 32, "Titlu în engleză"}, {11, 552, 140, cw - 568, 32, "An"}, {12, 16, 210, 520, 32, "Titlu în română"}, {14, 552, 210, cw - 568, 32, "Gen"}, {13, 16, 280, cw - 32, 104, "Descriere în română"}}
}

// keyField is the TMDB key box on the settings page.
func keyField() formField {
	cw := winW - navW - 64
	return formField{20, 16, 148, cw - 180, 32, ""}
}

type boxFn func(x, y, w, h, r, c int)
type textFn func(x, y, w, h, n, c, align int, v string)
type iconFn func(x, y, w, h, n, c int, glyph string)
type labelFn func(x, y, w int, v string)
type cardFn func(x, y, w, h, c int)
type buttonFn func(id, x, y, w, h int, v, glyph string, kind int)
type chipFn func(x, y, w int, v string, c, fill int)

// films is the main page: queue on the left, the selected film on the right,
// export bar at the bottom.
func films(a *[]tile, s screen, x0, cw int, box boxFn, text, bold textFn, icon iconFn, label labelFn, card cardFn, button buttonFn, chip chipFn) {
	bold(x0, 28, 300, 40, 28, white, 0, "Filme")
	sub := "Adaugă filme MKV, MP4 sau AVI cu subtitrare în română"
	if s.Count > 0 {
		sub = fmt.Sprintf("%d în listă  ·  %d pregătite", s.Count, s.Ready)
	}
	text(x0, 64, 420, 20, 13, subtle, 0, sub)
	if s.Count > 0 {
		button(2, x0+cw-168, 30, 168, 36, "Adaugă filme", icAdd, 0)
		bx := x0 + cw - 176
		if s.HasSub && !s.Busy {
			button(59, bx-164, 30, 164, 36, "Test viteză", icSpeed, 0)
			bx -= 172
		}
		if s.DoneCount > 0 {
			button(69, bx-168, 30, 168, 36, "Curăță salvate", icCheck, 2)
		}
	}
	barY := winH - 84
	if s.Count == 0 {
		card(x0, 100, cw, barY-124, surface)
		box(x0+cw/2-36, 170, 72, 72, 16, goldTint)
		icon(x0+cw/2-36, 170, 72, 72, 30, gold, icFilm)
		bold(x0, 262, cw, 36, 22, white, 1, "Adaugă primul film")
		text(x0+40, 300, cw-80, 24, 14, subtle, 1, "Trage filmele aici sau alege fișiere de pe calculator. Subtitrarea .srt cu același nume se adaugă singură.")
		button(2, x0+cw/2-100, 346, 200, 40, "Alege filme", icFolder, 1)
		text(x0, 404, cw, 20, 12, faint, 1, "MKV  ·  MP4  ·  MOV  ·  AVI  ·  M4V  ·  TS  ·  WebM")
	} else {
		lw := cw - 372
		if s.Count > perPage {
			pages := (s.Count + perPage - 1) / perPage
			button(44, x0+lw-112, 102, 32, 28, "", icPrev, 2)
			text(x0+lw-80, 102, 48, 28, 12, subtle, 1, fmt.Sprintf("%d / %d", s.First/perPage+1, pages))
			button(45, x0+lw-32, 102, 32, 28, "", icNext, 2)
		}
		text(x0+4, 102, 200, 28, 12, subtle, 0, "Coadă de export")
		for i, r := range s.Rows {
			y := 136 + i*66
			c := surface
			if s.Hover == 100+r.Index {
				c = raised
			}
			if r.Selected {
				c = goldTint
			}
			box(x0, y, lw, 60, 6, c)
			(*a)[len(*a)-1].ID = 100 + r.Index
			if r.Selected {
				box(x0, y+18, 3, 24, 2, gold)
			}
			text(x0+14, y, 28, 60, 12, faint, 0, fmt.Sprintf("%02d", r.Index+1))
			bold(x0+44, y+9, lw-210, 22, 14, white, 0, r.Name)
			meta := r.Runtime
			if r.Source != "" {
				if meta != "" {
					meta += "   ·   "
				}
				meta += r.Source
			}
			text(x0+44, y+31, lw-210, 20, 12, subtle, 0, meta)
			state, ink, fill := r.State, subtle, raised
			switch {
			case r.Done:
				state, ink, fill = "Salvat", green, greenBg
			case r.State == "În curs":
				ink, fill = gold, goldTint
			case r.Ready:
				ink, fill = green, greenBg
			case r.Sub == "Fără subtitrare":
				state, ink, fill = "Fără subtitrare", amber, amberBg
			default:
				ink, fill = amber, amberBg
			}
			chip(x0+lw-152, y+18, 140, state, ink, fill)
		}
		// Selected film
		dx := x0 + cw - 356
		card(dx, 102, 356, barY-126, surface)
		bold(dx+20, 118, 316, 28, 18, white, 0, s.SelectedName)
		text(dx+20, 146, 316, 20, 12, subtle, 0, s.Video)
		facts := []struct{ glyph, k, v string }{{icClock, "Durată", s.Runtime}, {icVideo, "Fișier de ieșire", s.Output}, {icFolder, "Mărime estimată", s.Estimate}}
		for i, f := range facts {
			y := 180 + i*46
			icon(dx+20, y, 20, 40, 16, subtle, f.glyph)
			text(dx+50, y, 120, 18, 12, subtle, 0, f.k)
			text(dx+50, y+18, 286, 22, 14, white, 0, f.v)
		}
		box(dx+20, 322, 316, 1, 0, line)
		badge, c, fill := "Subtitrare externă", green, greenBg
		if s.Embedded {
			badge = "Subtitrare integrată"
		}
		if !s.HasSub {
			badge, c, fill = "Lipsește subtitrarea", amber, amberBg
		}
		if s.Block != "" {
			badge, c, fill = "Sursă incompatibilă", red, 0x2e1a1a
		}
		if s.Done {
			badge, c, fill = "Subtitrare lipită în MP4", green, greenBg
		}
		box(dx+20, 338, 316, 64, 6, fill)
		icon(dx+32, 338, 20, 36, 16, c, icCaption)
		bold(dx+60, 342, 270, 28, 14, c, 0, badge)
		text(dx+60, 368, 268, 24, 12, white, 0, s.Track)
		if s.HasSub && !s.Done {
			button(4, dx+20, 414, 152, 32, "Schimbă", icCaption, 0)
			button(43, dx+180, 414, 156, 32, "Scoate", icClose, 0)
		} else if !s.Done {
			button(4, dx+20, 414, 316, 32, "Adaugă subtitrare", icAdd, 1)
		} else {
			button(67, dx+20, 414, 316, 32, "Deschide folderul", icFolder, 1)
		}
		note := s.Info
		if note == "" {
			note = "Subtitrarea va fi lipită permanent în imagine."
		}
		text(dx+20, 456, 316, 20, 12, subtle, 0, note)
		pre := 0
		if s.HasSub {
			pre = 6
		}
		button(pre, dx+20, barY-76, 160, 32, "Previzualizare", icView, 0)
		button(41, dx+188, barY-76, 100, 32, "Detalii", icInfo, 0)
		button(3, dx+296, barY-76, 40, 32, "", icDelete, 0)
	}

	// Export bar
	box(navW+1, barY, winW-navW-1, 1, 0, line)
	if s.Running {
		box(x0, barY+12, cw-232, 4, 2, raised)
		box(x0, barY+12, max(0, (cw-232)*s.Percent/100), 4, 2, gold)
		labels := []string{fmt.Sprintf("Scurs · %d%%", s.Percent), "Rămas", "Final", "Viteză"}
		values := []string{s.Clock.Elapsed, s.Clock.Remaining, s.Clock.Finish, s.Clock.FPS}
		step := (cw - 448) / 4
		for i, v := range values {
			c := white
			if i == 1 {
				c = gold
			}
			text(x0+i*step, barY+24, step-8, 18, 12, subtle, 0, labels[i])
			bold(x0+i*step, barY+42, step-8, 26, 16, c, 0, v)
		}
		button(30, x0+cw-208, barY+20, 208, 44, "Oprește", icStop, 0)
		shutdownToggle(a, s, x0+cw-428, barY+26, box, text)
		return
	}
	title := fmt.Sprintf("%d din %d pregătite pentru export", s.Ready, s.Count)
	if s.Count == 0 {
		title = "Profil de export"
	}
	if s.Missing > 0 {
		title = fmt.Sprintf("Cu subtitrare: %d   ·   Metadate de completat: %d", s.Ready+s.Missing, s.Missing)
	}
	if s.Busy {
		title = s.Status
	}
	bold(x0, barY+16, cw-460, 24, 15, white, 0, title)
	text(x0, barY+42, cw-460, 22, 12, subtle, 0, presetNames[s.Preset]+"   ·   "+[]string{"H.264", "H.265"}[s.Codec]+"   ·   "+fontLabel(s.Font))
	shutdownToggle(a, s, x0+cw-428, barY+26, box, text)
	id := 7
	if s.Ready+s.Missing == 0 {
		id = 0
	}
	v, glyph := "Începe encodarea", icPlay
	if s.Count > 0 && id == 0 {
		if !s.HasSub && s.Block == "" {
			id, v, glyph = 4, "Adaugă subtitrare", icCaption
		} else if !s.Done {
			id, v, glyph = 41, "Verifică detaliile", icInfo
		} else {
			v, glyph = "Export finalizat", icCheck
		}
	}
	button(id, x0+cw-208, barY+20, 208, 44, v, glyph, 1)
}

// shutdownToggle: "turn the PC off when the queue is done".
func shutdownToggle(a *[]tile, s screen, x, y int, box boxFn, text textFn) {
	c := bg
	if s.Hover == 68 || s.Focus == 68 {
		c = raised
	}
	box(x, y, 204, 32, 6, c)
	(*a)[len(*a)-1].ID = 68
	text(x+50, y, 150, 32, 12, subtle, 0, "Oprește PC-ul la final")
	if s.Shutdown {
		box(x+8, y+8, 32, 16, 8, gold)
		box(x+26, y+11, 10, 10, 5, goldInk)
	} else {
		box(x+8, y+8, 32, 16, 8, subtle)
		box(x+9, y+9, 30, 14, 7, field)
		box(x+12, y+12, 8, 8, 4, subtle)
	}
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

func fontLabel(f string) string {
	if f == "" {
		return fallbackFace
	}
	return f
}
