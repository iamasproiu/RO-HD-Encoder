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
	Codec         int   // 0 H.264, 1 H.265
}

var codec int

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
	if p.Codec == 1 {
		codec = 1
	}
	if p.Auto != nil {
		autoWiki = *p.Auto
	}
}
func savePreferences() bool {
	auto := autoWiki
	b, _ := json.Marshal(preferences{choice(17), choice(18), msg(ui[19], 0xf0, 0, 0) == 1, autoWiki, &auto, codec})
	if vault == "" || os.MkdirAll(filepath.Dir(vault), 0700) != nil || os.WriteFile(prefsFile(), b, 0600) != nil {
		alert("Nu am putut salva preferințele.")
		return false
	}
	return true
}
func startBenchmark(source *item) {
	sample := *source
	sample.Size = []string{"M", "S", "L"}[choice(18)]
	sample.Codec = []string{"h264", "hevc"}[codec]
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
