package main

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTimer(t *testing.T) {
	start := time.Date(2026, 1, 1, 23, 55, 0, 0, time.UTC)
	c := clockAt(start, start.Add(252*time.Second), 7200, "01:12:00 · 411 fps")
	if c.Elapsed != "00:04:12" || c.Remaining != "00:02:48" || c.Finish != "00:02:00" || c.Percent != 60 {
		t.Fatal(c)
	}
	if clockAt(start, start, 0, "").Remaining != "Se calculează" {
		t.Fatal("init")
	}
	if clockAt(start, start.Add(time.Minute), 60, "00:01:00 · 31 fps").Remaining != "Finalizare" {
		t.Fatal("end")
	}
}
func TestAuth(t *testing.T) {
	for _, key := range []string{strings.Repeat("a", 32), "eyJ.example"} {
		r, _ := http.NewRequest("GET", "https://example.invalid/?language=ro-RO", nil)
		authTMDB(r, key)
		if r.URL.Query().Get("language") != "ro-RO" {
			t.Fatal("locale")
		}
		if v3.MatchString(key) {
			if r.URL.Query().Get("api_key") != key || r.Header.Get("Authorization") != "" {
				t.Fatal("v3")
			}
		} else if r.Header.Get("Authorization") != "Bearer "+key {
			t.Fatal("v4")
		}
	}
}
func TestPrivateImport(t *testing.T) {
	code := os.Getenv("TEST_UNLOCK")
	if code == "" {
		t.Skip()
	}
	b, e := os.ReadFile("../TMDB.rohd")
	check(e)
	if unlock(b, "wrong") != "" || !v3.MatchString(unlock(b, code)) {
		t.Fatal("import")
	}
}
