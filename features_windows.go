package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ---- OpenSubtitles key, kept like the TMDB key (DPAPI, this Windows user) ----

var savedOSKey string

func osVault() string {
	if vault == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(vault), "opensubtitles.dpapi")
}
func loadOSKey() {
	if f := osVault(); f != "" {
		b, _ := os.ReadFile(f)
		savedOSKey = string(protect(b, true))
		put(ui[22], savedOSKey)
	}
}
func applyOSKey() bool {
	k := get(ui[22])
	if k == savedOSKey {
		return true
	}
	f := osVault()
	if k == "" {
		if e := os.Remove(f); e != nil && !os.IsNotExist(e) {
			alert("Cheia OpenSubtitles nu a putut fi ștearsă.")
			return false
		}
		savedOSKey = ""
		return true
	}
	b := protect([]byte(k), false)
	if f == "" || len(b) == 0 || os.MkdirAll(filepath.Dir(f), 0700) != nil || os.WriteFile(f, b, 0600) != nil {
		alert("Windows nu a putut salva cheia OpenSubtitles.")
		return false
	}
	savedOSKey = k
	return true
}

// blocked: why this film cannot be exported with the current settings.
func blocked(j *item) string {
	t := j.Job
	applyOptions(&t)
	return blockReason(t)
}

// ---- Subtitle sync and online search ----

func syncNow() {
	if selected < 0 {
		return
	}
	j := queue[selected]
	if j.Sub == "" {
		alert("Alege întâi subtitrarea.")
		return
	}
	job := j.Job
	put(ui[31], "Ascult vocea din film și potrivesc replicile…")
	async(func() func() {
		r := api(Request{Action: "sync", J: job}).(syncResult)
		return func() {
			if r.OK {
				j.Offset, j.Stretch, j.Shifts = r.Offset, r.Stretch, r.Shifts
			}
			j.Synced = true
			j.note = r.Msg
			show(selected)
			refresh()
		}
	})
}

// fetchOnline downloads a Romanian subtitle; the error, if any, becomes the note.
func fetchOnline(j *item, key string) {
	defer func() {
		if e := recover(); e != nil {
			j.note = strings.TrimPrefix(toString(e), "runtime error: ")
		}
	}()
	path, exact := downloadSubtitle(j.Job, key)
	j.Tracks[path] = filepath.Base(path)
	j.Sub = path
	// A film's hash match is timed for this exact file. Episode hashes are
	// often shared between TV and web releases: those are still checked.
	j.Synced = exact && j.Episode == 0
	j.Offset, j.Stretch, j.Shifts, j.Alts = 0, 0, nil, nil
	j.note = "Subtitrare descărcată de pe OpenSubtitles"
}
func searchOnline() {
	if selected < 0 {
		return
	}
	j := queue[selected]
	key := osKey(savedOSKey)
	if key == "" {
		alert("Pentru căutarea online e nevoie de o cheie OpenSubtitles.\n\nFă-ți un cont gratuit pe opensubtitles.com, creează o cheie API (Consumers) și pune-o în Setări › General.")
		return
	}
	copyJob := *j
	put(ui[31], "Caut subtitrare în română pe OpenSubtitles…")
	async(func() func() {
		fetchOnline(&copyJob, key)
		return func() { *j = copyJob; show(selected); refresh() }
	})
}

// ---- Pause ----

var paused bool
var pausedAt time.Time

func togglePause() {
	if current == nil {
		return
	}
	if paused {
		if api(Request{Action: "resume"}).(bool) {
			startTime = startTime.Add(time.Since(pausedAt))
			paused = false
			taskbarState(2)
		}
	} else if api(Request{Action: "pause"}).(bool) {
		paused, pausedAt = true, time.Now()
		taskbarState(8)
	}
	redraw()
}

// ---- Watched folder: films put there are added and encoded by themselves ----

var watchSizes = map[string]int64{}
var watchDone = map[string]bool{}

func watchTick() {
	dir := opts.WatchDir
	if dir == "" || busy || isSettings(page) || ff == "" {
		return
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return
	}
	inQueue := map[string]bool{}
	for _, j := range queue {
		inQueue[strings.ToLower(j.Path)] = true
	}
	var ready []string
	for _, en := range entries {
		name := en.Name()
		p := filepath.Join(dir, name)
		low := strings.ToLower(p)
		if en.IsDir() || inQueue[low] || watchDone[low] || strings.HasSuffix(low, ".partial.mp4") || !isVideo(name) {
			continue
		}
		info, e := en.Info()
		if e != nil {
			continue
		}
		// Copied completely: the same size on two checks in a row.
		if watchSizes[low] != info.Size() {
			watchSizes[low] = info.Size()
			continue
		}
		probeJob := Job{Path: p}
		applyOptions(&probeJob)
		repair(&probeJob)
		if _, e := os.Stat(outputPath(probeJob)); e == nil {
			watchDone[low] = true // encoded before
			continue
		}
		watchDone[low] = true
		ready = append(ready, p)
		stem := strings.TrimSuffix(p, filepath.Ext(p))
		for _, ext := range []string{".ro.srt", ".srt", ".ro.ass", ".ass"} {
			if _, e := os.Stat(stem + ext); e == nil {
				ready = append(ready, stem+ext)
			}
		}
	}
	if len(ready) > 0 {
		autoStart = true
		importFiles(ready)
	}
}

var autoStart bool

// startQueue begins exporting without questions (watched folder).
func startQueue() {
	if busy || current != nil {
		return
	}
	allowMissing = true
	halt = false
	next = 0
	runMark = len(history)
	advance()
}

func isVideo(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mkv", ".mp4", ".avi", ".mov", ".ts", ".m4v", ".webm", ".m2ts":
		return true
	}
	return false
}

func toString(v any) string {
	if e, ok := v.(error); ok {
		return e.Error()
	}
	if s, ok := v.(string); ok {
		return s
	}
	return "Eroare"
}
