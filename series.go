package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// episodeRE finds "S01E05", "s1e5", "S01.E05" or "1x05" in a file name.
var episodeRE = regexp.MustCompile(`(?i)(?:^|[ ._\-\[(])(?:s(\d{1,2})[ ._-]?e(\d{1,3})|(\d{1,2})x(\d{2,3}))(?:\b|[ ._\-\])]|$)`)

func episodeNumber(path string) (season, episode int) {
	base := filepath.Base(path)
	m := episodeRE.FindStringSubmatch(strings.TrimSuffix(base, filepath.Ext(base)))
	if m == nil {
		return 0, 0
	}
	if m[1] == "" {
		m[1], m[2] = m[3], m[4]
	}
	season, _ = strconv.Atoi(m[1])
	episode, _ = strconv.Atoi(m[2])
	return
}

func tmdbGet(path, key string, data any) {
	req, e := http.NewRequest("GET", tmdbBase+path, nil)
	check(e)
	authTMDB(req, key)
	c := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := c.Do(req)
	assert(e == nil, "TMDB · conexiune indisponibilă")
	defer r.Body.Close()
	assert(r.StatusCode == 200, "TMDB · "+r.Status)
	check(json.NewDecoder(r.Body).Decode(data))
}

var tmdbBase = "https://api.themoviedb.org/3/"

// episodeMetadata: show from TMDB, then the episode's Romanian title and
// summary (English when TMDB has no Romanian text).
func episodeMetadata(j Job, key string) Job {
	type show struct {
		ID                   int
		Name, First_air_date string
		Poster_path          string
		Genres               []struct{ Name string }
	}
	var list struct{ Results []show }
	q := "search/tv?language=en-US&query=" + url.QueryEscape(j.Name)
	if validYear.MatchString(j.Year) {
		q += "&first_air_date_year=" + j.Year
	}
	tmdbGet(q, key, &list)
	assert(len(list.Results) > 0, "TMDB · nu am găsit serialul „"+j.Name+"”")
	hit := list.Results[0]
	norm := func(s string) string {
		return strings.ToLower(strings.Join(strings.Fields(safe.ReplaceAllString(s, "")), " "))
	}
	for _, r := range list.Results {
		if norm(r.Name) == norm(j.Name) {
			hit = r
			break
		}
	}
	var ro show
	tmdbGet(fmt.Sprintf("tv/%d?language=ro-RO", hit.ID), key, &ro)
	type episode struct{ Name, Overview, Air_date string }
	var ep, en episode
	tmdbGet(fmt.Sprintf("tv/%d/season/%d/episode/%d?language=ro-RO", hit.ID, j.Season, j.Episode), key, &ep)
	if strings.HasPrefix(ep.Name, "Episodul ") {
		ep.Name = "" // TMDB's placeholder when nobody translated the title
	}
	if ep.Overview == "" || ep.Name == "" {
		tmdbGet(fmt.Sprintf("tv/%d/season/%d/episode/%d?language=en-US", hit.ID, j.Season, j.Episode), key, &en)
		ep.Name, ep.Overview = first(ep.Name, en.Name), first(ep.Overview, en.Overview)
	}
	j.Name = hit.Name
	if len(hit.First_air_date) >= 4 {
		j.Year = hit.First_air_date[:4]
	}
	tag := fmt.Sprintf("S%02dE%02d", j.Season, j.Episode)
	j.Title = first(ro.Name, hit.Name) + " · " + tag
	if ep.Name != "" {
		j.Title += " · " + ep.Name
	}
	j.Desc = ep.Overview
	if j.Desc == "" {
		j.Desc = tag
	}
	if p := first(ro.Poster_path, hit.Poster_path); strings.HasPrefix(p, "/") {
		j.Poster = "https://image.tmdb.org/t/p/w780" + p
	}
	j.Genre = ""
	for _, g := range ro.Genres {
		if j.Genre != "" {
			j.Genre += ", "
		}
		j.Genre += g.Name
	}
	return j
}

// displayName: "Interstellar  (2014)" or "Breaking Bad  ·  S01E05".
func displayName(j Job) string {
	if j.Episode > 0 {
		return fmt.Sprintf("%s  ·  S%02dE%02d", j.Name, j.Season, j.Episode)
	}
	if j.Year != "" {
		return j.Name + "  (" + j.Year + ")"
	}
	return j.Name
}
