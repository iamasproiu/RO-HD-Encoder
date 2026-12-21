package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A TV release whose recap and ad cut moved the second half 10 s further.
func TestSyncParts(t *testing.T) {
	const length = 1500.0
	var starts, ends []float64
	for t0, k := 5.0, 0; t0 < length-20; k++ {
		d := 1.2 + float64((k*7)%5)*0.6
		starts, ends = append(starts, t0), append(ends, t0+d)
		t0 += d + 0.8 + float64((k*13)%7)*0.5
	}
	speech := make([]int8, int(length/syncStep)+1)
	for i := range speech {
		speech[i] = -1
	}
	shift := func(t float64) float64 {
		if t >= 700 {
			return 12
		}
		return 2
	}
	for k := range starts {
		for i := int((starts[k] + shift(starts[k])) / syncStep); i < int((ends[k]+shift(starts[k]))/syncStep) && i < len(speech); i++ {
			speech[i] = 1
		}
	}
	r := alignCues(speech, starts, ends)
	if !r.OK || math.Abs(r.Offset-2) > 0.05 || r.Stretch != 1 || len(r.Shifts) != 1 || math.Abs(r.Shifts[0].By-10) > 0.05 || r.Shifts[0].At < 690 || r.Shifts[0].At > 710 {
		t.Fatal(r)
	}
	// One offset for all: no parts.
	for i := range speech {
		speech[i] = -1
	}
	for k := range starts {
		for i := int((starts[k] + 3) / syncStep); i < int((ends[k]+3)/syncStep) && i < len(speech); i++ {
			speech[i] = 1
		}
	}
	if r = alignCues(speech, starts, ends); !r.OK || len(r.Shifts) != 0 || math.Abs(r.Offset-3) > 0.05 {
		t.Fatal(r)
	}
	out := retimeParts("1\n00:00:10,000 --> 00:00:11,000\nA\n\n2\n00:11:40,000 --> 00:11:41,000\nB\n", 1, 2, []cueShift{{At: 700, By: 10}})
	if !strings.Contains(out, "00:00:12,000 --> 00:00:13,000") || !strings.Contains(out, "00:11:52,000 --> 00:11:53,000") {
		t.Fatal(out)
	}
}

func TestPairEpisodeSubtitles(t *testing.T) {
	d := t.TempDir()
	video := filepath.Join(d, "Show.S01E05.1080p.WEB-DL.mkv")
	names := []string{"Show.S01E04.ro.srt", "Show.S01E05.WEB.en.srt", "Show.S01E05.WEB.ro.srt", "Show.S01E06.ro.srt"}
	for _, n := range names {
		os.WriteFile(filepath.Join(d, n), []byte("x"), 0600)
	}
	j := Job{Path: video, Tracks: map[string]string{}, Season: 1, Episode: 5}
	pairSubtitles(&j, siblingSubtitles(video))
	if j.Sub != filepath.Join(d, "Show.S01E05.WEB.ro.srt") || len(j.Tracks) != 2 || j.Alts != nil {
		t.Fatal(j.Sub, j.Tracks, j.Alts)
	}
	// Two Romanian files for the episode: both kept for the choice by voice.
	os.WriteFile(filepath.Join(d, "Show.S01E05.HDTV.rum.srt"), []byte("x"), 0600)
	j = Job{Path: video, Tracks: map[string]string{}, Season: 1, Episode: 5}
	pairSubtitles(&j, siblingSubtitles(video))
	if len(j.Alts) != 2 || j.Sub != j.Alts[0] {
		t.Fatal(j.Sub, j.Alts)
	}
	// An embedded Romanian track gives way to a Romanian file.
	j = Job{Path: video, Tracks: map[string]string{}, Season: 1, Episode: 5, Sub: "#3"}
	pairSubtitles(&j, []string{filepath.Join(d, "Show.S01E05.WEB.ro.srt")})
	if j.Sub != filepath.Join(d, "Show.S01E05.WEB.ro.srt") {
		t.Fatal(j.Sub)
	}
	// Only an English file for the episode: offered, not chosen.
	j = Job{Path: video, Tracks: map[string]string{}, Season: 1, Episode: 5}
	pairSubtitles(&j, []string{filepath.Join(d, "Show.S01E05.WEB.en.srt")})
	if j.Sub != "" || len(j.Tracks) != 1 {
		t.Fatal(j.Sub)
	}
	// One unnamed subtitle for the episode, no embedded track: chosen.
	pairSubtitles(&j, []string{filepath.Join(d, "show.1x05.srt")})
	if j.Sub != filepath.Join(d, "show.1x05.srt") {
		t.Fatal(j.Sub)
	}
}

// OpenSubtitles answers a title search with other episodes too.
func TestOpenSubtitlesEpisode(t *testing.T) {
	d := t.TempDir()
	video := filepath.Join(d, "Show.S02E03.mkv")
	os.WriteFile(video, make([]byte, 200000), 0600)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/subtitles" && r.URL.Query().Get("moviehash") != "":
			// A wrong hash entry: another episode.
			w.Write([]byte(`{"data":[{"attributes":{"download_count":50,"moviehash_match":true,"feature_details":{"season_number":2,"episode_number":4},"files":[{"file_id":9,"file_name":"Show.S02E04.srt"}]}}]}`))
		case r.URL.Path == "/subtitles":
			if q := r.URL.Query(); q.Get("season_number") != "2" || q.Get("episode_number") != "3" {
				t.Error(r.URL.RawQuery)
			}
			w.Write([]byte(`{"data":[{"attributes":{"download_count":900,"feature_details":{"season_number":1,"episode_number":3},"files":[{"file_id":7,"file_name":"Show.S01E03.srt"}]}},{"attributes":{"download_count":10,"feature_details":{"season_number":2,"episode_number":3},"files":[{"file_id":8,"file_name":"x.srt"}]}}]}`))
		case r.URL.Path == "/download":
			var q struct{ File_id int }
			json.NewDecoder(r.Body).Decode(&q)
			if q.File_id != 8 {
				t.Error("picked", q.File_id)
			}
			w.Write([]byte(`{"link":"` + srv.URL + `/file.srt"}`))
		case r.URL.Path == "/file.srt":
			w.Write([]byte("1\n00:00:01,000 --> 00:00:02,000\nBună\n"))
		}
	}))
	defer srv.Close()
	osBase = srv.URL
	defer func() { osBase = "https://api.opensubtitles.com/api/v1" }()
	_, exact := downloadSubtitle(Job{Path: video, Name: "Show", Season: 2, Episode: 3}, "k")
	if exact {
		t.Fatal("exact")
	}
}

// The same through FFmpeg: an episode's sound with a 10 s cut at 5 minutes.
func TestSyncEpisodeSound(t *testing.T) {
	ff, probe = os.Getenv("FF"), os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	const rate, length = 8000, 900.0
	var starts, ends []float64
	for t0, k := 4.0, 0; t0 < length-30; k++ {
		d := 1.2 + float64((k*7)%5)*0.6
		starts, ends = append(starts, t0), append(ends, t0+d)
		t0 += d + 0.8 + float64((k*13)%7)*0.5
	}
	shift := func(t float64) float64 {
		if t >= 300 {
			return 11.5
		}
		return 1.5
	}
	pcm := make([]int16, int(length*rate))
	for k := range starts {
		for i := int((starts[k] + shift(starts[k])) * rate); i < int((ends[k]+shift(starts[k]))*rate) && i < len(pcm); i++ {
			pcm[i] = int16(9000 * math.Sin(2*math.Pi*700*float64(i)/rate) * (0.6 + 0.4*math.Sin(2*math.Pi*4*float64(i)/rate)))
		}
	}
	wav := filepath.Join(t.TempDir(), "Show.S01E02.wav")
	writeWav(wav, rate, pcm)
	var b strings.Builder
	for k := range starts {
		b.WriteString(srtStamp(starts[k]) + " --> " + srtStamp(ends[k]) + "\nReplica\n\n")
	}
	srt := "1\n" + strings.ReplaceAll(b.String(), "\n\n", "\n\n1\n")
	r := syncSubtitle(t.Context(), Job{Path: wav, Duration: length, Audio: -1, Season: 1, Episode: 2}, srt)
	if !r.OK || math.Abs(r.Offset-1.5) > 0.1 || len(r.Shifts) != 1 || math.Abs(r.Shifts[0].By-10) > 0.1 {
		t.Fatal(r)
	}
}

// A subtitle that is already right stays exactly as made, even when the sound
// is noisy and a theme song sounds like speech.
func TestSyncKeepsGoodSubtitle(t *testing.T) {
	const length = 2600.0
	var starts, ends []float64
	for t0, k := 5.0, 0; t0 < length-20; k++ {
		d := 1.2 + float64((k*7)%5)*0.6
		starts, ends = append(starts, t0), append(ends, t0+d)
		t0 += d + 0.8 + float64((k*13)%7)*0.5
	}
	for seed := range int64(6) {
		rnd := rand.New(rand.NewSource(seed))
		speech := make([]int8, int(length/syncStep)+1)
		for i := range speech {
			speech[i] = -1
		}
		for k := range starts {
			j := (rnd.Float64() - 0.5) * 0.4
			for i := int((starts[k] + j) / syncStep); i < int((ends[k]+j)/syncStep); i++ {
				speech[i] = 1
			}
		}
		for i := range speech {
			if rnd.Float64() < 0.25+0.05*float64(seed) {
				speech[i] = -speech[i]
			}
		}
		for i := int(60 / syncStep); i < int(150/syncStep); i++ { // theme song
			speech[i] = 1
		}
		if r := alignCues(speech, starts, ends); r.OK {
			t.Fatal(seed, r)
		}
	}
}

// Two Romanian files for one episode: the one made for this release wins.
func TestPickSubtitleByVoice(t *testing.T) {
	ff, probe = os.Getenv("FF"), os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	const rate, length = 8000, 600.0
	var starts, ends []float64
	for t0, k := 4.0, 0; t0 < length-30; k++ {
		d := 1.2 + float64((k*7)%5)*0.6
		starts, ends = append(starts, t0), append(ends, t0+d)
		t0 += d + 0.8 + float64((k*13)%7)*0.5
	}
	pcm := make([]int16, int(length*rate))
	for k := range starts {
		for i := int(starts[k] * rate); i < int(ends[k]*rate); i++ {
			pcm[i] = int16(9000 * math.Sin(2*math.Pi*700*float64(i)/rate) * (0.6 + 0.4*math.Sin(2*math.Pi*4*float64(i)/rate)))
		}
	}
	d := t.TempDir()
	wav := filepath.Join(d, "Show.S01E02.wav")
	writeWav(wav, rate, pcm)
	srt := func(scale float64) string {
		var b strings.Builder
		for k := range starts {
			b.WriteString(fmt.Sprintf("%d\n%s --> %s\nReplica %d\n\n", k+1, srtStamp(starts[k]/scale), srtStamp(ends[k]/scale), k))
		}
		return b.String()
	}
	other, right := filepath.Join(d, "Show.S01E02.HDTV.ro.srt"), filepath.Join(d, "Show.S01E02.WEB.ro.srt")
	os.WriteFile(other, []byte(srt(25/23.976)), 0600)
	os.WriteFile(right, []byte(srt(1)), 0600)
	j := Job{Path: wav, Duration: length, Audio: -1, Season: 1, Episode: 2, Tracks: map[string]string{}}
	pairSubtitles(&j, siblingSubtitles(wav))
	if len(j.Alts) != 2 || j.Sub != other {
		t.Fatal(j.Sub, j.Alts)
	}
	if got := pickSubtitle(t.Context(), t.TempDir(), j, speechMap(t.Context(), j)); got != right {
		t.Fatal(got)
	}
}
