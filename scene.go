package main

import "fmt"

const (
	bg      = 0x101012
	surface = 0x1b1b1f
	line    = 0x313136
	gold    = 0xffce73
	white   = 0xf5f5f7
	subtle  = 0xaaaab4
	field   = 0x27272c
)

type tile struct {
	X, Y, W, H, R, Color, Size, Align, ID int
	Text                                  string
}
type row struct {
	Index                    int
	Name, Source, Sub, State string
	Selected, Ready, Done    bool
}
type screen struct {
	Clock                                                 clockView
	Wiki, KeySaved, HasSeed, Builtin                      bool
	SelectedName, SelectedInfo, Track, Output, Block      string
	Missing                                               int
	Embedded, Done                                        bool
	Page, Focus, Hover, Count, First, Ready, Preset, Size int
	Busy, Running, Require, HasSub                        bool
	Status, Info, Source, Font                            string
	Rows                                                  []row
	Percent                                               int
}

func layout(s screen) []tile {
	a := []tile{}
	box := func(x, y, w, h, r, c int) { a = append(a, tile{X: x, Y: y, W: w, H: h, R: r, Color: c}) }
	text := func(x, y, w, h, n, c, align int, v string) {
		a = append(a, tile{X: x, Y: y, W: w, H: h, Size: n, Color: c, Align: align, Text: v})
	}
	left := func(x, y, w, n, c int, v string) { text(x, y, w, n+10, n, c, 0, v) }
	button := func(id, x, y, w, h int, v string, primary bool) {
		c, t := 0x2b2b30, white
		if primary {
			c, t = gold, 0x231909
		}
		if s.Busy && id != 30 {
			id = 0
		}
		if id == 0 {
			c, t = 0x242428, 0x8c8c95
		} else if s.Hover == id || s.Focus == id {
			if primary {
				c = 0xffdf9f
			} else {
				c = 0x44444b
			}
		}
		box(x, y, w, h, 12, c)
		a[len(a)-1].ID = id
		text(x, y, w, h, 15, t, 1, v)
	}
	box(0, 0, 950, 630, 0, bg)
	box(28, 11, 56, 56, -1, 0)
	left(98, 22, 300, 23, white, "RO HD Encoder")
	box(30, 78, 890, 1, 0, line)
	if s.Page == 0 {
		if s.Count > 0 && s.HasSub && !s.Busy {
			button(59, 550, 20, 238, 38, "Test viteză NVENC", false)
		}
		button(40, 804, 20, 116, 38, "Setări", false)
		if s.Count == 0 {
			box(30, 108, 890, 408, 24, line)
			box(31, 109, 888, 406, 23, surface)
			box(441, 177, 68, 68, 22, 0x392f21)
			text(441, 177, 68, 68, 30, gold, 1, "▶")
			text(80, 264, 790, 42, 30, white, 1, "Adaugă primul film")
			text(55, 312, 840, 28, 17, subtle, 1, "Trage filmele aici sau alege mai multe fișiere de pe calculator.")
			button(2, 380, 365, 190, 46, "＋  Alege filme", true)
			text(80, 431, 790, 24, 14, subtle, 1, "MKV   ·   MP4   ·   MOV   ·   AVI   ·   M4V   ·   TS   ·   WebM")
		} else {
			left(30, 94, 226, 21, white, fmt.Sprintf("Filme  ·  %d", s.Count))
			if s.Count > 5 {
				button(44, 196, 93, 36, 34, "‹", false)
				text(232, 93, 70, 34, 14, subtle, 1, fmt.Sprintf("%d / %d", s.First/5+1, (s.Count+4)/5))
				button(45, 302, 93, 36, 34, "›", false)
			}
			button(2, 350, 91, 144, 38, "+  Adaugă filme", false)
			left(520, 94, 350, 21, white, "Filmul selectat")
			green := 0x88e9bb
			for i, r := range s.Rows {
				y := 143 + i*78
				c := surface
				if s.Hover == 100+r.Index {
					c = field
				}
				if r.Selected {
					box(30, y, 464, 71, 14, 0xb38b46)
					c = 0x29251e
				}
				box(31, y+1, 462, 69, 13, c)
				a[len(a)-1].ID = 100 + r.Index
				text(39, y+6, 43, 29, 14, subtle, 1, fmt.Sprintf("%02d", r.Index+1))
				left(85, y+5, 388, 17, white, r.Name)
				badge := "Subtitrare adăugată"
				color := green
				if r.Sub == "Fără subtitrare" {
					badge = "Fără subtitrare"
					color = gold
				}
				if r.Done {
					badge = "Subtitrare lipită"
				}
				box(86, y+46, 8, 8, 4, color)
				left(102, y+38, 178, 14, color, badge)
				stateColor := subtle
				if r.State == "În curs" {
					stateColor = gold
				}
				text(280, y+35, 195, 30, 14, stateColor, 2, r.State)
			}
			box(520, 143, 400, 383, 18, surface)
			left(542, 156, 354, 20, white, s.SelectedName)
			left(542, 186, 354, 14, subtle, s.SelectedInfo)
			box(542, 220, 356, 1, 0, line)
			badge := "Subtitrare externă"
			c := green
			shade := 0x17342d
			if s.Embedded {
				badge = "Subtitrare integrată"
			}
			if !s.HasSub {
				badge = "Lipsește subtitrarea"
				c = gold
				shade = 0x382e1a
			}
			if s.Block != "" {
				badge = "Sursă incompatibilă"
				c = gold
				shade = 0x382e1a
			}
			if s.Done {
				badge = "Subtitrare lipită în MP4"
			}
			box(540, 235, 360, 76, 12, shade)
			box(556, 255, 9, 9, 5, c)
			left(575, 245, 309, 17, c, badge)
			left(556, 274, 325, 15, white, s.Track)
			change := "Adaugă subtitrare"
			pre := 0
			if s.HasSub {
				change = "Schimbă ▾"
				pre = 6
			}
			if s.HasSub && !s.Done {
				button(4, 540, 323, 110, 36, change, false)
				button(43, 657, 323, 86, 36, "Scoate", false)
				button(pre, 750, 323, 150, 36, "Previzualizare", false)
			} else if s.Done {
				button(6, 540, 323, 360, 36, "Previzualizare", false)
			} else {
				button(4, 540, 323, 360, 36, change, false)
			}
			left(542, 374, 350, 14, subtle, "Fișier de ieșire")
			left(542, 397, 350, 16, white, s.Output)
			note := s.Info
			if note == "" {
				note = "Subtitrarea va fi lipită permanent în imagine."
			}
			left(542, 430, 354, 14, subtle, note)
			button(41, 540, 469, 178, 38, "Detalii film", false)
			button(3, 728, 469, 172, 38, "Elimină filmul", false)
		}
		box(30, 540, 890, 1, 0, line)
		if s.Running {
			box(30, 538, 890*s.Percent/100, 4, 2, gold)
		}
		title := fmt.Sprintf("%d din %d pregătite", s.Ready, s.Count)
		if s.Count == 0 {
			title = "Profil de export"
		}
		if s.Missing > 0 {
			title = fmt.Sprintf("Cu subtitrare: %d   ·   Metadate de completat: %d", s.Ready+s.Missing, s.Missing)
		}
		if s.Busy {
			title = s.Status
		}
		if !s.Running {
			left(30, 556, 636, 17, white, title)
			left(30, 583, 630, 14, subtle, []string{"NVENC echilibrat", "NVENC rapid", "CPU x264", "NVENC Turbo P1"}[s.Preset]+"   ·   H.264   ·   AAC   ·   "+fontLabel(s.Font))
		} else {

			labels := []string{"Progres", "Timp scurs", "Timp rămas estimat", "Final estimat", "Viteză"}
			values := []string{fmt.Sprintf("%d%%", s.Percent), s.Clock.Elapsed, s.Clock.Remaining, s.Clock.Finish, s.Clock.FPS}
			xs := []int{30, 130, 263, 438, 571}
			ws := []int{94, 125, 170, 126, 126}
			for i, v := range values {
				c := white
				if i == 2 {
					c = gold
				}
				left(xs[i], 550, ws[i], 14, subtle, labels[i])
				left(xs[i], 576, ws[i], 20, c, v)
			}
			button(30, 704, 561, 216, 46, "Oprește", false)
		}
		if !s.Running {
			id := 7
			if s.Ready+s.Missing == 0 {
				id = 0
			}
			label := "Începe encodarea"
			if s.Count > 0 && id == 0 {
				if !s.HasSub && s.Block == "" {
					id = 4
					label = "Adaugă subtitrare"
				} else if !s.Done {
					label = "Verifică detaliile"
					id = 41
				} else {
					label = "Export finalizat"
				}
			}
			button(id, 704, 561, 216, 46, label, true)
		}
	} else {
		button(42, 796, 20, 124, 38, "Gata", true)
		if s.Page == 1 {
			left(88, 100, 650, 26, white, "Setări de export")
			left(88, 164, 600, 16, subtle, "Encodare video")
			for i, v := range []string{"Echilibrat P3", "Rapid P1", "CPU x264", "Turbo P1"} {
				button([]int{50, 51, 52, 61}[i], 88+i*195, 200, 187, 44, v, s.Preset == i)
			}
			left(88, 270, 772, 16, subtle, "Dimensiunea subtitrării   ·   Font: "+fontLabel(s.Font))
			for i, v := range []string{"Medie", "Mică", "Mare"} {
				button(53+i, 88+i*262, 306, 248, 44, v, s.Size == i)
			}
			keyLabel := "TMDB opțional   ·   Fără cheie poți căuta pe Wikipedia RO"
			if s.Builtin {
				keyLabel = "TMDB inclus în aplicație   ·   Opțional, poți folosi cheia ta"
			} else if s.HasSeed {
				keyLabel = "TMDB   ·   Introdu codul de activare din conversație și apasă Gata"
			}
			if s.KeySaved {
				keyLabel = "TMDB   ·   Cheie salvată pentru contul tău Windows"
				button(57, 690, 375, 170, 34, "Șterge cheia", false)
			}
			left(88, 383, 600, 16, subtle, keyLabel)
			box(88, 418, 772, 44, 10, field)
			v := "○   Cere titlu și descriere în română"
			if s.Require {
				v = "✓   Cere titlu și descriere în română"
			}
			button(58, 510, 487, 350, 40, "Verifică actualizările", false)
			button(56, 88, 487, 355, 40, v, false)
			label := "○   Caută automat pe Wikipedia RO fără cheie TMDB (trimite titlul și anul)"
			if s.Wiki {
				label = "✓   Căutare automată pe Wikipedia RO când lipsește cheia TMDB"
			}
			button(60, 88, 544, 772, 40, label, s.Wiki)
		} else {
			left(68, 96, 810, 22, white, s.Source)
			for _, f := range []struct {
				x, y, w, h int
				t          string
			}{{68, 165, 490, 40, "Titlu în engleză"}, {570, 165, 108, 40, "An"}, {68, 248, 502, 40, "Titlu în română"}, {582, 248, 300, 40, "Gen"}, {68, 330, 814, 92, "Descriere în română"}} {
				left(f.x, f.y-29, f.w, 14, subtle, f.t)
				box(f.x, f.y, f.w, f.h, 10, field)
			}
			button(5, 690, 165, 192, 40, "Caută detalii", false)
			left(68, 440, 440, 15, subtle, "Pistă de subtitrare")
			left(630, 440, 240, 15, subtle, "Codificarea textului")
			button(4, 68, 522, 184, 39, "＋  Subtitrare", false)
			button(6, 264, 522, 172, 39, "Previzualizare", false)
			left(68, 574, 830, 14, gold, s.Info)
		}
	}
	return a
}

func fontLabel(f string) string {
	if f == "" {
		return fallbackFace
	}
	return f
}
