package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

var cueRE = regexp.MustCompile(`(?m)^([0-9]+:[0-9]{2}:[0-9]{2})[,.]([0-9]{2})[0-9][ \t]+-->[ \t]+([0-9]+:[0-9]{2}:[0-9]{2})[,.]([0-9]{2})[0-9].*$`)

func wrapRO(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r", ""))
	s = strings.NewReplacer("{", "｛", "}", "｝", "\\", "＼").Replace(s)
	lines := strings.Split(s, "\n")
	if len(lines) == 2 && utf8.RuneCountInString(lines[0]) <= 42 && utf8.RuneCountInString(lines[1]) <= 42 {
		return strings.Join(lines, `\N`)
	}
	words := strings.Fields(s)
	s = strings.Join(words, " ")
	n := utf8.RuneCountInString(s)
	if n <= 42 {
		return s
	}
	best := 1000000
	out := s
	for i := 1; i < len(words); i++ {
		a := strings.Join(words[:i], " ")
		b := strings.Join(words[i:], " ")
		l := utf8.RuneCountInString(a)
		r := n - l - 1
		score := max(l, r)*3 + max(0, max(l, r)-42)*100
		if l > r {
			score += 4
		}
		if strings.Contains(" de la pe în cu și că un o din să pentru ", " "+strings.ToLower(words[i-1])+" ") {
			score += 12
		}
		if strings.ContainsAny(words[i-1], ",.!?") {
			score -= 7
		}
		if score < best {
			best = score
			out = a + `\N` + b
		}
	}
	return out
}
func styledFilter(dir, s, size string, width, height int) string {
	return renderFilter(dir, s, size, width, height, false)
}

// subStyle: how the burned subtitle looks.
type subStyle struct {
	Size              string
	Width, Height     int
	Turbo             bool
	High, Yellow, Box bool
	HDR               string // "pq" or "hlg" when the export stays HDR
}

func renderStyled(dir, s string, j Job) string {
	hdr := ""
	if keepHDR(j) {
		hdr = j.HDR
	}
	size := j.Size
	if j.Res720 { // phone screens: one step larger
		size = map[string]string{"S": "M", "M": "L", "L": "L", "": "L"}[size]
	}
	return renderSub(dir, s, subStyle{size, j.Width, j.Height, j.Preset == "turbo", j.SubHigh, j.SubYellow, j.SubBox, hdr})
}
func renderFilter(dir, s, size string, width, height int, turbo bool) string {
	return renderSub(dir, s, subStyle{Size: size, Width: width, Height: height, Turbo: turbo})
}
func renderSub(dir, s string, st subStyle) string {
	size, width, height, turbo := st.Size, st.Width, st.Height, st.Turbo
	fontdir := filepath.Join(dir, "fonts")
	check(os.MkdirAll(fontdir, 0700))
	sf := subtitleFont()
	face := fallbackFace
	if sf.Path != "" {
		if b, e := os.ReadFile(sf.Path); e == nil {
			check(os.WriteFile(filepath.Join(fontdir, "subtitle"+strings.ToLower(filepath.Ext(sf.Path))), b, 0600))
			face = strings.ReplaceAll(sf.Face, ",", " ")
		}
	}
	fs := map[string]int{"S": 54, "M": 62, "L": 70}[size]
	if fs == 0 {
		fs = 62
	}
	if height > 0 && width > 0 {
		fs = int(float64(fs)*min(1.34, max(1.0, 0.5+0.5*float64(width)*9/(16*float64(height)))) + 0.5)
	}
	primary, outlineColour, border, outline := "&H00FFFFFF", "&H70000000", 1, "1.15"
	if st.Yellow {
		primary = "&H0000E6FF"
	}
	switch st.HDR {
	// Full white in HDR would be up to 10 000 nits. Keep the text at the
	// reference white of BT.2408 (203 nits): PQ signal 0.58, HLG 0.75.
	case "pq":
		primary = map[bool]string{false: "&H00949494", true: "&H00008594"}[st.Yellow]
	case "hlg":
		primary = map[bool]string{false: "&H00BFBFBF", true: "&H0000ACBF"}[st.Yellow]
	}
	if st.Box {
		// Opaque box (BorderStyle 3): the outline colour is the box, padding 9.
		outlineColour, border, outline = "&H58000000", 3, "9"
	}
	y := 1011
	if st.High {
		y = 931
	}
	var b strings.Builder
	fmt.Fprintf(&b, `[Script Info]
ScriptType: v4.00+
PlayResX: 1920
PlayResY: 1080
ScaledBorderAndShadow: yes
WrapStyle: 0

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: RO,%s,%d,%s,&H00FFFFFF,%s,&HFF000000,0,0,0,0,100,100,0,0,%d,%s,0,2,80,80,69,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
`, face, fs, primary, outlineColour, border, outline)
	s = strings.ReplaceAll(s, "\r", "")
	count := 0
	for _, block := range regexp.MustCompile(`\n[ \t]*\n+`).Split(s, -1) {
		m := cueRE.FindStringSubmatch(block)
		if m == nil {
			continue
		}
		t := wrapRO(block[strings.Index(block, m[0])+len(m[0]):])
		if t == "" {
			continue
		}
		start, end := m[1]+"."+m[2], m[3]+"."+m[4]
		if strings.HasPrefix(start, "0:") {
			start = "0" + start
		}
		if strings.HasPrefix(end, "0:") {
			end = "0" + end
		}
		styles := []string{
			fmt.Sprintf(`{\1c&H000000&\1a&H50&\3c&H000000&\3a&H55&\bord3.5\blur5.2\shad0\pos(961,%d)}`, y+4),
			fmt.Sprintf(`{\1c&H000000&\1a&H45&\3c&H000000&\3a&H48&\bord1.5\blur1.6\shad0\pos(961,%d)}`, y+2),
			fmt.Sprintf(`{\blur0.35\pos(960,%d)}`, y),
		}
		if turbo {
			styles = []string{fmt.Sprintf(`{\bord1.5\shad2\4c&H000000&\4a&H55&\pos(960,%d)}`, y)}
		}
		if st.Box {
			styles = []string{fmt.Sprintf(`{\pos(960,%d)}`, y)}
		}
		for layer, style := range styles {
			fmt.Fprintf(&b, "Dialogue: %d,%s,%s,RO,,0,0,0,,%s%s\n", layer, start, end, style, t)
		}
		count++
	}
	assert(count > 0, "Subtitrarea nu conține replici valide.")
	check(os.WriteFile(filepath.Join(dir, "ro.ass"), []byte(b.String()), 0600))
	return "ass=ro.ass:fontsdir=fonts"
}
