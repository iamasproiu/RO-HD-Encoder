package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// syncResult: subtitle time t becomes t*Stretch + Offset.
type syncResult struct {
	OK              bool
	Offset, Stretch float64
	Msg             string
}

// Frame-rate mismatches seen in practice (PAL 25, film 24, NTSC 23,976).
var stretches = []float64{1, 25 / 23.976, 23.976 / 25, 24 / 23.976, 23.976 / 24, 25 / 24.0, 24 / 25.0}

const syncStep = 0.02 // seconds per frame of the speech map

var silenceRE = regexp.MustCompile(`silence_(start|end): *(-?[0-9.]+)`)

// speechMap marks, every 20 ms, whether someone seems to speak: the centre
// channel (dialogue) of 5.1, or the mono downmix, band-limited to voice
// frequencies, levelled, then split at silences.
func speechMap(ctx context.Context, j Job) []bool {
	src := "0:a:0?"
	if j.Audio >= 0 && j.AudioTracks != nil {
		src = fmt.Sprintf("0:%d", j.Audio)
	}
	mono := "aformat=channel_layouts=mono"
	if j.AudioChannels >= 6 {
		mono = "pan=mono|c0=FC"
	}
	c := commandContext(ctx, ff, "-hide_banner", "-nostdin", "-loglevel", "info", "-i", j.Path, "-map", src, "-vn", "-sn", "-dn",
		"-af", mono+",highpass=f=200,lowpass=f=3500,dynaudnorm=f=150:g=15,silencedetect=noise=-30dB:d=0.35", "-f", "null", "-")
	pipe, e := c.StderrPipe()
	check(e)
	check(c.Start())
	n := int(j.Duration/syncStep) + 1
	speech := make([]bool, n)
	for i := range speech {
		speech[i] = true
	}
	mark := func(from, to float64) {
		for i := max(0, int(from/syncStep)); i < min(n, int(to/syncStep)+1); i++ {
			speech[i] = false
		}
	}
	quiet := -1.0
	sc := bufio.NewScanner(pipe)
	for sc.Scan() {
		m := silenceRE.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		v, _ := strconv.ParseFloat(m[2], 64)
		if m[1] == "start" {
			quiet = max(0, v)
		} else if quiet >= 0 {
			mark(quiet, v)
			quiet = -1
		}
	}
	if e := c.Wait(); e != nil {
		if ctx.Err() != nil {
			panic("Oprit")
		}
		panic("Sunetul filmului nu a putut fi analizat")
	}
	if quiet >= 0 {
		mark(quiet, j.Duration)
	}
	return speech
}

// syncSubtitle finds the offset (±90 s) and frame-rate stretch that put the
// most subtitle time over speech. It only answers OK when the match is
// clearly better than the subtitle as it is.
func syncSubtitle(ctx context.Context, j Job, srt string) syncResult {
	starts, ends := cueTimes(srt)
	if len(starts) < 20 || j.Duration < 300 {
		return syncResult{Msg: "Prea puține replici pentru sincronizare automată"}
	}
	return alignCues(speechMap(ctx, j), starts, ends)
}

func alignCues(speech []bool, starts, ends []float64) syncResult {
	n := len(speech)
	// prefix[i]: speech frames minus silent frames before frame i.
	prefix := make([]int, n+1)
	for i, s := range speech {
		prefix[i+1] = prefix[i] - 1
		if s {
			prefix[i+1] = prefix[i] + 1
		}
	}
	at := func(i int) int { return prefix[max(0, min(n, i))] }
	score := func(f float64, lag int) (sum int) {
		for k := range starts {
			a := int(math.Round(starts[k]*f/syncStep)) + lag
			b := int(math.Round(ends[k]*f/syncStep)) + lag
			sum += at(b) - at(a)
		}
		return
	}
	covered := 0
	for k := range starts {
		covered += int((ends[k] - starts[k]) / syncStep)
	}
	limit := int(90 / syncStep)
	now := score(1, 0)
	best, bestF, bestLag := now, 1.0, 0
	for _, f := range stretches {
		for lag := -limit; lag <= limit; lag++ {
			if v := score(f, lag); v > best {
				best, bestF, bestLag = v, f, lag
			}
		}
	}
	off := float64(bestLag) * syncStep
	label := strings.ReplaceAll(fmt.Sprintf("%+.2f s", off), ".", ",")
	if bestF != 1 {
		label += fmt.Sprintf(" · viteză %s", strings.ReplaceAll(fmt.Sprintf("%.3f", bestF), ".", ","))
	}
	switch {
	case bestF == 1 && math.Abs(off) < 0.12:
		return syncResult{Msg: "Subtitrarea era deja sincronizată"}
	case float64(best-now) < 0.04*float64(covered) || float64(best) < 0.15*float64(covered):
		// Not a clear win: music or effects may dominate the sound.
		return syncResult{Msg: "Nu am găsit o potrivire sigură; subtitrarea rămâne cum e"}
	}
	return syncResult{OK: true, Offset: off, Stretch: bestF, Msg: "Sincronizată automat: " + label}
}
