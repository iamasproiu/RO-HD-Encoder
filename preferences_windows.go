package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// autoWiki: look up film details (TMDB, else Wikipedia RO) when films are added.
var autoWiki = true
var testingSpeed bool

type preferences struct {
	Preset, Size  int
	Require, Wiki bool
	Auto          *bool // since 0.11: automatic lookup, on unless turned off
	Codec         int   // 0 H.264, 1 H.265, 2 AV1
	Export        *exportOptions
}

var codec int

// exportOptions: settings added in 0.13 (file size, folder, subtitle and sound).
type exportOptions struct {
	SizeCap                    int // index in sizePresets
	OutDir                     string
	Tidy, Dialog               bool
	SubHigh, SubYellow, SubBox bool
	HDRToSDR, NoSurround       bool // 0.14: defaults keep HDR and add the surround track
	Res720, SoftSub            bool // 0.15: phone size; subtitle as a separate track (no re-encode)
	NoAutoSync, NoAutoSubs     bool // 0.15: defaults sync to the speech and search OpenSubtitles
	SubFix                     bool // 0.17.3: sync and tidy the subtitle (off: exactly as made); replaces Tidy and NoAutoSync
	WatchDir                   string
	NameStyle                  string
}

var opts = exportOptions{Tidy: true, Dialog: true}

// applyOptions copies the current settings into a job before export.
func applyOptions(j *Job) {
	j.Preset = []string{"balanced", "fast", "cpu", "turbo"}[max(0, choice(17))]
	j.Size = []string{"M", "S", "L"}[max(0, choice(18))]
	j.Codec = []string{"h264", "hevc", "av1"}[codec]
	j.SizeCap = sizePresets[opts.SizeCap]
	j.OutDir, j.Tidy, j.Dialog = opts.OutDir, opts.SubFix, opts.Dialog
	j.SubHigh, j.SubYellow, j.SubBox = opts.SubHigh, opts.SubYellow, opts.SubBox
	j.ToSDR, j.Surround = opts.HDRToSDR, !opts.NoSurround
	j.Res720, j.SoftSub, j.AutoSync, j.NameStyle = opts.Res720, opts.SoftSub, opts.SubFix, opts.NameStyle
}

func prefsFile() string { return filepath.Join(filepath.Dir(vault), "settings.json") }
func loadPreferences() {
	if vault == "" {
		return
	}
	var p preferences
	b, e := os.ReadFile(prefsFile())
	if e != nil || json.Unmarshal(b, &p) != nil || p.Preset < 0 || p.Preset > 3 || p.Size < 0 || p.Size > 2 {
		return
	}
	msg(ui[17], 0x14e, H(p.Preset), 0)
	msg(ui[18], 0x14e, H(p.Size), 0)
	if p.Require {
		msg(ui[19], 0xf1, 1, 0)
	}
	if p.Codec == 1 || p.Codec == 2 {
		codec = p.Codec
	}
	if p.Export != nil && p.Export.SizeCap >= 0 && p.Export.SizeCap < len(sizePresets) {
		opts = *p.Export
	}
	if p.Auto != nil {
		autoWiki = *p.Auto
	}
}
func savePreferences() bool {
	auto := autoWiki
	b, _ := json.Marshal(preferences{choice(17), choice(18), msg(ui[19], 0xf0, 0, 0) == 1, autoWiki, &auto, codec, &opts})
	if vault == "" || os.MkdirAll(filepath.Dir(vault), 0700) != nil || os.WriteFile(prefsFile(), b, 0600) != nil {
		alert("Nu am putut salva preferințele.")
		return false
	}
	return true
}
func startBenchmark(source *item) {
	sample := *source
	preset := sample.Preset
	applyOptions(&sample.Job)
	sample.Preset = preset
	job := sample.Job
	sample.Duration = min(sample.Duration, 60.0)
	testingSpeed = true
	halt = false
	current = &sample
	startTime = time.Now()
	percent = 0
	counter = clockAt(startTime, startTime, sample.Duration, "")
	async(func() (finish func()) {
		var result string
		defer func() {
			if e := recover(); e != nil {
				result = fmt.Sprint(e)
			}
			finish = func() {
				testingSpeed = false
				current = nil
				refresh()
				if !halt {
					alert(result)
				}
			}
		}()
		result = api(Request{Action: "benchmark", J: job}).(string)
		return
	})
}
