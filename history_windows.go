package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// histEntry: one finished export, kept in history.json for the Istoric page.
type histEntry struct {
	Name, Dest    string
	When          time.Time
	Before, After int64
	Seconds       int
	Notes         string
	Badges        []string
}

var history []histEntry
var runMark int // history entries from this index on belong to the last run

func historyFile() string {
	if vault == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(vault), "history.json")
}
func loadHistory() {
	if b, e := os.ReadFile(historyFile()); e == nil {
		json.Unmarshal(b, &history)
	}
	runMark = len(history)
}
func record(j *item, dest string, seconds int, notes string) {
	e := histEntry{Name: displayName(j.Job), Dest: dest, When: time.Now(), Seconds: seconds, Notes: notes}
	if st, err := os.Stat(j.Path); err == nil {
		e.Before = st.Size()
	}
	if st, err := os.Stat(dest); err == nil {
		e.After = st.Size()
	}
	_, e.Badges = badges(j.Job)
	history = append(history, e)
	if n := len(history) - 300; n > 0 {
		history = history[n:]
		runMark = max(0, runMark-n)
	}
	if f := historyFile(); f != "" {
		if b, err := json.Marshal(history); err == nil {
			os.WriteFile(f, b, 0600)
		}
	}
}

func gb(n int64) string { return sizeLabel(int(n / 1000000)) }

// historyView fills the Istoric page: newest first, the last run highlighted.
func historyView(s *screen) {
	var before, after int64
	secs, count := 0, 0
	for i := len(history) - 1; i >= 0; i-- {
		e := history[i]
		fresh := i >= runMark
		if fresh {
			before, after, secs, count = before+e.Before, after+e.After, secs+e.Seconds, count+1
		}
		if len(s.History) >= 7 {
			continue
		}
		line := e.When.Format("02.01.2006 15:04") + "   ·   " + hhmmss(e.Seconds)
		if e.Notes != "" {
			line += "   ·   " + e.Notes
		}
		r := histRow{Name: e.Name, Line: line, Badges: e.Badges, Fresh: fresh}
		if e.Before > 0 && e.After > 0 {
			r.Sizes = gb(e.Before) + "  →  " + gb(e.After)
			pct := int(100 - float64(e.After)*100/float64(e.Before))
			r.Saved = fmt.Sprintf("−%d%%", pct)
			r.Good = pct > 0
			if pct <= 0 {
				r.Saved = fmt.Sprintf("+%d%%", -pct)
			}
		}
		s.History = append(s.History, r)
	}
	switch {
	case count > 0:
		films := "filme"
		if count == 1 {
			films = "film"
		}
		s.HistSummary = fmt.Sprintf("Ultima rundă: %d %s  ·  %s  ·  durată %s", count, films, strings.TrimSpace(gb(before)+" → "+gb(after)), hhmmss(secs))
		if before > 0 {
			s.HistSummary += fmt.Sprintf("  ·  economie %d%%", int(100-float64(after)*100/float64(before)))
		}
	case len(history) > 0:
		s.HistSummary = fmt.Sprintf("%d exporturi salvate în istoric", len(history))
	}
}

func clearHistory() {
	history, runMark = nil, 0
	if f := historyFile(); f != "" {
		os.Remove(f)
	}
}
