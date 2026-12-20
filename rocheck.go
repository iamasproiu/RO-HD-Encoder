package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Common breakage in Romanian subtitles: cedilla letters (ş ţ instead of ș ț)
// and Windows-1250 text read as Latin-1 (ã º þ instead of ă ș ț).
var roFixes = []struct{ bad, good, kind string }{
	{"ş", "ș", "sedilă"}, {"ţ", "ț", "sedilă"}, {"Ş", "Ș", "sedilă"}, {"Ţ", "Ț", "sedilă"},
	{"ã", "ă", "cod"}, {"Ã", "Ă", "cod"}, {"º", "ș", "cod"}, {"ª", "Ș", "cod"}, {"þ", "ț", "cod"}, {"Þ", "Ț", "cod"},
}

var englishWords = regexp.MustCompile(`(?i)\b(the|you|and|what|this|that|is|are|i'm|don't|can't|it's|your|have|with|know|was|he's|she's|we're|they|just|there)\b`)
var roLetters = regexp.MustCompile(`[ăâîșțĂÂÎȘȚ]|\b(și|nu|să|că|în|eu|tu|el|ea|da|ce|cu|pe|la|de|mai|asta|acum)\b`)

// roCheck repairs the letters and reports what it changed and which cues
// look English (left untouched: a person decides).
type roReport struct {
	Cedilla, Codepage int
	English           []int // cue numbers
	Cues              int
}

func (r roReport) String() string {
	var parts []string
	if n := r.Cedilla + r.Codepage; n > 0 {
		parts = append(parts, fmt.Sprintf("%d litere corectate (ș, ț, ă)", n))
	}
	if n := len(r.English); n > 0 {
		list := []string{}
		for _, k := range r.English[:min(n, 4)] {
			list = append(list, fmt.Sprint(k))
		}
		more := ""
		if n > 4 {
			more = "…"
		}
		what := "replici par"
		if n == 1 {
			what = "replică pare"
		}
		parts = append(parts, fmt.Sprintf("%d %s în engleză (nr. %s%s)", n, what, strings.Join(list, ", "), more))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Verificare RO: " + strings.Join(parts, " · ")
}

func roCheck(s string) (string, roReport) {
	var r roReport
	for _, f := range roFixes {
		n := strings.Count(s, f.bad)
		if n == 0 {
			continue
		}
		if f.kind == "sedilă" {
			r.Cedilla += n
		} else {
			r.Codepage += n
		}
		s = strings.ReplaceAll(s, f.bad, f.good)
	}
	for k, block := range regexp.MustCompile(`\n[ \t]*\n+`).Split(strings.ReplaceAll(s, "\r", ""), -1) {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 3 {
			continue
		}
		r.Cues++
		text := strings.ToLower(strings.Join(lines[2:], " "))
		if len(englishWords.FindAllString(text, -1)) >= 2 && !roLetters.MatchString(text) {
			r.English = append(r.English, k+1)
		}
	}
	return s, r
}
