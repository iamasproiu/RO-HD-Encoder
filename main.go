package main

import (
	"bufio"
	"context"

	"encoding/base64"
	"encoding/json"
	"fmt"

	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var ff, probe string

type Job struct {
	CopyAudio                                                         bool
	Width, Height                                                     int
	Path, Sub, Name, Year, Title, Desc, Genre, Size, Preset, Encoding string
	Duration                                                          float64
	Tracks                                                            map[string]string
	Info, Block                                                       string
	Codec, Poster                                                     string  // "hevc" for H.265; TMDB poster URL
	Offset                                                            float64 // subtitle shift in seconds
	Cue                                                               int     // preview: cue number (0 = first)

	Bitrate, AudioKbps   int               // source video and chosen audio bitrate, kbit/s (0 = unknown)
	Audio, AudioChannels int               // chosen audio stream (-1 = none) and its channels
	AudioTracks          map[string]string // "#index" -> label
	SizeCap              int               // target file size in MB (0 = never larger than the source)
	OutDir               string            // "" = "RO HD" folder next to the film
	Tidy, Dialog         bool              // fix subtitle timing; clear dialogue downmix
	SubHigh, SubYellow   bool              // subtitle style: higher position, yellow text
	SubBox               bool              // subtitle on a translucent box
	AudioRates           map[int]int       // audio bitrate per stream, kbit/s
	HDR                  string            // source: "pq" (HDR10 / Dolby Vision base), "hlg", "wide" (BT.2020 SDR), "" SDR
	ToSDR                bool              // convert HDR to SDR instead of keeping it
	Surround             bool              // add the original 5.1/Atmos track next to the stereo one
	AudioCodec           string            // codec of the chosen audio track
}
type Request struct {
	Action, Key string
	J           Job
}

var lock sync.Mutex
var progress string
var stop context.CancelFunc

func status(s string) { lock.Lock(); progress = s; lock.Unlock() }
func check(e error) {
	if e != nil {
		panic(e.Error())
	}
}
func assert(ok bool, s string) {
	if !ok {
		panic(s)
	}
}
func tool(name string) string {
	exe, _ := os.Executable()
	for _, p := range []string{filepath.Join(filepath.Dir(exe), name+".exe"), filepath.Join(filepath.Dir(exe), "bin", name+".exe")} {
		if _, e := os.Stat(p); e == nil {
			return p
		}
	}
	p, _ := exec.LookPath(name)
	return p
}

var yearRE = regexp.MustCompile(`(?:^|[ ._(\[-])(19[0-9]{2}|20[0-9]{2})(?:\b|_)`)

func scan(path string) (j Job) {
	j.Path = path
	j.Tracks = map[string]string{}
	stem := strings.TrimSuffix(path, filepath.Ext(path))
	j.Name, j.Year = sourceTitle(path)
	b, e := command(probe, "-v", "error", "-show_streams", "-show_format", "-of", "json", path).Output()
	if e != nil {
		j.Block = "Fișier imposibil de analizat"
		return
	}
	var p struct {
		Format  struct{ Duration, Bit_rate, Size string }
		Streams []struct {
			Index, Channels                                                           int
			Width, Height                                                             int
			Codec_type, Codec_name, Color_transfer, Color_primaries, Codec_tag_string string
			Bit_rate                                                                  string
			Tags                                                                      struct {
				Language, Title string
				BPS             string `json:"BPS"`
				BPSEng          string `json:"BPS-eng"`
			}
			Disposition    struct{ Forced, Attached_pic, Default, Comment int }
			Side_data_list []struct {
				Side_data_type                            string
				Dv_profile, Dv_bl_signal_compatibility_id int
			}
		}
	}
	check(json.Unmarshal(b, &p))
	j.Duration, _ = strconv.ParseFloat(p.Format.Duration, 64)
	j.Audio = -1
	j.AudioTracks = map[string]string{}
	kbps := func(v ...string) int {
		for _, s := range v {
			if n, e := strconv.Atoi(strings.TrimSpace(s)); e == nil && n > 0 {
				return n / 1000
			}
		}
		return 0
	}
	videoKbps, audioSum := 0, 0
	audioRates := map[int]int{}
	defaultAudio := false
	auto := []string{}
	for _, s := range p.Streams {
		if s.Codec_type == "audio" {
			rate := kbps(s.Bit_rate, s.Tags.BPS, s.Tags.BPSEng)
			if rate == 0 {
				rate = 128 * max(2, s.Channels) / 2
			}
			audioRates[s.Index], audioSum = rate, audioSum+rate
			label := strings.TrimSpace(strings.ToUpper(s.Tags.Language) + " " + s.Tags.Title)
			if label == "" {
				label = "Audio"
			}
			ch := map[int]string{1: "mono", 2: "stereo", 6: "5.1", 8: "7.1"}[s.Channels]
			if ch == "" {
				ch = fmt.Sprintf("%d canale", s.Channels)
			}
			j.AudioTracks[fmt.Sprintf("#%d", s.Index)] = label + " · " + s.Codec_name + " · " + ch
			// First track, unless a later one is marked default (and is no commentary).
			if j.Audio < 0 || !defaultAudio && s.Disposition.Default == 1 && s.Disposition.Comment == 0 {
				defaultAudio = s.Disposition.Default == 1
				j.Audio, j.AudioChannels, j.AudioKbps, j.AudioCodec = s.Index, s.Channels, rate, s.Codec_name
				j.CopyAudio = s.Codec_name == "aac" && s.Channels == 2
			}
		}
		if s.Codec_type == "video" && s.Disposition.Attached_pic == 0 && videoKbps == 0 {
			videoKbps = kbps(s.Bit_rate, s.Tags.BPS, s.Tags.BPSEng)
		}
		if s.Codec_type == "video" && s.Disposition.Attached_pic == 0 && j.Info == "" {
			j.Width, j.Height = s.Width, s.Height
			j.Info = fmt.Sprintf("%d × %d · %s", s.Width, s.Height, s.Codec_name)
			dv, compat := 0, -1
			for _, d := range s.Side_data_list {
				if strings.Contains(strings.ToLower(d.Side_data_type), "dovi") {
					dv, compat = d.Dv_profile, d.Dv_bl_signal_compatibility_id
				}
			}
			if dv == 0 && (strings.HasPrefix(s.Codec_tag_string, "dv") || s.Codec_name == "dvhe") {
				dv = 5 // Dolby Vision without a configuration record: assume no HDR10 base
			}
			j.HDR, j.Info = colourInfo(s.Color_transfer, s.Color_primaries, dv, compat, j.Info)
			if j.HDR == "dv5" {
				j.HDR = ""
				j.Block = "Dolby Vision profil 5 · fără strat HDR10, culorile nu pot fi redate corect"
			}
		}
		if s.Codec_type != "subtitle" {
			continue
		}
		switch s.Codec_name {
		case "ass", "ssa", "subrip", "mov_text", "webvtt", "text":
		default:
			continue
		}
		k := fmt.Sprintf("#%d", s.Index)
		lang := strings.ToLower(s.Tags.Language)
		label := lang + " " + s.Tags.Title + " · " + s.Codec_name
		if s.Disposition.Forced == 1 {
			label += " · forced"
		}
		j.Tracks[k] = label
		if (lang == "ro" || lang == "ron" || lang == "rum") && !strings.Contains(strings.ToLower(label), "forc") {
			auto = append(auto, k)
		}
	}
	if videoKbps == 0 && j.Duration > 0 {
		total := kbps(p.Format.Bit_rate)
		if size, e := strconv.ParseFloat(p.Format.Size, 64); total == 0 && e == nil {
			total = int(size * 8 / j.Duration / 1000)
		}
		videoKbps = max(0, total-audioSum)
	}
	j.Bitrate = videoKbps
	j.AudioRates = audioRates
	if j.Info == "" {
		j.Block = "Lipsește imaginea"
	}
	for _, suffix := range []string{".ro", ".ron", ".rum", ".Romanian", ""} {
		for _, ext := range []string{".srt", ".ass", ".ssa", ".vtt"} {
			f := stem + suffix + ext
			if _, e := os.Stat(f); e == nil {
				j.Tracks[f] = filepath.Base(f)
				if suffix != "" && !filepath.IsAbs(j.Sub) {
					j.Sub = f
				}
			}
		}
	}
	if j.Sub == "" && len(auto) == 1 {
		j.Sub = auto[0]
	}
	return
}
func decode(b []byte, enc string) string {
	if enc != "1250" && utf8.Valid(b) {
		return strings.TrimPrefix(string(b), "\ufeff")
	}
	assert(enc != "utf8", "Fișierul nu este UTF-8")
	table := []rune("€�‚�„…†‡�‰Š‹ŚŤŽŹ�‘’“”•–—�™š›śťžź\u00a0ˇ˘Ł¤Ą¦§¨©Ş«¬\u00ad®Ż°±˛ł´µ¶·¸ąş»Ľ˝ľżŔÁÂĂÄĹĆÇČÉĘËĚÍÎĎĐŃŇÓÔŐÖ×ŘŮÚŰÜÝŢßŕáâăäĺćçčéęëěíîďđńňóôőö÷řůúűüýţ˙")
	var out strings.Builder
	for _, c := range b {
		if c < 128 {
			out.WriteByte(c)
		} else {
			out.WriteRune(table[int(c)-128])
		}
	}
	return out.String()
}
func run(ctx context.Context, dir string, args ...string) {
	c := commandContext(ctx, ff, append([]string{"-hide_banner", "-nostdin", "-loglevel", "error", "-progress", "pipe:1"}, args...)...)
	c.Dir = dir
	var log strings.Builder
	c.Stderr = &log
	pipe, e := c.StdoutPipe()
	check(e)
	check(c.Start())
	scan := bufio.NewScanner(pipe)
	fps := ""
	for scan.Scan() {
		k, v, _ := strings.Cut(scan.Text(), "=")
		if k == "fps" {
			fps = v
		}
		if k == "out_time" && fps != "" {
			status(strings.Split(v, ".")[0] + " · " + fps + " fps")
		}
	}
	if e = c.Wait(); e != nil {
		if ctx.Err() != nil {
			panic("Oprit")
		}
		panic(e.Error() + " " + log.String())
	}
}

var safe = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

var validYear = regexp.MustCompile(`^(19|20)[0-9]{2}$`)
var quality = regexp.MustCompile(`(?i)[. _-]+(480p|720p|1080p|2160p|WEB[ .-]?DL|BluRay|x26[45]|HEVC)\b`)

func sourceTitle(path string) (string, string) {
	base := filepath.Base(path)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	name := stem
	year := ""
	if m := yearRE.FindAllStringSubmatchIndex(name, -1); len(m) > 0 {
		a := m[len(m)-1]
		if a[0] > 0 {
			year = name[a[2]:a[3]]
			name = name[:a[0]]
		}
	}
	if i := quality.FindStringIndex(name); i != nil && i[0] > 0 {
		name = name[:i[0]]
	}
	name = strings.Trim(strings.Join(strings.Fields(strings.NewReplacer(".", " ", "_", " ").Replace(name)), " "), " -([")
	if name == "" {
		name = strings.Trim(stem, " .")
	}
	if name == "" {
		name = "Film"
	}
	return name, year
}
func repair(j *Job) {
	n, y := sourceTitle(j.Path)
	if strings.Trim(safe.ReplaceAllString(j.Name, ""), " .") == "" {
		j.Name = n
	}
	if j.Year == "" {
		j.Year = y
	}
}

// outputPath: the chosen export folder, else "RO HD" next to the film.
func outputPath(j Job) string {
	dir := filepath.Join(filepath.Dir(j.Path), "RO HD")
	if j.OutDir != "" {
		dir = j.OutDir
	}
	return filepath.Join(dir, filename(j))
}
func filename(j Job) string {
	repair(&j)
	n := strings.Trim(safe.ReplaceAllString(j.Name, ""), " .")
	if validYear.MatchString(j.Year) {
		n += "." + j.Year
	}
	return n + ".mp4"
}
func subtitleLabel(j Job) string {
	if j.Sub == "" {
		return "Fără subtitrare"
	}
	if !strings.HasPrefix(j.Sub, "#") {
		return filepath.Base(j.Sub)
	}
	v := strings.ToLower(strings.TrimSpace(j.Tracks[j.Sub]))
	language := "Pistă integrată"
	f := strings.Fields(v)
	if len(f) > 0 {
		switch f[0] {
		case "ro", "rum", "ron":
			language = "Română"
		case "eng", "en":
			language = "Engleză"
		default:
			language = strings.ToUpper(f[0])
		}
	}
	format := "Text"
	for _, c := range []string{"subrip", "ass", "ssa", "webvtt", "mov_text"} {
		if strings.Contains(v, c) {
			format = strings.ToUpper(c)
			if c == "subrip" {
				format = "SRT"
			}
			break
		}
	}
	return language + "  ·  " + format + "  ·  " + j.Sub
}
func process(ctx context.Context, j Job, preview bool) string {
	return processSample(ctx, j, preview, "", 0)
}
func processSample(ctx context.Context, j Job, preview bool, sample string, seconds float64) string {
	assert(j.Sub != "" && j.Block == "", "Verifică subtitrarea și sursa")
	dest := ""
	if sample != "" {
		dest = sample
	} else if !preview {
		dest = outputPath(j)
		_, e := os.Stat(dest)
		assert(os.IsNotExist(e), "Destinația există deja sau e inaccesibilă")
		check(os.MkdirAll(filepath.Dir(dest), 0755))
	}
	dir, e := os.MkdirTemp("", "rohd")
	check(e)
	defer os.RemoveAll(dir)
	args := []string{}
	if strings.HasPrefix(j.Sub, "#") {
		args = []string{"-i", j.Path, "-map", "0:" + j.Sub[1:]}
	} else {
		b, e := os.ReadFile(j.Sub)
		check(e)
		s := decode(b, j.Encoding)
		assert(!strings.ContainsAny(s, "\x00�"), "Verifică formatul textului. Salvează subtitrarea în UTF-8.")
		src := "source" + filepath.Ext(j.Sub)
		check(os.WriteFile(filepath.Join(dir, src), []byte(s), 0600))
		args = []string{"-i", src}
	}
	run(ctx, dir, append(args, "-c:s", "srt", "raw.srt")...)
	b, e := os.ReadFile(filepath.Join(dir, "raw.srt"))
	check(e)
	s := strings.NewReplacer("ş", "ș", "ţ", "ț", "Ş", "Ș", "Ţ", "Ț").Replace(string(b))
	s = regexp.MustCompile(`<[^>]+>|\{[^}]*\}`).ReplaceAllString(s, "")
	s = shiftSRT(s, j.Offset)
	if j.Tidy {
		s = tidySRT(s)
	}
	starts, _ := cueTimes(s)
	assert(len(starts) > 0, "Subtitrare goală")
	if preview {
		j.ToSDR = true // the preview frame is a JPEG: always SDR
	}
	vf := scaleFilter(j.Width, j.Height) + colourFilter(j) + renderStyled(dir, s, j)
	a := []string{"-i", j.Path}
	poster := ""
	if !preview && sample == "" && j.Poster != "" {
		poster = posterFetcher(j.Poster, filepath.Join(dir, "poster.jpg"))
	}
	if poster != "" {
		a = append(a, "-i", "poster.jpg")
	}
	a = append(a, "-map", "0:V:0", "-filter:v:0", vf)
	if preview {
		// Seek on the input (fast), keep the source timestamps for the ASS timing.
		k := ((j.Cue % len(starts)) + len(starts)) % len(starts)
		at := fmt.Sprintf("%.3f", starts[k]+0.05)
		run(ctx, dir, append([]string{"-ss", at, "-copyts"}, append(a, "-frames:v", "1", "-q:v", "2", "frame.jpg")...)...)
		img, e := os.ReadFile(filepath.Join(dir, "frame.jpg"))
		check(e)
		return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(img) + fmt.Sprintf("\n%d/%d/%s", k+1, len(starts), hhmmss(int(starts[k])))
	}
	hw := decodeArgs(j)
	if sample != "" {
		a = append(a, "-t", fmt.Sprintf("%.3f", seconds))
	}
	tmp := dest + ".partial.mp4"
	_, e = os.Stat(tmp)
	assert(os.IsNotExist(e), "Există un export parțial")
	defer os.Remove(tmp)
	a = append(a, "-map_metadata:g", "-1", "-map_chapters", "0")
	a = append(a, profileArgs(j)...)
	if poster != "" {
		a = append(a, "-map", "1:v:0", "-c:v:1", "copy", "-disposition:v:1", "attached_pic")
	}
	a = append(a, "-metadata", "title="+j.Title, "-metadata", "description="+j.Desc, "-metadata", "synopsis="+j.Desc, "-metadata", "date="+j.Year, "-metadata", "genre="+j.Genre, "-metadata", "comment=RO HD", "-n", tmp)
	func() {
		defer func() {
			// GPU decoding unavailable for this file or driver: decode on the CPU.
			if x := recover(); x != nil {
				if len(hw) == 0 || ctx.Err() != nil {
					panic(x)
				}
				os.Remove(tmp)
				status("Decodare pe CPU…")
				run(ctx, dir, a...)
			}
		}()
		run(ctx, dir, append(hw, a...)...)
	}()
	_, e = os.Stat(dest)
	assert(os.IsNotExist(e), "Destinația există deja")
	check(os.Rename(tmp, dest))
	return dest
}
func metadata(j Job, key string) Job {
	if key == "" {
		return wiki(j)
	}
	type Movie struct {
		ID                            int
		Title, Release_date, Overview string
		Poster_path                   string
		Genres                        []struct{ Name string }
	}
	get := func(path string, data any) {
		req, e := http.NewRequest("GET", "https://api.themoviedb.org/3/"+path, nil)
		check(e)
		authTMDB(req, key)
		c := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		r, e := c.Do(req)
		assert(e == nil, "TMDB · conexiune indisponibilă")
		defer r.Body.Close()
		assert(r.StatusCode == 200, "TMDB · "+r.Status)
		check(json.NewDecoder(r.Body).Decode(data))
	}
	var list struct{ Results []Movie }
	get("search/movie?language=en-US&query="+url.QueryEscape(j.Name)+"&year="+url.QueryEscape(j.Year), &list)
	var hits []Movie
	norm := func(s string) string {
		return strings.ToLower(strings.Join(strings.Fields(safe.ReplaceAllString(s, "")), " "))
	}
	for _, m := range list.Results {
		if norm(m.Title) == norm(j.Name) && strings.HasPrefix(m.Release_date, j.Year+"-") {
			hits = append(hits, m)
		}
	}
	assert(len(hits) == 1, "TMDB · verifică titlul englezesc și anul")
	var ro Movie
	get(fmt.Sprintf("movie/%d?language=ro-RO", hits[0].ID), &ro)
	assert(ro.Overview != "", "Lipsește descrierea în română")
	j.Name = hits[0].Title
	j.Title = ro.Title
	j.Desc = ro.Overview
	if p := first(ro.Poster_path, hits[0].Poster_path); strings.HasPrefix(p, "/") {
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
func api(q Request) any {
	switch q.Action {
	case "ready":
		return ff != "" && probe != ""
	case "meta":
		return metadata(q.J, q.Key)
	case "status":
		lock.Lock()
		defer lock.Unlock()
		return progress
	case "stop":
		lock.Lock()
		defer lock.Unlock()
		if stop != nil {
			stop()
		}
		return true
	case "preview", "encode", "benchmark":
		lock.Lock()
		if stop != nil {
			lock.Unlock()
			panic("O operație este în curs")
		}
		ctx, cancel := context.WithCancel(context.Background())
		stop = cancel
		progress = "Pregătire…"
		lock.Unlock()
		defer func() { cancel(); lock.Lock(); stop = nil; lock.Unlock() }()
		if q.Action == "benchmark" {
			return compareSamples(ctx, q.J, []string{"balanced", "fast", "turbo"})
		}
		return process(ctx, q.J, q.Action == "preview")
	}
	panic("Cerere invalidă")
}

// colourInfo classifies the picture: Dolby Vision 8.1 and 7 carry an HDR10
// base layer, 8.4 an HLG one, 8.2 an SDR one; profile 5 has none.
func colourInfo(transfer, primaries string, dv, compat int, info string) (hdr, label string) {
	switch {
	case dv == 5 || dv > 0 && compat == 0:
		return "dv5", info + " · Dolby Vision 5"
	case dv > 0 && compat == 4, transfer == "arib-std-b67":
		hdr = "hlg"
	case dv > 0 && compat == 2:
		return "", info + " · Dolby Vision (SDR)"
	case dv > 0, transfer == "smpte2084":
		hdr = "pq"
	case primaries == "bt2020":
		return "wide", info + " · BT.2020"
	default:
		return "", info
	}
	switch {
	case dv > 0:
		label = info + " · Dolby Vision → HDR10"
		if hdr == "hlg" {
			label = info + " · Dolby Vision → HLG"
		}
	case hdr == "hlg":
		label = info + " · HDR HLG"
	default:
		label = info + " · HDR10"
	}
	return hdr, label
}
