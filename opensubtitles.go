package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// builtinOSKey is set at build time from the OPENSUBTITLES_API_KEY repository
// secret, like the TMDB key; a key saved in Settings wins.
var builtinOSKey string

var osBase = "https://api.opensubtitles.com/api/v1"

func osKey(saved string) string {
	if k := strings.TrimSpace(saved); k != "" {
		return k
	}
	return strings.TrimSpace(builtinOSKey)
}

// movieHash is the OpenSubtitles file hash: size plus the 64-bit little-endian
// sums of the first and last 64 KiB.
func movieHash(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return "", e
	}
	const chunk = 65536
	if st.Size() < chunk*2 {
		return "", fmt.Errorf("fișier prea mic")
	}
	h := uint64(st.Size())
	buf := make([]byte, chunk)
	for _, at := range []int64{0, st.Size() - chunk} {
		if _, e := f.ReadAt(buf, at); e != nil {
			return "", e
		}
		for i := 0; i < chunk; i += 8 {
			h += binary.LittleEndian.Uint64(buf[i:])
		}
	}
	return fmt.Sprintf("%016x", h), nil
}

type osFile struct {
	ID    int  `json:"file_id"`
	Match bool `json:"-"`
	Count int  `json:"-"`
	Name  string
}

func osRequest(method, path, key string, body any, out any) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, e := http.NewRequest(method, osBase+path, r)
	check(e)
	req.Header.Set("Api-Key", key)
	req.Header.Set("User-Agent", "RO HD Encoder v"+version)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	c := http.Client{Timeout: 20 * time.Second}
	res, e := c.Do(req)
	assert(e == nil, "OpenSubtitles · conexiune indisponibilă")
	defer res.Body.Close()
	switch {
	case res.StatusCode == 401 || res.StatusCode == 403:
		panic("OpenSubtitles · cheie API invalidă (Setări › General)")
	case res.StatusCode == 406 || res.StatusCode == 429:
		panic("OpenSubtitles · limita de descărcări pe azi a fost atinsă, încearcă mâine")
	case res.StatusCode != 200:
		panic("OpenSubtitles · " + res.Status)
	}
	check(json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(out))
}

// findSubtitle asks OpenSubtitles for Romanian subtitles: by file hash first
// (made for exactly this release, so already in sync), then by title and year.
func findSubtitle(j Job, key string) osFile {
	assert(key != "", "Pentru căutarea online e nevoie de o cheie OpenSubtitles (Setări › General)")
	type result struct {
		Data []struct {
			Attributes struct {
				Download_count     int
				Moviehash_match    bool
				Ai_translated      bool
				Machine_translated bool
				Feature_details    struct {
					Season_number, Episode_number int
				}
				Files []struct {
					File_id   int
					File_name string
				}
			}
		}
	}
	var hits []osFile
	collect := func(r result) {
		for _, d := range r.Data {
			a := d.Attributes
			if len(a.Files) == 0 || a.Ai_translated || a.Machine_translated {
				continue
			}
			// An episode needs that episode's subtitle: searches by title
			// (and wrong hash entries) also bring other episodes.
			if fd := a.Feature_details; j.Episode > 0 && (fd.Season_number != j.Season || fd.Episode_number != j.Episode) {
				if se, ep := episodeNumber(a.Files[0].File_name); se != j.Season || ep != j.Episode {
					continue
				}
			}
			hits = append(hits, osFile{ID: a.Files[0].File_id, Name: a.Files[0].File_name, Match: a.Moviehash_match, Count: a.Download_count})
		}
	}
	// Parameters in alphabetical order, as the API asks (no redirect).
	if h, e := movieHash(j.Path); e == nil {
		var r result
		osRequest("GET", "/subtitles?languages=ro&moviehash="+h, key, nil, &r)
		collect(r)
	}
	if len(hits) == 0 {
		q := "languages=ro&query=" + url.QueryEscape(strings.ToLower(j.Name))
		if j.Episode > 0 {
			q = fmt.Sprintf("episode_number=%d&%s&season_number=%d&type=episode", j.Episode, q, j.Season)
		} else if validYear.MatchString(j.Year) {
			q += "&type=movie&year=" + j.Year
		}
		var r result
		osRequest("GET", "/subtitles?"+q, key, nil, &r)
		collect(r)
	}
	if j.Episode > 0 {
		assert(len(hits) > 0, fmt.Sprintf("OpenSubtitles · nu am găsit subtitrare în română pentru S%02dE%02d", j.Season, j.Episode))
	}
	assert(len(hits) > 0, "OpenSubtitles · nu am găsit subtitrare în română pentru acest film")
	sort.SliceStable(hits, func(a, b int) bool {
		if hits[a].Match != hits[b].Match {
			return hits[a].Match
		}
		return hits[a].Count > hits[b].Count
	})
	return hits[0]
}

// downloadSubtitle saves the subtitle next to the film as Name.ro.srt (or
// Name.ro.opensubtitles.srt when that exists) and returns its path, and
// whether it was matched by the file's hash (made for this exact release).
func downloadSubtitle(j Job, key string) (string, bool) {
	f := findSubtitle(j, key)
	var link struct{ Link string }
	osRequest("POST", "/download", key, map[string]int{"file_id": f.ID}, &link)
	assert(strings.HasPrefix(link.Link, "http"), "OpenSubtitles · descărcare indisponibilă")
	c := http.Client{Timeout: 30 * time.Second}
	res, e := c.Get(link.Link)
	assert(e == nil && res.StatusCode == 200, "OpenSubtitles · descărcare eșuată")
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	check(e)
	starts, _ := cueTimes(strings.ReplaceAll(string(b), "\r", ""))
	assert(len(starts) > 0, "OpenSubtitles · fișierul descărcat nu e o subtitrare SRT")
	stem := strings.TrimSuffix(j.Path, extOf(j.Path))
	dest := stem + ".ro.srt"
	if _, e := os.Stat(dest); e == nil {
		dest = stem + ".ro.opensubtitles.srt"
	}
	check(os.WriteFile(dest, b, 0644))
	return dest, f.Match
}

func extOf(p string) string {
	if i := strings.LastIndexByte(p, '.'); i > strings.LastIndexAny(p, `/\`) {
		return p[i:]
	}
	return ""
}
