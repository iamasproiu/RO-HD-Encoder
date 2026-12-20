package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var srtTime = regexp.MustCompile(`(\d+):(\d\d):(\d\d)[,.](\d{1,3})`)
var srtCue = regexp.MustCompile(`(?m)^(\d+:\d\d:\d\d[,.]\d+)[ \t]+-->[ \t]+(\d+:\d\d:\d\d[,.]\d+)`)

func srtSeconds(v string) float64 {
	m := srtTime.FindStringSubmatch(v)
	if m == nil {
		return 0
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	s, _ := strconv.Atoi(m[3])
	ms, _ := strconv.Atoi((m[4] + "00")[:3])
	return float64(h*3600+mi*60+s) + float64(ms)/1000
}
func srtStamp(t float64) string {
	n := int(t*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", n/3600000, n/60000%60, n/1000%60, n%1000)
}

// shiftSRT moves every cue by offset seconds; cues that end before the film
// starts are dropped, starts below zero are clamped.
func shiftSRT(s string, offset float64) string {
	if offset == 0 {
		return s
	}
	blocks := regexp.MustCompile(`\n[ \t]*\n+`).Split(strings.ReplaceAll(s, "\r", ""), -1)
	out := []string{}
	for _, b := range blocks {
		m := srtCue.FindStringSubmatchIndex(b)
		if m == nil {
			continue
		}
		start := srtSeconds(b[m[2]:m[3]]) + offset
		end := srtSeconds(b[m[4]:m[5]]) + offset
		if end <= 0 {
			continue
		}
		out = append(out, b[:m[0]]+srtStamp(max(0, start))+" --> "+srtStamp(end)+b[m[1]:])
	}
	return strings.Join(out, "\n\n") + "\n"
}

// cueTimes returns the start and end of every cue.
func cueTimes(s string) (starts, ends []float64) {
	for _, m := range srtCue.FindAllStringSubmatch(s, -1) {
		starts = append(starts, srtSeconds(m[1]))
		ends = append(ends, srtSeconds(m[2]))
	}
	return
}

// syncWarning compares the subtitle with the film: a subtitle made for
// another cut usually ends after the film or far before its end.
func syncWarning(s string, duration, offset float64) string {
	_, ends := cueTimes(s)
	if len(ends) < 10 || duration < 600 {
		return ""
	}
	last := 0.0
	for _, e := range ends {
		last = max(last, e)
	}
	last += offset
	switch {
	case last > duration+5:
		return fmt.Sprintf("Atenție: ultima replică (%s) e după finalul filmului (%s). Poate e altă versiune.", hhmmss(int(last)), hhmmss(int(duration)))
	case last < duration*0.75:
		return fmt.Sprintf("Atenție: subtitrarea se termină la %s din %s. Verifică versiunea.", hhmmss(int(last)), hhmmss(int(duration)))
	}
	return ""
}

// subtitleText reads an external subtitle as text (SRT/VTT), for checks.
func subtitleText(j Job) string {
	if j.Sub == "" || strings.HasPrefix(j.Sub, "#") {
		return ""
	}
	b, e := os.ReadFile(j.Sub)
	if e != nil || len(b) > 20<<20 {
		return ""
	}
	defer func() { recover() }()
	return decode(b, j.Encoding)
}

var posterFetcher = fetchPoster

// fetchPoster saves the TMDB poster next to the work files; "" if offline.
func fetchPoster(link, path string) string {
	if !strings.HasPrefix(link, "https://image.tmdb.org/") {
		return ""
	}
	r, e := (&http.Client{Timeout: 15 * time.Second}).Get(link)
	if e != nil {
		return ""
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return ""
	}
	f, e := os.Create(path)
	if e != nil {
		return ""
	}
	_, e = io.Copy(f, io.LimitReader(r.Body, 10<<20))
	if f.Close() != nil || e != nil {
		return ""
	}
	return path
}
