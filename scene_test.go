package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestLayouts(t *testing.T) {
	for i, s := range []screen{{}, {Count: 3, Ready: 2, Running: true, Busy: true, Percent: 60, Clock: clockView{"00:04:12", "00:02:48", "18:37:05", "411 fps", 60}, HasSub: true, SelectedName: "Interstellar", SelectedInfo: "1920 × 800  ·  H.264", Track: "Română  ·  SRT  ·  #2", Embedded: true, Output: "Interstellar.2014.mp4", Rows: []row{{0, "Interstellar  (2014)", "1920 × 800 · h264", "Integrată  ·  ron", "În curs", true, true, false, "2 h 49 min"}, {1, "Dune  (2021)", "1920 × 804 · h264", "Dune.ro.srt", "Pregătit", false, true, false, ""}, {2, "Doomsday Avengers  (2026)", "1920 × 800 · h264", "Fără subtitrare", "Alege subtitrarea", false, false, false, ""}}}, {Page: 1}, {Page: 1, KeySaved: true, Preset: 3}, {Page: 2, Source: "Interstellar.2014.mkv"}} {
		a := layout(s)
		for k, q := range a {
			if q.X+q.W > winW || q.Y+q.H > winH {
				t.Fatal(q)
			}
			if q.ID > 0 && q.ID < 100 && (a[k+1].Text == "" || a[k+1].Color == q.Color) {
				t.Fatal(q)
			}
		}
		if os.Getenv("QA") != "" {
			b, _ := json.Marshal(a)
			os.WriteFile(fmt.Sprintf("../page%d.json", i), b, 0600)
		}
	}
}
func TestMissingFields(t *testing.T) {
	for _, c := range []struct{ path, out string }{
		{"Interstellar.2014.1080p.mkv", "Interstellar.2014.mp4"},
		{"Film fără an.mkv", "Film fără an.mp4"},
		{"1917.2019.WEB-DL.mkv", "1917.2019.mp4"},
		{"Doomsday.AVENGERS.2026.1080p.mkv", "Doomsday AVENGERS.2026.mp4"},
		{"Dune (2021).mp4", "Dune.2021.mp4"},
	} {
		j := Job{Path: c.path, Sub: "#2", Tracks: map[string]string{"#2": "rum  · subrip"}}
		if filename(j) != c.out {
			t.Fatal(filename(j))
		}
		if subtitleLabel(j) != "Română  ·  SRT  ·  #2" {
			t.Fatal(subtitleLabel(j))
		}
	}
}
func TestStart(t *testing.T) {
	for _, s := range []screen{{Count: 1, HasSub: true, Missing: 1}, {Count: 1, Ready: 1, HasSub: true}} {
		found := false
		for _, a := range layout(s) {
			if a.ID == 7 {
				found = true
			}
		}
		if !found {
			t.Fatal("blocked")
		}
	}
}
