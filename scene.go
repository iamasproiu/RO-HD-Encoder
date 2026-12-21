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
	icSound    = "\ue767"
	icAuto     = "\ue945"
	icPause    = "\ue769"
	icGlobe    = "\ue774"
	icScreen   = "\ue7f4"
	icDrive    = "\ueda2"
	icBright   = "\ue706"
	icDown2    = "\ue74b"
	icColor    = "\ue790"
	icBrush    = "\ue771"
	icMic      = "\ue720"
	icSpeakers = "\ue7f5"
	icEdit     = "\ue70f"
	icRename   = "\ue8ac"
	icWarn     = "\ue7ba"
	icDownload = "\ue896"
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
type histRow struct {
	Name, Line, Sizes, Saved string
	Badges                   []string
	Fresh, Good              bool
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
	Shutdown, SubHigh, SubYellow, SubBox, Dialog          bool
	ToSDR, Surround, Res720, SoftSub, AutoSync, AutoSubs  bool
	Paused, OSKeySaved, OSBuiltin                         bool
	NameStyle                                             int
	WatchDir, NameExample                                 string
	SrcBadges, OutBadges                                  []string
	History                                               []histRow
	HistSummary                                           string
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
	// tileIcon: the rounded icon square at the start of a settings row.
	tileIcon := func(x, y int, glyph string) {
		box(x, y, 36, 36, 8, raised)
		icon(x, y, 36, 36, 18, gold, glyph)
	}
	toggle := func(id, x, y, w int, glyph, title, hint string, on bool) {
		c := surface
		if s.Hover == id || s.Focus == id {
			c = raised
		}
		card(x, y, w, 64, c)
		a[len(a)-1].ID = id
		text(x+64, y+12, w-214, 22, 14, white, 0, title)
		text(x+64, y+34, w-214, 18, 12, subtle, 0, hint)
		tileIcon(x+16, y+14, glyph)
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
	settings := s.Page == 1 || s.Page >= 3 && s.Page <= 6
	for i, n := range []struct {
		id     int
		v, g   string
		active bool
	}{{46, "Filme", icFilm, s.Page == 0 || s.Page == 2}, {36, "Istoric", icClock, s.Page == 7}, {40, "Video", icVideo, s.Page == 1}, {80, "Subtitrare", icCaption, s.Page == 3}, {33, "Sunet", icSound, s.Page == 5}, {34, "Automat", icAuto, s.Page == 6}, {81, "General", icSettings, s.Page == 4}} {
		id := n.id
		if s.Busy {
			id = 0
		}
		y := 88 + i*44
		if i >= 2 {
			y += 28
		}
		if i == 2 {
			text(24, y-24, 180, 20, 12, faint, 0, "SETĂRI")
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
	// Windows 11 settings rows: title and a short explanation on the left,
	// the control on the right.
	section := func(y int, v string) { bold(x0+2, y, cw, 22, 14, white, 0, v) }
	setting := func(y int, glyph, title, hint string, controlW int) {
		card(x0, y, cw, 64, surface)
		tileIcon(x0+16, y+14, glyph)
		text(x0+64, y+12, cw-controlW-100, 22, 14, white, 0, title)
		text(x0+64, y+34, cw-controlW-100, 18, 12, subtle, 0, hint)
	}
	choice := func(y int, glyph, title, hint string, ids []int, labels []string, sel, w int) {
		setting(y, glyph, title, hint, w)
		segment(ids, labels, sel, x0+cw-16-w, y+14, w+8, 36)
	}
	if settings {
		bold(x0, 28, 500, 40, 28, white, 0, map[int]string{1: "Video", 3: "Subtitrare", 4: "General", 5: "Sunet", 6: "Automat"}[s.Page])
		text(x0, 66, 600, 20, 13, subtle, 0, map[int]string{
			1: "Calitate, format și mărimea fișierului",
			3: "Cum apare subtitrarea în film",
			4: "Unde se salvează filmele și serviciile online",
			5: "Pistele audio din MP4",
			6: "Ce face aplicația singură"}[s.Page])
		button(42, x0+cw-120, 30, 120, 36, "Gata", icCheck, 1)
	}
	switch s.Page {
	case 0:
		films(&a, s, x0, cw, box, text, bold, icon, label, card, button, chip)
	case 1:
		section(100, "Calitate")
		choice(128, icSpeed, "Viteză", []string{
			"Placa NVIDIA · cea mai bună imagine",
			"Placa NVIDIA · mai rapid, aceeași calitate",
			"Fără placă NVIDIA · mai lent",
			"Cel mai rapid · pentru teste"}[s.Preset], []int{50, 51, 52, 61}, []string{"Echilibrat", "Rapid", "Procesor", "Turbo"}, s.Preset, 440)
		choice(200, icVideo, "Format video", []string{
			"Merge pe orice televizor, telefon și browser",
			"Fișier cu ~40% mai mic, la aceeași calitate",
			"Cel mai mic fișier · placă RTX 40 sau mai nouă"}[s.Codec], []int{70, 71, 91}, []string{"H.264", "H.265", "AV1"}, s.Codec, 330)
		choice(272, icScreen, "Rezoluție", []string{
			"Filmele 4K ajung la 1080p, restul rămân la fel",
			"Fișier mic pentru telefon, subtitrare mai mare"}[b2i(s.Res720)], []int{92, 93}, []string{"Până la 1080p", "720p · telefon"}, b2i(s.Res720), 330)
		section(354, "Mărime și HDR")
		choice(382, icDrive, "Mărimea fișierului", []string{
			"Niciodată mai mare decât filmul original",
			"Încape pe stick-uri USB FAT32",
			"Bun pentru telefon și tabletă",
			"Pentru trimis · calitate mai slabă la filme lungi"}[s.SizeCap], []int{72, 73, 74, 75}, []string{"Ca originalul", "4 GB", "2 GB", "1 GB"}, s.SizeCap, 440)
		choice(454, icBright, "Filme HDR și Dolby Vision", []string{
			"Culori ca în original, pentru ecrane HDR",
			"Culori corecte pe orice ecran · mai lent"}[b2i(s.ToSDR)], []int{88, 89}, []string{"Păstrează HDR", "Convertește în SDR"}, b2i(s.ToSDR), 380)
		text(x0+2, 530, cw, 20, 12, faint, 0, "Opțiunile HDR se aplică doar filmelor HDR. Celelalte se encodează normal, cu formatul ales mai sus.")
	case 3:
		section(100, "Mod")
		choice(128, icCaption, "Cum apare subtitrarea", []string{
			"Merge pe orice ecran · filmul se reencodează",
			"Export în câteva secunde, calitate identică · se poate opri din player"}[b2i(s.SoftSub)], []int{94, 95}, []string{"Lipită în imagine", "Pistă separată"}, b2i(s.SoftSub), 380)
		section(208, "Corectare")
		toggle(96, x0, 236, cw, icSync, "Corectează subtitrarea automat", "Potrivește replicile cu vocea și repară replicile prea scurte sau suprapuse. Oprit: exact cum e fișierul", s.AutoSync)
		aspect := "Aspect"
		if s.SoftSub {
			aspect = "Aspect · doar pentru subtitrarea lipită"
		}
		section(316, aspect)
		order := []int{1, 0, 2}[s.Size] // combo: Medie, Mică, Mare → shown Mică, Medie, Mare
		choice(344, icFont, "Mărime", "Font: "+fontLabel(s.Font), []int{54, 53, 55}, []string{"Mică", "Medie", "Mare"}, order, 330)
		choice(416, icDown2, "Poziție", "Mai sus dacă televizorul taie marginea", []int{82, 83}, []string{"Jos", "Mai sus"}, b2i(s.SubHigh), 330)
		half := (cw - 12) / 2
		pair := func(x, y int, glyph, title string, ids []int, labels []string, sel int) {
			card(x, y, half, 64, surface)
			tileIcon(x+16, y+14, glyph)
			text(x+64, y+21, half-280, 22, 14, white, 0, title)
			segment(ids, labels, sel, x+half-216, y+14, 208, 36)
		}
		pair(x0, 488, icColor, "Culoare", []int{84, 85}, []string{"Alb", "Galben"}, b2i(s.SubYellow))
		pair(x0+half+12, 488, icBrush, "Fundal", []int{86, 87}, []string{"Contur", "Casetă"}, b2i(s.SubBox))
		if s.SoftSub {
			text(x0+2, 562, cw, 20, 12, faint, 0, "Pista separată folosește stilul playerului. Unele televizoare vechi nu o afișează: atunci alege „Lipită în imagine”.")
		}
	case 5:
		section(100, "Pistele din MP4")
		toggle(79, x0, 128, cw, icMic, "Dialog clar", "La filmele 5.1 vocile sunt aduse în față, exploziile mai încet, volum egal", s.Dialog)
		toggle(90, x0, 200, cw, icSpeakers, "Păstrează sunetul surround original", "Doar la filmele 5.1, 7.1 sau Atmos: a doua pistă lângă cea stereo, Atmos E-AC-3 copiat întocmai", s.Surround)
		text(x0+2, 280, cw, 20, 12, faint, 0, "Prima pistă e mereu stereo, ca să meargă pe orice aparat. Pista audio a filmului se alege la fiecare film, în Detalii.")
	case 6:
		section(100, "Subtitrare")
		toggle(97, x0, 128, cw, icDownload, "Caută subtitrare pe OpenSubtitles", "Când filmul adăugat nu are subtitrare în română", s.AutoSubs)
		section(210, "Filme")
		toggle(60, x0, 238, cw, icInfo, "Detalii film automat", "Titlu, an, gen, descriere și poster de pe TMDB când adaugi filme", s.Wiki)
		watch := "Filmele puse aici se adaugă și se encodează singure"
		if s.WatchDir != "" {
			watch = s.WatchDir
		}
		setting(310, icView, "Folder urmărit", watch, 272)
		if s.WatchDir != "" {
			button(47, x0+cw-288, 326, 160, 32, "Schimbă", icFolder, 0)
			button(48, x0+cw-120, 326, 104, 32, "Oprește", icClose, 0)
		} else {
			button(47, x0+cw-176, 326, 160, 32, "Alege folder", icFolder, 0)
		}
	case 4:
		section(100, "Fișiere")
		where := "Folderul „RO HD” de lângă fiecare film"
		if s.OutDir != "" {
			where = s.OutDir
		}
		setting(128, icFolder, "Folder de export", where, 320)
		button(76, x0+cw-328, 144, 160, 32, "Alege folder", icFolder, 0)
		kind := 0
		if s.OutDir == "" {
			kind = 3
		}
		button(77, x0+cw-160, 144, 144, 32, "Lângă film", icFilm, kind)
		choice(200, icRename, "Numele fișierului", "Exemplu: "+s.NameExample, []int{24, 25, 26, 27}, []string{"Titlu.Film.2014", "Titlu (2014)", "titlu-2014", "titlu_2014"}, s.NameStyle, 440)
		toggle(56, x0, 272, cw, icWarn, "Cere titlu și descriere în română", "Avertizează înainte de export dacă lipsesc", s.Require)
		section(354, "Servicii online")
		tmdb := "Inclus în aplicație · poți pune cheia ta"
		if s.KeySaved {
			tmdb = "Cheia ta, protejată de Windows · golește ca s-o ștergi"
		} else if !s.Builtin {
			tmdb = "Cheie gratuită de pe themoviedb.org"
		}
		opensubs := "Cheie API gratuită de pe opensubtitles.com"
		if s.OSKeySaved {
			opensubs = "Cheia ta, protejată de Windows · golește ca s-o ștergi"
		} else if s.OSBuiltin {
			opensubs = "Inclus în aplicație · poți pune cheia ta"
		}
		for i, k := range keyFields() {
			setting(382+i*72, []string{icInfo, icCaption}[i], []string{"TMDB · detalii film", "OpenSubtitles · subtitrări"}[i], []string{tmdb, opensubs}[i], k.w)
			box(x0+k.x, k.y, k.w, k.h, 4, stroke)
			box(x0+k.x+1, k.y+1, k.w-2, k.h-2, 3, field)
			box(x0+k.x+1, k.y+k.h-1, k.w-2, 1, 0, subtle)
		}
	case 7:
		bold(x0, 28, 500, 40, 28, white, 0, "Istoric")
		text(x0, 66, 600, 20, 13, subtle, 0, "Raportul exporturilor: mărime înainte și după, durată, sincronizare și corecturi")
		if len(s.History) > 0 {
			button(37, x0+cw-196, 30, 196, 36, "Golește istoricul", icDelete, 2)
		}
		if s.HistSummary != "" {
			box(x0, 100, cw, 44, 8, goldTint)
			icon(x0+14, 100, 24, 44, 18, gold, icCheck)
			bold(x0+46, 100, cw-60, 44, 14, gold, 0, s.HistSummary)
		}
		if len(s.History) == 0 {
			card(x0, 160, cw, 200, surface)
			icon(x0, 190, cw, 48, 32, faint, icClock)
			text(x0, 246, cw, 24, 14, subtle, 1, "Aici apare raportul după fiecare export.")
		}
		for i, r := range s.History {
			y := 160 + i*72
			c := surface
			if s.Hover == 200+i {
				c = raised
			}
			card(x0, y, cw, 64, c)
			a[len(a)-1].ID = 200 + i
			bold(x0+20, y+10, cw-380, 22, 14, white, 0, r.Name)
			text(x0+20, y+34, cw-380, 20, 12, subtle, 0, r.Line)
			if r.Fresh {
				box(x0, y+18, 3, 28, 2, gold)
			}
			text(x0+cw-352, y+10, 250, 22, 13, white, 2, r.Sizes)
			if r.Saved != "" {
				ink, fill := green, greenBg
				if !r.Good {
					ink, fill = amber, amberBg
				}
				box(x0+cw-92, y+10, 72, 22, 11, fill)
				bold(x0+cw-92, y+10, 72, 22, 12, ink, 1, r.Saved)
			}
			badgeRow(&a, x0+cw-352+250-badgeWidth(r.Badges), y+36, r.Badges, box, text, bold)
		}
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
		button(4, x0+16, 486, 120, 32, "Adaugă", icAdd, 0)
		button(6, x0+144, 486, 160, 32, "Previzualizare", icView, 0)
		button(65, x0+312, 486, 160, 32, "Sincronizează", icSync, 0)
		text(x0+480, 486, cw-480-240, 32, 13, subtle, 2, "Decalaj "+s.Offset)
		button(62, x0+cw-232, 486, 68, 32, "−0,5 s", "", 0)
		button(63, x0+cw-160, 486, 68, 32, "+0,5 s", "", 0)
		button(64, x0+cw-88, 486, 72, 32, "0 s", "", 0)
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

// keyFields: the TMDB (20) and OpenSubtitles (22) key boxes on the General
// page, x relative to the content column.
func keyFields() []formField {
	cw := winW - navW - 64
	return []formField{{20, cw - 376, 398, 360, 32, ""}, {22, cw - 376, 470, 360, 32, ""}}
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
		bold(dx+20, 116, 316, 28, 18, white, 0, s.SelectedName)
		badgeRow(a, dx+20, 148, s.SrcBadges, box, text, bold)
		facts := []struct{ glyph, k, v string }{{icClock, "Durată", s.Runtime}, {icVideo, "Fișier de ieșire", s.Output}, {icFolder, "Mărime estimată", s.Estimate}}
		for i, f := range facts {
			y := 178 + i*42
			icon(dx+20, y, 20, 40, 16, subtle, f.glyph)
			text(dx+50, y, 120, 18, 12, subtle, 0, f.k)
			text(dx+50, y+18, 286, 22, 14, white, 0, f.v)
		}
		if len(s.OutBadges) > 0 {
			text(dx+20, 304, 60, 20, 12, subtle, 0, "Export")
			badgeRow(a, dx+76, 304, s.OutBadges, box, text, bold)
		}
		box(dx+20, 332, 316, 1, 0, line)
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
		box(dx+20, 344, 316, 58, 6, fill)
		icon(dx+32, 344, 20, 34, 16, c, icCaption)
		bold(dx+60, 346, 270, 28, 14, c, 0, badge)
		text(dx+60, 370, 268, 24, 12, white, 0, s.Track)
		if s.HasSub && !s.Done {
			button(4, dx+20, 414, 152, 32, "Schimbă", icCaption, 0)
			button(43, dx+180, 414, 156, 32, "Scoate", icClose, 0)
		} else if !s.Done && s.Block == "" {
			button(4, dx+20, 414, 152, 32, "Adaugă", icAdd, 1)
			button(66, dx+180, 414, 156, 32, "Caută online", icGlobe, 0)
		} else if !s.Done {
			button(4, dx+20, 414, 316, 32, "Adaugă subtitrare", icAdd, 0)
		} else {
			button(67, dx+20, 414, 316, 32, "Deschide folderul", icFolder, 1)
		}
		note := s.Info
		if note == "" {
			note = "Subtitrarea va fi lipită permanent în imagine."
			if s.SoftSub {
				note = "Subtitrarea va fi o pistă separată, fără reencodare."
			}
		}
		text(dx+20, 454, 316, 52, 12, subtle, 4, note) // wraps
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
		bw := cw - 500
		box(x0, barY+12, bw, 4, 2, raised)
		fill := gold
		if s.Paused {
			fill = subtle
		}
		box(x0, barY+12, max(0, bw*s.Percent/100), 4, 2, fill)
		remaining := "Rămas"
		if s.Clock.Finish != "" && s.Clock.Finish != "—" && !s.Paused {
			remaining += " · gata " + s.Clock.Finish
		}
		labels := []string{fmt.Sprintf("Scurs · %d%%", s.Percent), remaining, "Viteză"}
		values := []string{s.Clock.Elapsed, s.Clock.Remaining, s.Clock.FPS}
		if s.Paused {
			values[1], values[2] = "În pauză", "—"
		}
		cols := []int{0, 100, 252, bw}
		for i, v := range values {
			c := white
			if i == 1 {
				c = gold
			}
			text(x0+cols[i], barY+24, cols[i+1]-cols[i]-8, 18, 12, subtle, 0, labels[i])
			bold(x0+cols[i], barY+42, cols[i+1]-cols[i]-8, 26, 16, c, 0, v)
		}
		if s.Paused {
			button(35, x0+cw-272, barY+20, 132, 44, "Continuă", icPlay, 1)
		} else {
			button(35, x0+cw-272, barY+20, 132, 44, "Pauză", icPause, 0)
		}
		button(30, x0+cw-132, barY+20, 132, 44, "Oprește", icStop, 0)
		shutdownToggle(a, s, x0+cw-484, barY+26, box, text)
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
	mode := fontLabel(s.Font)
	if s.SoftSub {
		mode = "Subtitrare pe pistă separată, fără reencodare"
	}
	profile := presetNames[s.Preset] + "   ·   " + []string{"H.264", "H.265", "AV1"}[s.Codec] + map[bool]string{true: " 720p", false: ""}[s.Res720] + "   ·   " + mode
	if s.SoftSub {
		profile = mode
	}
	text(x0, barY+42, cw-460, 22, 12, subtle, 0, profile)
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

// badgeRow draws streaming-app style labels: 4K, HDR10, Dolby Vision, Atmos…
// (plain text, no trademark logos).
func badgeRow(a *[]tile, x, y int, list []string, box boxFn, text, bold textFn) {
	for _, v := range list {
		w := len([]rune(v))*7 + 14
		ink, fill, border := white, raised, stroke
		switch v {
		case "4K", "HDR10", "HLG", "Dolby Vision", "Atmos":
			ink, fill, border = gold, goldTint, 0x5a4a22
		}
		box(x, y, w, 20, 4, border)
		box(x+1, y+1, w-2, 18, 3, fill)
		bold(x, y, w, 20, 11, ink, 1, v)
		x += w + 6
	}
}

func badgeWidth(list []string) int {
	w := 0
	for _, v := range list {
		w += len([]rune(v))*7 + 14 + 6
	}
	return max(0, w-6)
}
