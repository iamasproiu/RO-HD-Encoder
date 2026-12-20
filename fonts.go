package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"
)

// subtitleFace is the font chosen for burned subtitles: the Netflix Sans
// installed on this computer (Medium preferred), else Segoe UI.
type subtitleFace struct {
	Path, Face, Where string
}

const fallbackFace = "Segoe UI"

// fontInfo reads the OpenType/TrueType name table: family (1), subfamily (2),
// full name (4), typographic family (16) and subfamily (17). libass matches the
// ASS Fontname against the family and full names it finds in fontsdir.
type fontInfo struct {
	Family, Style, Full string
}

func readFontInfo(b []byte) (fontInfo, bool) {
	var f fontInfo
	if len(b) < 12 {
		return f, false
	}
	tag := string(b[:4])
	if tag != "\x00\x01\x00\x00" && tag != "OTTO" && tag != "true" {
		return f, false
	}
	n := int(binary.BigEndian.Uint16(b[4:]))
	for i := 0; i < n; i++ {
		rec := 12 + 16*i
		if rec+16 > len(b) {
			return f, false
		}
		if string(b[rec:rec+4]) != "name" {
			continue
		}
		off := int(binary.BigEndian.Uint32(b[rec+8:]))
		size := int(binary.BigEndian.Uint32(b[rec+12:]))
		if off < 0 || size < 6 || off+size > len(b) {
			return f, false
		}
		t := b[off : off+size]
		count := int(binary.BigEndian.Uint16(t[2:]))
		strs := int(binary.BigEndian.Uint16(t[4:]))
		names := map[int]string{}
		rank := map[int]int{}
		for k := 0; k < count; k++ {
			r := 6 + 12*k
			if r+12 > len(t) {
				break
			}
			platform := binary.BigEndian.Uint16(t[r:])
			lang := binary.BigEndian.Uint16(t[r+4:])
			id := int(binary.BigEndian.Uint16(t[r+6:]))
			ln := int(binary.BigEndian.Uint16(t[r+8:]))
			so := strs + int(binary.BigEndian.Uint16(t[r+10:]))
			if so+ln > len(t) {
				continue
			}
			raw := t[so : so+ln]
			v, score := "", 0
			switch {
			case platform == 3 || platform == 0:
				u := make([]uint16, len(raw)/2)
				for x := range u {
					u[x] = binary.BigEndian.Uint16(raw[2*x:])
				}
				v = string(utf16.Decode(u))
				score = 2
				if platform == 3 && lang == 0x409 {
					score = 3
				}
			case platform == 1 && lang == 0:
				v, score = string(raw), 1
			}
			if v = strings.TrimSpace(v); v != "" && score > rank[id] {
				names[id], rank[id] = v, score
			}
		}
		f.Family = first(names[16], names[1])
		f.Style = first(names[17], names[2])
		f.Full = first(names[4], strings.TrimSpace(f.Family+" "+f.Style))
		return f, f.Family != ""
	}
	return f, false
}
func first(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// netflixRank orders candidates: Medium first, then Regular, then other
// upright weights; italic and condensed cuts last. Negative means "not usable".
func netflixRank(f fontInfo) int {
	if !strings.Contains(strings.ToLower(strings.ReplaceAll(f.Family+f.Full, " ", "")), "netflixsans") {
		return -1
	}
	s := strings.ToLower(f.Style + " " + f.Full)
	r := 50
	switch {
	case strings.Contains(s, "medium"):
		r = 100
	case strings.Contains(s, "regular") || strings.Contains(s, "book") || strings.TrimSpace(strings.ToLower(f.Style)) == "":
		r = 80
	case strings.Contains(s, "bold") && !strings.Contains(s, "black"):
		r = 60
	}
	if strings.Contains(s, "italic") || strings.Contains(s, "oblique") {
		r -= 60
	}
	if strings.Contains(s, "condensed") || strings.Contains(s, "icon") {
		r -= 30
	}
	return r
}

// pickNetflix chooses the best Netflix Sans file among paths. A file is read
// whole only if its name or registry entry already mentions Netflix.
func pickNetflix(paths []string) (string, fontInfo) {
	best, bestRank := "", -1
	var info fontInfo
	seen := map[string]bool{}
	for _, p := range paths {
		key := strings.ToLower(filepath.Clean(p))
		if seen[key] {
			continue
		}
		seen[key] = true
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".otf" && ext != ".ttf" {
			continue
		}
		b, e := os.ReadFile(p)
		if e != nil {
			continue
		}
		f, ok := readFontInfo(b)
		if !ok {
			continue
		}
		if r := netflixRank(f); r > bestRank {
			best, bestRank, info = p, r, f
		}
	}
	return best, info
}

var faceOnce sync.Once
var face subtitleFace

// subtitleFont looks once per run in the app's Fonts folder and in the fonts
// installed in Windows (for all users and for the current user).
func subtitleFont() subtitleFace {
	faceOnce.Do(func() {
		face = subtitleFace{Face: fallbackFace, Where: "Netflix Sans nu este instalat"}
		local, system := fontCandidates()
		for _, group := range []struct {
			paths []string
			where string
		}{{local, "din folderul aplicației"}, {system, "instalat în Windows"}} {
			if p, f := pickNetflix(group.paths); p != "" {
				face = subtitleFace{Path: p, Face: f.Full, Where: group.where}
				return
			}
		}
	})
	return face
}

// fontCandidates returns font files next to the app, then system fonts whose
// file name or registry entry mentions Netflix.
func fontCandidates() (local, system []string) {
	if exe, e := os.Executable(); e == nil {
		local = listFonts(filepath.Join(filepath.Dir(exe), "Fonts"), false)
	}
	return local, systemFontFiles()
}
func listFonts(dir string, netflixOnly bool) []string {
	items, _ := os.ReadDir(dir)
	var out []string
	for _, it := range items {
		n := strings.ToLower(it.Name())
		if it.IsDir() || netflixOnly && !strings.Contains(strings.ReplaceAll(n, " ", ""), "netflix") {
			continue
		}
		out = append(out, filepath.Join(dir, it.Name()))
	}
	return out
}
