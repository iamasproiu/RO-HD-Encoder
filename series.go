package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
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

func isSub(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".srt", ".ass", ".ssa", ".vtt":
		return true
	}
	return false
}

var romanianRE = regexp.MustCompile(`(?i)(?:^|[ ._\-\[(])(?:ro|ron|rum|rom|romanian|romana|română)(?:[ ._\-\])]|$)`)

var otherLangRE = regexp.MustCompile(`(?i)(?:^|[ ._\-\[(])(?:en|eng|english|fr|fre|fra|de|ger|deu|es|spa|it|ita|hu|hun|forced|sdh)(?:[ ._\-\])]|$)`)

// pairSubtitles adds the subtitles that belong to this film or episode:
// the same name (Name.srt, Name.ro.srt) or, for an episode, any file with
// the same S01E05 ("Show.S01E05.WEB.ro.srt" next to "Show.S01E05.1080p.mkv").
// A Romanian-looking one, or the only untagged one, becomes the subtitle,
// unless a subtitle file was already chosen. When several fit equally
// (two Romanian files for one episode), all are kept in Alts: the export
// takes the one whose lines sit best on the voices.
func pairSubtitles(j *Job, subs []string) {
	stem := strings.TrimSuffix(j.Path, filepath.Ext(j.Path))
	rank := func(s string) int {
		name := strings.TrimSuffix(filepath.Base(s), filepath.Ext(s))
		switch {
		case romanianRE.MatchString(name):
			return 2
		case otherLangRE.MatchString(name):
			return 0
		}
		return 1
	}
	var mine []string
	for _, s := range subs {
		base := strings.TrimSuffix(s, filepath.Ext(s))
		switch {
		case strings.EqualFold(base, stem+".ro"):
			j.Tracks[s] = filepath.Base(s)
			if !filepath.IsAbs(j.Sub) {
				j.Sub = s
			}
			mine = append(mine, s)
		case strings.EqualFold(base, stem):
			j.Tracks[s] = filepath.Base(s)
			mine = append(mine, s)
		case j.Episode > 0:
			if se, ep := episodeNumber(s); se == j.Season && ep == j.Episode {
				j.Tracks[s] = filepath.Base(s)
				mine = append(mine, s)
			}
		}
	}
	if j.Episode == 0 {
		return
	}
	top := 0
	for _, s := range mine {
		top = max(top, rank(s))
	}
	if filepath.IsAbs(j.Sub) {
		top = max(top, rank(j.Sub))
	}
	if top == 0 {
		return // only other languages: offered, not chosen
	}
	var best []string
	seen := map[string]bool{}
	for _, s := range append([]string{j.Sub}, mine...) {
		if filepath.IsAbs(s) && rank(s) == top && !seen[strings.ToLower(s)] {
			seen[strings.ToLower(s)] = true
			best = append(best, s)
		}
	}
	if len(best) == 0 {
		return
	}
	if !filepath.IsAbs(j.Sub) && (top == 2 || j.Sub == "") {
		j.Sub = best[0] // a Romanian file before an embedded track
	}
	j.Alts = nil
	if len(best) > 1 && j.Sub == best[0] {
		j.Alts = best
	}
}

// siblingSubtitles lists the subtitle files in the film's folder.
func siblingSubtitles(path string) (subs []string) {
	list, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range list {
		if !e.IsDir() && isSub(e.Name()) {
			subs = append(subs, filepath.Join(filepath.Dir(path), e.Name()))
		}
	}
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
