package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEpisodes(t *testing.T) {
	for p, want := range map[string][3]any{
		"Breaking.Bad.S01E05.720p.WEB-DL.mkv":     {"Breaking Bad", 1, 5},
		"The Office (US) - s3e12 - Traveling.mkv": {"The Office (US)", 3, 12},
		"Doctor.Who.2005.1x03.mkv":                {"Doctor Who", 1, 3},
		"Interstellar.2014.mkv":                   {"Interstellar", 0, 0},
	} {
		n, _ := sourceTitle(p)
		s, e := episodeNumber(p)
		if n != want[0] || s != want[1] || e != want[2] {
			t.Error(p, n, s, e)
		}
	}
	j := Job{Path: "x.mkv", Name: "Breaking Bad", Season: 1, Episode: 5}
	for style, want := range map[string]string{"": "Breaking.Bad.S01E05.mp4", "plex": "Breaking Bad - S01E05.mp4", "dash": "breaking-bad-s01e05.mp4"} {
		j.NameStyle = style
		if filename(j) != want {
			t.Error(filename(j))
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/search/tv"):
			w.Write([]byte(`{"results":[{"id":7,"name":"Breaking Bad","first_air_date":"2008-01-20","poster_path":"/p.jpg"}]}`))
		case r.URL.Path == "/tv/7":
			w.Write([]byte(`{"name":"Breaking Bad","genres":[{"name":"Dramă"}]}`))
		case r.URL.Path == "/tv/7/season/1/episode/5" && r.URL.Query().Get("language") == "ro-RO":
			w.Write([]byte(`{"name":"Episodul 5","overview":""}`))
		case r.URL.Path == "/tv/7/season/1/episode/5":
			w.Write([]byte(`{"name":"Gray Matter","overview":"Walter declines."}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	tmdbBase = srv.URL + "/"
	defer func() { tmdbBase = "https://api.themoviedb.org/3/" }()
	j = episodeMetadata(Job{Name: "Breaking Bad", Season: 1, Episode: 5}, "0123456789abcdef0123456789abcdef")
	if j.Title != "Breaking Bad · S01E05 · Gray Matter" || j.Desc != "Walter declines." || j.Year != "2008" || j.Genre != "Dramă" {
		t.Fatal(j.Title, j.Desc, j.Year, j.Genre)
	}
}
