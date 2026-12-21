package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A film whose speech is 2,5 s later than its subtitle, and one made for 25 fps.
func TestAutoSync(t *testing.T) {
	ff, probe = os.Getenv("FF"), os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	const rate, length = 8000, 600.0
	var starts, ends []float64
	for t0, k := 3.0, 0; t0 < length-10; k++ {
		d := 1.2 + float64((k*7)%5)*0.6
		starts, ends = append(starts, t0), append(ends, t0+d)
		t0 += d + 0.8 + float64((k*13)%7)*0.5
	}
	pcm := make([]int16, int(length*rate))
	for k := range starts {
		for i := int(starts[k] * rate); i < int(ends[k]*rate); i++ {
			pcm[i] = int16(9000 * math.Sin(2*math.Pi*700*float64(i)/rate) * (0.6 + 0.4*math.Sin(2*math.Pi*4*float64(i)/rate)))
		}
	}
	wav := filepath.Join(t.TempDir(), "voice.wav")
	writeWav(wav, rate, pcm)
	j := Job{Path: wav, Duration: length, Audio: -1}
	srt := func(scale, shift float64) string {
		var b strings.Builder
		for k := range starts {
			fmt.Fprintf(&b, "%d\n%s --> %s\nReplica %d\n\n", k+1, srtStamp((starts[k]-shift)/scale), srtStamp((ends[k]-shift)/scale), k)
		}
		return b.String()
	}
	r := syncSubtitle(context.Background(), j, srt(1, 2.5))
	if !r.OK || math.Abs(r.Offset-2.5) > 0.1 || r.Stretch != 1 {
		t.Fatal(r)
	}
	r = syncSubtitle(context.Background(), j, srt(25/23.976, 0))
	if !r.OK || r.Stretch != 25/23.976 || math.Abs(r.Offset) > 0.2 {
		t.Fatal(r)
	}
	if r = syncSubtitle(context.Background(), j, srt(1, 0)); r.OK {
		t.Fatal(r)
	}
	// Only a few windows of the film are heard (as for a long film).
	defer func(n int, w, u float64) { syncWindows, syncWindow, wholeUpTo = n, w, u }(syncWindows, syncWindow, wholeUpTo)
	syncWindows, syncWindow, wholeUpTo = 4, 60, 0
	if m := speechMap(context.Background(), j); m[int(30/syncStep)] != 0 || m[int(70/syncStep)] == 0 {
		t.Fatal("windows")
	}
	r = syncSubtitle(context.Background(), j, srt(1, -3.2))
	if !r.OK || math.Abs(r.Offset+3.2) > 0.1 || r.Stretch != 1 {
		t.Fatal(r)
	}
	r = syncSubtitle(context.Background(), j, srt(23.976/25, 1))
	if !r.OK || r.Stretch != 23.976/25 || math.Abs(r.Offset-1) > 0.2 {
		t.Fatal(r)
	}
	if r = syncSubtitle(context.Background(), j, srt(1, 0)); r.OK {
		t.Fatal(r)
	}
	if out := retimeSRT("1\n00:00:10,000 --> 00:00:12,000\nA\n", 2, 1); !strings.Contains(out, "00:00:21,000 --> 00:00:25,000") {
		t.Fatal(out)
	}
}

func writeWav(path string, rate int, pcm []int16) {
	f, _ := os.Create(path)
	defer f.Close()
	h := []any{[4]byte{'R', 'I', 'F', 'F'}, uint32(36 + len(pcm)*2), [4]byte{'W', 'A', 'V', 'E'}, [4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16), [4]byte{'d', 'a', 't', 'a'}, uint32(len(pcm) * 2)}
	for _, v := range h {
		binary.Write(f, binary.LittleEndian, v)
	}
	binary.Write(f, binary.LittleEndian, pcm)
}
