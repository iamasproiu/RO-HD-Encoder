package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenSubtitles(t *testing.T) {
	d := t.TempDir()
	film := filepath.Join(d, "Film.2020.mkv")
	b := make([]byte, 200000)
	for i := range b {
		b[i] = byte(i * 7)
	}
	os.WriteFile(film, b, 0600)
	hash, e := movieHash(film)
	if e != nil || len(hash) != 16 {
		t.Fatal(hash, e)
	}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/file.srt" && r.Header.Get("Api-Key") != "k" || !strings.HasPrefix(r.Header.Get("User-Agent"), "RO HD Encoder") && r.URL.Path != "/file.srt" {
			w.WriteHeader(401)
			return
		}
		switch {
		case r.URL.Path == "/subtitles" && r.URL.Query().Get("moviehash") == hash:
			w.Write([]byte(`{"data":[{"attributes":{"download_count":5,"moviehash_match":false,"files":[{"file_id":1}]}},{"attributes":{"download_count":2,"moviehash_match":true,"files":[{"file_id":2}]}},{"attributes":{"download_count":90,"ai_translated":true,"files":[{"file_id":3}]}}]}`))
		case r.URL.Path == "/download":
			var q struct{ File_id int }
			json.NewDecoder(r.Body).Decode(&q)
			if q.File_id != 2 {
				t.Error("picked", q.File_id)
			}
			w.Write([]byte(`{"link":"` + srv.URL + `/file.srt"}`))
		case r.URL.Path == "/file.srt":
			w.Write([]byte("1\n00:00:01,000 --> 00:00:02,000\nBună\n"))
		default:
			w.Write([]byte(`{"data":[]}`))
		}
	}))
	defer srv.Close()
	osBase = srv.URL
	defer func() { osBase = "https://api.opensubtitles.com/api/v1" }()
	j := Job{Path: film, Name: "Film", Year: "2020"}
	got, _ := downloadSubtitle(j, "k")
	if got != filepath.Join(d, "Film.2020.ro.srt") {
		t.Fatal(got)
	}
	if b, _ := os.ReadFile(got); !strings.Contains(string(b), "Bună") {
		t.Fatal(string(b))
	}
}
