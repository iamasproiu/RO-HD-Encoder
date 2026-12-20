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

// Speech is sampled in a few windows spread over the film instead of the
// whole soundtrack: each window is reached by seeking, so a 60 GB remux is
// not read end to end before every export.
var syncWindows, syncWindow = 6, 200.0 // count, seconds each

// speechMap marks, every 20 ms, whether someone seems to speak (+1), is
// silent (-1) or was not listened to (0): the centre channel (dialogue) of
// 5.1, or the mono downmix, band-limited to voice frequencies, levelled,
// then split at silences.
func speechMap(ctx context.Context, j Job) []int8 {
	n := int(j.Duration/syncStep) + 1
	speech := make([]int8, n)
	if float64(syncWindows)*syncWindow*1.5 >= j.Duration {
		listen(ctx, j, speech, 0, j.Duration)
		return speech
	}
	gap := (j.Duration - 2*60 - syncWindow) / float64(syncWindows-1) // skip the first and last minute (logos, credits)
	for k := range syncWindows {
		listen(ctx, j, speech, 60+float64(k)*gap, syncWindow)
	}
	return speech
}

// listen analyses length seconds of sound from start into speech.
func listen(ctx context.Context, j Job, speech []int8, start, length float64) {
	src := "0:a:0?"
	if j.Audio >= 0 && j.AudioTracks != nil {
		src = fmt.Sprintf("0:%d", j.Audio)
	}
	mono := "aformat=channel_layouts=mono"
	if j.AudioChannels >= 6 {
		mono = "pan=mono|c0=FC"
	}
	c := commandContext(ctx, ff, "-hide_banner", "-nostdin", "-loglevel", "info", "-ss", fmt.Sprintf("%.3f", start), "-t", fmt.Sprintf("%.3f", length), "-i", j.Path, "-map", src, "-vn", "-sn", "-dn",
		"-af", mono+",highpass=f=200,lowpass=f=3500,dynaudnorm=f=150:g=15,silencedetect=noise=-30dB:d=0.35", "-f", "null", "-")
	pipe, e := c.StderrPipe()
	check(e)
	check(c.Start())
	n := len(speech)
	set := func(from, to float64, v int8) {
		for i := max(0, int(from/syncStep)); i < min(n, int(to/syncStep)+1); i++ {
			speech[i] = v
		}
	}
	set(start, start+length, 1)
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
			set(start+quiet, start+v, -1)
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
		set(start+quiet, start+length, -1)
	}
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

func alignCues(speech []int8, starts, ends []float64) syncResult {
	n := len(speech)
	// prefix[i]: speech frames minus silent frames before frame i (frames
	// not listened to count for neither).
	prefix := make([]int, n+1)
	heard := make([]int, n+1)
	for i, s := range speech {
		prefix[i+1] = prefix[i] + int(s)
		heard[i+1] = heard[i] + int(s*s)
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
	// covered: subtitle frames that fall where the sound was analysed.
	covered := 0
	for k := range starts {
		a := max(0, min(n, int(starts[k]/syncStep)))
		b := max(0, min(n, int(ends[k]/syncStep)))
		covered += heard[b] - heard[a]
	}
	if covered < int(60/syncStep) {
		return syncResult{Msg: "Prea puțină vorbire analizată pentru sincronizare"}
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
