package main

import (
	"bufio"
	"context"

	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"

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
	Codec, Poster                                                     string     // "hevc" for H.265; TMDB poster URL
	Offset                                                            float64    // subtitle shift in seconds
	Shifts                                                            []cueShift // further shifts after cuts (episodes)
	Alts                                                              []string   // equally likely subtitle files: the export picks by the voices
	Cue                                                               int        // preview: cue number (0 = first)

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
	VCodec               string            // source video codec
	SoftSub              bool              // subtitle as a separate MP4 track, picture and sound copied
	Res720               bool              // phone: 1280×720
	AutoSync             bool              // match the subtitle to the speech before export
	Synced               bool              // sync already decided (automatically or by hand)
	Stretch              float64           // subtitle speed factor (0 = 1, e.g. 25/23.976)
	DV                   int               // Dolby Vision profile of the source (0 = none)
	Season, Episode      int               // TV episode (Episode 0 = film)
	Atmos                bool              // the chosen audio track carries Dolby Atmos
	NameStyle            string            // output name: "" Titlu.2014, "plex" Titlu (2014), "dash" titlu-2014, "under" titlu_2014
}
type Request struct {
	Action, Key string
	J           Job
}

var lock sync.Mutex
var progress string
var stop context.CancelFunc
var active *os.Process // the running FFmpeg, for pause and resume
var notes = map[string]string{}

// note keeps what the export decided (sync, subtitle repairs) for the report.
func note(k, v string) { lock.Lock(); notes[k] = v; lock.Unlock() }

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
	j.Season, j.Episode = episodeNumber(path)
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
			Bit_rate, Profile                                                         string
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
			atmos := strings.Contains(strings.ToLower(s.Profile+" "+s.Tags.Title), "atmos")
			if atmos {
				ch += " Atmos"
			}
			j.AudioTracks[fmt.Sprintf("#%d", s.Index)] = label + " · " + s.Codec_name + " · " + ch
			// First track, unless a later one is marked default (and is no commentary).
			if j.Audio < 0 || !defaultAudio && s.Disposition.Default == 1 && s.Disposition.Comment == 0 {
				defaultAudio = s.Disposition.Default == 1
				j.Audio, j.AudioChannels, j.AudioKbps, j.AudioCodec, j.Atmos = s.Index, s.Channels, rate, s.Codec_name, atmos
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
			j.VCodec, j.DV = s.Codec_name, dv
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
	if j.Episode > 0 {
		pairSubtitles(&j, siblingSubtitles(path))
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
	lock.Lock()
	active = c.Process
	lock.Unlock()
	defer func() { lock.Lock(); active = nil; lock.Unlock() }()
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
	if loc := episodeRE.FindStringIndex(stem); loc != nil && loc[0] > 0 {
		stem = stem[:loc[0]] // "Breaking.Bad.S01E05.720p" → the show's name
	}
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
	year := ""
	if validYear.MatchString(j.Year) {
		year = j.Year
	}
	if j.Episode > 0 {
		tag := fmt.Sprintf("S%02dE%02d", j.Season, j.Episode)
		if j.NameStyle == "plex" {
			return styledName(n, year, "plex") + " - " + tag + ".mp4"
		}
		return styledName(n+" "+tag, "", j.NameStyle) + ".mp4"
	}
	return styledName(n, year, j.NameStyle) + ".mp4"
}

// styledName builds the output name: "Interstellar.2014", "Interstellar (2014)"
// (Plex, Jellyfin, Kodi) or, for the web, "interstellar-2014" / "interstellar_2014":
// lower case, no diacritics, spaces or symbols.
func styledName(name, year, style string) string {
	switch style {
	case "plex":
		if year != "" {
			return name + " (" + year + ")"
		}
		return name
	case "dash", "under":
		sep := map[string]string{"dash": "-", "under": "_"}[style]
		plain := strings.NewReplacer("ă", "a", "â", "a", "î", "i", "ș", "s", "ş", "s", "ț", "t", "ţ", "t", "é", "e", "è", "e", "ë", "e", "á", "a", "à", "a", "ä", "a", "ö", "o", "ó", "o", "ü", "u", "ú", "u", "ñ", "n", "ç", "c", "&", " and ").Replace(strings.ToLower(name + " " + year))
		var b strings.Builder
		gap := false
		for _, r := range plain {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				if gap && b.Len() > 0 {
					b.WriteString(sep)
				}
				b.WriteRune(r)
				gap = false
			} else if r != '\'' {
				gap = true
			}
		}
		if b.Len() == 0 {
			return "film"
		}
		return b.String()
	}
	// Default: a dot wherever there is a space, "The.Dark.Knight.2008".
	name = strings.Join(strings.Fields(name), ".")
	if year != "" {
		return name + "." + year
	}
	return name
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

// pickSubtitle: of the equally likely files (j.Alts), the one whose lines
// sit best on the voices as they are made (a file that needs shifting
// loses to one that does not). A forced or partial file (under half the lines of
// the fullest) is never the subtitle.
func pickSubtitle(ctx context.Context, dir string, j Job, speech []int8) string {
	best, most, pick := math.Inf(-1), 0, j.Sub
	fits := map[string]syncResult{}
	lines := map[string]int{}
	for _, alt := range j.Alts {
		a := j
		a.Sub = alt
		text := func() (t string) {
			defer func() {
				if recover() != nil {
					t = ""
				}
			}()
			return readSRT(ctx, dir, a)
		}()
		starts, _ := cueTimes(text)
		lines[alt] = len(starts)
		most = max(most, len(starts))
		fits[alt] = syncText(speech, j, text)
	}
	for _, alt := range j.Alts {
		// Made for this release (fits as it is) beats fixable by a shift.
		if r := fits[alt]; lines[alt] > 0 && lines[alt] >= most/2 && max(r.Now, r.Fit-0.1) > best {
			best, pick = max(r.Now, r.Fit-0.1), alt
		}
	}
	return pick
}
func process(ctx context.Context, j Job, preview bool) string {
	return processSample(ctx, j, preview, "", 0)
}
func processSample(ctx context.Context, j Job, preview bool, sample string, seconds float64) string {
	assert(j.Sub != "" && blockReason(j) == "", "Verifică subtitrarea și sursa")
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
	var speech []int8 // heard once, for the choice and the sync
	picked := ""
	if j.AutoSync && !j.Synced && len(j.Alts) > 1 && !preview && sample == "" {
		status("Aleg subtitrarea care se potrivește cu vocea…")
		func() {
			defer func() {
				if ctx.Err() != nil {
					panic("Oprit")
				}
				recover() // no usable sound: the first subtitle stays
			}()
			speech = speechMap(ctx, j)
			j.Sub = pickSubtitle(ctx, dir, j, speech)
			picked = filepath.Base(j.Sub)
		}()
	}
	s := readSRT(ctx, dir, j)
	if j.AutoSync && !j.Synced && !strings.HasPrefix(j.Sub, "#") && !preview && sample == "" {
		status("Sincronizez subtitrarea cu vocea…")
		func() {
			defer func() {
				if ctx.Err() != nil {
					panic("Oprit")
				}
				recover() // no usable sound: export with the subtitle as it is
			}()
			if c, _ := cueTimes(s); speech == nil && len(c) >= 20 && j.Duration >= 300 {
				speech = speechMap(ctx, j)
			}
			r := syncText(speech, j, s)
			if r.OK {
				j.Offset, j.Stretch, j.Shifts = r.Offset, r.Stretch, r.Shifts
			}
			if picked != "" {
				r.Msg = "Am ales " + picked + " · " + r.Msg
			}
			note("sync", r.Msg)
		}()
	}
	s = retimeParts(s, j.Stretch, j.Offset, j.Shifts)
	if j.Tidy {
		s = tidySRT(s)
	}
	starts, _ := cueTimes(s)
	assert(len(starts) > 0, "Subtitrare goală")
	if preview {
		j.ToSDR = true // the preview frame is a JPEG: always SDR
	}
	if j.SoftSub && remuxable(j) && !preview && sample == "" {
		return remux(ctx, dir, j, s, dest)
	}
	vf := scaleFilter(j) + colourFilter(j) + renderStyled(dir, s, j)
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
					panic(encoderError(j, x))
				}
				os.Remove(tmp)
				status("Decodare pe CPU…")
				func() {
					defer func() {
						if y := recover(); y != nil {
							panic(encoderError(j, y))
						}
					}()
					run(ctx, dir, a...)
				}()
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
	if j.Episode > 0 {
		assert(key != "", "Pentru seriale e nevoie de TMDB")
		return episodeMetadata(j, key)
	}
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
		if active != nil {
			suspend(active, false)
		}
		if stop != nil {
			stop()
		}
		return true
	case "pause", "resume":
		lock.Lock()
		defer lock.Unlock()
		return active != nil && suspend(active, q.Action == "pause") == nil
	case "sync":
		lock.Lock()
		if stop != nil {
			lock.Unlock()
			panic("O operație este în curs")
		}
		ctx, cancel := context.WithCancel(context.Background())
		stop = cancel
		lock.Unlock()
		defer func() { cancel(); lock.Lock(); stop = nil; lock.Unlock() }()
		dir, e := os.MkdirTemp("", "rohd")
		check(e)
		defer os.RemoveAll(dir)
		return syncSubtitle(ctx, q.J, readSRT(ctx, dir, q.J))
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
		lock.Lock()
		notes = map[string]string{}
		lock.Unlock()
		out := process(ctx, q.J, q.Action == "preview")
		if q.Action == "encode" {
			lock.Lock()
			defer lock.Unlock()
			return out + "\n" + strings.Join(nonEmpty(notes["sync"], notes["check"]), "  ·  ")
		}
		return out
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

// readSRT returns the chosen subtitle (external file or film track) as clean
// UTF-8 SRT: Romanian comma-below letters, no formatting tags.
func readSRT(ctx context.Context, dir string, j Job) string {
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
	run(ctx, dir, append(args, "-y", "-c:s", "srt", "raw.srt")...)
	b, e := os.ReadFile(filepath.Join(dir, "raw.srt"))
	check(e)
	s, report := roCheck(string(b))
	note("check", report.String())
	return regexp.MustCompile(`<[^>]+>|\{[^}]*\}`).ReplaceAllString(s, "")
}

// blockReason: why this film cannot be exported with these settings.
// Dolby Vision 5 has no HDR10 layer: only the copy (separate track) mode keeps it right.
func blockReason(j Job) string {
	if j.Block != "" {
		return j.Block
	}
	if j.HDR == "dv5" && !(j.SoftSub && remuxable(j)) {
		return "Dolby Vision profil 5 · merge doar cu subtitrarea pe pistă separată (Setări › Subtitrare)"
	}
	return ""
}

// encoderError turns an FFmpeg failure into advice when the cause is known.
func encoderError(j Job, x any) any {
	if j.Codec == "av1" && j.Preset != "cpu" && strings.Contains(fmt.Sprint(x), "nvenc") {
		return "Placa video nu poate encoda AV1 (e nevoie de NVIDIA RTX 40 sau mai nouă). Alege H.265 în Setări › Video."
	}
	return x
}

// rescan reads the film again and keeps what the user chose or typed.
func rescan(old Job) Job {
	j := scan(old.Path)
	if j.Block == "Fișier imposibil de analizat" {
		return old
	}
	for k, v := range old.Tracks {
		if !strings.HasPrefix(k, "#") {
			j.Tracks[k] = v
		}
	}
	if old.Sub != "" {
		j.Sub = old.Sub
	}
	j.Name, j.Year, j.Title, j.Desc, j.Genre, j.Poster = first(old.Name, j.Name), first(old.Year, j.Year), old.Title, old.Desc, old.Genre, old.Poster
	j.Encoding, j.Offset, j.Stretch, j.Shifts, j.Synced, j.Alts = old.Encoding, old.Offset, old.Stretch, old.Shifts, old.Synced, old.Alts
	return j
}

func nonEmpty(v ...string) (out []string) {
	for _, s := range v {
		if s != "" {
			out = append(out, s)
		}
	}
	return
}
