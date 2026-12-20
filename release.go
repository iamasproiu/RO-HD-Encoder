package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var version = "0.12.0"

const repo = "iamasproiu/RO-HD-Encoder"

func fetchJSON(endpoint string, v any) error {
	req, e := http.NewRequest("GET", endpoint, nil)
	if e != nil {
		return e
	}
	req.Header.Set("User-Agent", "RO-HD-Encoder/"+version+" (https://rohd.live)")
	r, e := (&http.Client{Timeout: 12 * time.Second}).Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return &statusError{r.Status}
	}
	return json.NewDecoder(r.Body).Decode(v)
}

type statusError struct{ status string }

func (e *statusError) Error() string { return e.status }
func wiki(j Job) Job {
	for _, title := range []string{j.Name + " (film din " + j.Year + ")", j.Name + " (film)", j.Name} {
		var m struct {
			Title, Extract string
			Content_urls   struct{ Desktop struct{ Page string } }
		}
		if fetchJSON("https://ro.wikipedia.org/api/rest_v1/page/summary/"+url.PathEscape(strings.ReplaceAll(title, " ", "_")), &m) != nil {
			continue
		}
		if j.Year != "" && strings.Contains(m.Extract, j.Year) && strings.Contains(strings.ToLower(m.Extract), "film") && strings.HasPrefix(m.Content_urls.Desktop.Page, "https://ro.wikipedia.org/") {
			j.Title = strings.Split(m.Title, " (film")[0]
			j.Desc = m.Extract + " — Wikipedia (CC BY-SA), " + m.Content_urls.Desktop.Page
			return j
		}
	}
	panic("Wikipedia RO · nu am găsit un film cu acest titlu și an. Completează manual sau configurează TMDB.")
}
func newer(tag, current string) bool {
	re := regexp.MustCompile("^v?[0-9]+[.][0-9]+[.][0-9]+$")
	if !re.MatchString(tag) || !re.MatchString(current) {
		return false
	}
	a, b := strings.Split(strings.TrimPrefix(tag, "v"), "."), strings.Split(strings.TrimPrefix(current, "v"), ".")
	for i := range a {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}
