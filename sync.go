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
	Shifts          []cueShift // later parts of an episode moved further
	Fit             float64    // how well the lines sit on speech, -1…1 (after the fix)
	Now             float64    // the same for the subtitle as it is
	Msg             string
}

// cueShift: cues starting at or after At (subtitle time) move By more
// seconds. TV releases with ads or recaps cut differ from the subtitle's
// release by a different amount after every cut.
type cueShift struct{ At, By float64 }

// Frame-rate mismatches seen in practice (PAL 25, film 24, NTSC 23,976).
var stretches = []float64{1, 25 / 23.976, 23.976 / 25, 24 / 23.976, 23.976 / 24, 25 / 24.0, 24 / 25.0}

const syncStep = 0.02 // seconds per frame of the speech map

const syncLimit = 150.0 // seconds the subtitle may be early or late

var silenceRE = regexp.MustCompile(`silence_(start|end): *(-?[0-9.]+)`)

// Speech is sampled in a few windows spread over the film instead of the
// whole soundtrack: each window is reached by seeking, so a 60 GB remux is
// not read end to end before every export.
var syncWindows, syncWindow = 6, 200.0 // count, seconds each

var wholeUpTo = 80 * 60.0 // seconds: up to this length the whole sound is heard

// speechMap marks, every 20 ms, whether someone seems to speak (+1), is
// silent (-1) or was not listened to (0): the centre channel (dialogue) of
// 5.1, or the mono downmix, band-limited to voice frequencies, levelled,
// then split at silences.
func speechMap(ctx context.Context, j Job) []int8 {
	n := int(j.Duration/syncStep) + 1
	speech := make([]int8, n)
	// Episodes and short films are heard whole: a cut in the middle can
	// only be placed where the sound was analysed.
	if j.Episode > 0 || j.Duration <= wholeUpTo || float64(syncWindows)*syncWindow*1.5 >= j.Duration {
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
	starts, _ := cueTimes(srt)
	if len(starts) < 20 || j.Duration < 300 {
		return syncResult{Fit: -2, Now: -2, Msg: "Prea puține replici pentru sincronizare automată"}
	}
	return syncText(speechMap(ctx, j), j, srt)
}

// syncText is syncSubtitle on a speech map already heard.
func syncText(speech []int8, j Job, srt string) syncResult {
	starts, ends := cueTimes(srt)
	if len(starts) < 20 || j.Duration < 300 {
		return syncResult{Fit: -2, Now: -2, Msg: "Prea puține replici pentru sincronizare automată"}
	}
	return alignCues(speech, starts, ends)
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
	span := func(from, to int, f float64, lag int) (sum int) {
		for k := from; k < to; k++ {
			a := int(math.Round(starts[k]*f/syncStep)) + lag
			b := int(math.Round(ends[k]*f/syncStep)) + lag
			sum += at(b) - at(a)
		}
		return
	}
	score := func(f float64, lag int) int { return span(0, len(starts), f, lag) }
	// covered: subtitle frames that fall where the sound was analysed.
	cover := func(from, to int) (c int) {
		for k := from; k < to; k++ {
			a := max(0, min(n, int(starts[k]/syncStep)))
			b := max(0, min(n, int(ends[k]/syncStep)))
			c += heard[b] - heard[a]
		}
		return
	}
	covered := cover(0, len(starts))
	if covered < int(60/syncStep) {
		return syncResult{Fit: -2, Now: -2, Msg: "Prea puțină vorbire analizată pentru sincronizare"}
	}
	limit := int(syncLimit / syncStep)
	now := score(1, 0)
	keep := syncResult{Fit: float64(now) / float64(covered), Now: float64(now) / float64(covered)}
	best, bestF, bestLag := now, 1.0, 0
	plain, plainLag := now, 0 // best at the subtitle's own speed
	length := float64(n) * syncStep
	for _, f := range stretches {
		// A speed that pushes the last line past the end of the film is wrong.
		if f != 1 && ends[len(ends)-1]*f > length+10 {
			continue
		}
		for lag := -limit; lag <= limit; lag++ {
			v := score(f, lag)
			if v > best {
				best, bestF, bestLag = v, f, lag
			}
			if f == 1 && v > plain {
				plain, plainLag = v, lag
			}
		}
	}
	// Another speed must win clearly over the best plain shift.
	if bestF != 1 && float64(best-plain) < 0.10*float64(covered) {
		best, bestF, bestLag = plain, 1, plainLag
	}
	// A real offset helps the whole film: every third with enough speech
	// heard must fit better, not only one scene that happens to match.
	holds := func(f float64, lag int) bool {
		thirds := 0
		for t := range 3 {
			from, to := t*len(starts)/3, (t+1)*len(starts)/3
			c := cover(from, to)
			if c < int(30/syncStep) {
				continue
			}
			thirds++
			if float64(span(from, to, f, lag)-span(from, to, 1, 0)) < 0.05*float64(c) {
				return false
			}
		}
		return thirds >= 2
	}
	// Episodes: the offset may change at cuts. Accept parts only when the
	// whole film was heard and they clearly beat one offset for all.
	if heardAll := heard[n] >= n*9/10; heardAll {
		if v, lags := pieces(at, starts, ends, bestF, limit); float64(v-best) >= max(float64(switchCost), 0.10*float64(covered)) && float64(v-now) >= 0.15*float64(covered) && float64(v) >= 0.20*float64(covered) {
			shifts := partShifts(at, starts, ends, bestF, lags)
			if len(shifts) > 1 {
				base := shifts[0].lag
				off := float64(base) * syncStep
				var out []cueShift
				for _, p := range shifts[1:] {
					out = append(out, cueShift{At: p.at, By: float64(p.lag-base) * syncStep})
				}
				label := strings.ReplaceAll(fmt.Sprintf("%+.2f s", off), ".", ",")
				if bestF != 1 {
					label += fmt.Sprintf(" · viteză %s", strings.ReplaceAll(fmt.Sprintf("%.3f", bestF), ".", ","))
				}
				label += fmt.Sprintf(" · %d părți", len(out)+1)
				return syncResult{OK: true, Offset: off, Stretch: bestF, Shifts: out, Fit: float64(v) / float64(covered), Now: keep.Now, Msg: "Sincronizată automat: " + label}
			}
		}
	}
	off := float64(bestLag) * syncStep
	label := strings.ReplaceAll(fmt.Sprintf("%+.2f s", off), ".", ",")
	if bestF != 1 {
		label += fmt.Sprintf(" · viteză %s", strings.ReplaceAll(fmt.Sprintf("%.3f", bestF), ".", ","))
	}
	switch {
	case bestF == 1 && math.Abs(off) < 0.25:
		keep.Msg = "Subtitrarea era deja sincronizată"
		return keep
	case float64(best-now) < 0.10*float64(covered) || float64(best) < 0.20*float64(covered) || !holds(bestF, bestLag):
		// Not a clear win everywhere: music or effects may dominate the
		// sound. The subtitle stays exactly as it was made.
		keep.Msg = "Nu am găsit o potrivire sigură; subtitrarea rămâne cum e"
		return keep
	}
	return syncResult{OK: true, Offset: off, Stretch: bestF, Fit: float64(best) / float64(covered), Now: keep.Now, Msg: "Sincronizată automat: " + label}
}

// switchCost: speech frames (20 ms) a change of offset must win, so that
// noise does not split the subtitle; 4 s of matched speech.
const switchCost = 200

// pieces gives every cue its own offset (lag in frames), changing only where
// that wins more than switchCost: the best path through cues × lags.
func pieces(at func(int) int, starts, ends []float64, f float64, limit int) (int, []int) {
	w := 2*limit + 1
	cur, prev := make([]int, w), make([]int, w)
	stay := make([][]bool, len(starts)) // came from the same lag (else jumped)
	from := make([]int, len(starts))    // best lag of the cue before
	for k := range starts {
		a := int(math.Round(starts[k] * f / syncStep))
		b := int(math.Round(ends[k] * f / syncStep))
		stay[k] = make([]bool, w)
		top, arg := math.MinInt, 0
		if k > 0 {
			for i, v := range prev {
				if v > top {
					top, arg = v, i
				}
			}
		}
		from[k] = arg
		for i := range w {
			lag := i - limit
			v := at(b+lag) - at(a+lag)
			if k > 0 {
				if prev[i] >= top-switchCost {
					v += prev[i]
					stay[k][i] = true
				} else {
					v += top - switchCost
				}
			}
			cur[i] = v
		}
		cur, prev = prev, cur
	}
	top, arg := math.MinInt, 0
	for i, v := range prev {
		if v > top {
			top, arg = v, i
		}
	}
	lags := make([]int, len(starts))
	for k := len(starts) - 1; k >= 0; k-- {
		lags[k] = arg - limit
		if k > 0 && !stay[k][arg] {
			arg = from[k]
		}
	}
	return top, lags
}

type part struct {
	at       float64 // subtitle time of the part's first cue
	lag      int
	from, to int // cues
}

// partShifts turns the cue-by-cue offsets into parts that hold up on their
// own: at least 20 cues, each clearly better at its offset than at the one
// before it, at most 8. Returns all parts (the first is the base), or none.
func partShifts(at func(int) int, starts, ends []float64, f float64, lags []int) []part {
	score := func(from, to, lag int) (sum, cover int) {
		for k := from; k < to; k++ {
			a := int(math.Round(starts[k]*f/syncStep)) + lag
			b := int(math.Round(ends[k]*f/syncStep)) + lag
			sum += at(b) - at(a)
			cover += b - a
		}
		return
	}
	var parts []part
	for k := range lags {
		if k == 0 || abs(lags[k]-parts[len(parts)-1].lag) >= 15 { // under 0,3 s is noise
			parts = append(parts, part{at: starts[k], lag: lags[k], from: k})
		}
		parts[len(parts)-1].to = k + 1
	}
	// Fold short or doubtful parts into the part before (or after).
	for changed := true; changed && len(parts) > 1; {
		changed = false
		for i := range parts {
			p := parts[i]
			n := i - 1
			if n < 0 {
				n = 1
			}
			mine, cover := score(p.from, p.to, p.lag)
			theirs, _ := score(p.from, p.to, parts[n].lag)
			if p.to-p.from < 20 || float64(mine-theirs) < max(float64(switchCost), 0.15*float64(cover)) {
				if n < i {
					parts[n].to = p.to
				} else {
					parts[n].from, parts[n].at = p.from, p.at
				}
				parts = append(parts[:i], parts[i+1:]...)
				changed = true
				break
			}
		}
	}
	// Neighbours that now share an offset become one part.
	for i := len(parts) - 1; i > 0; i-- {
		if abs(parts[i].lag-parts[i-1].lag) < 15 {
			parts[i-1].to = parts[i].to
			parts = append(parts[:i], parts[i+1:]...)
		}
	}
	if len(parts) < 2 || len(parts) > 8 {
		return nil
	}
	return parts
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
