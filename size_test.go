package main

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRateLimits(t *testing.T) {
	j := Job{Preset: "balanced", Bitrate: 3000, Duration: 7200, CopyAudio: true, AudioKbps: 160, AudioTracks: map[string]string{"#1": "x"}, Audio: 1}
	a := strings.Join(profileArgs(j), " ")
	if !strings.Contains(a, "-cq 22") || !strings.Contains(a, "-maxrate 3000k") {
		t.Fatal(a)
	}
	j.SizeCap = 1950 // ~1.9 GB for 2 h: about 2000 kbit/s video
	target, _ := videoRate(j)
	if target < 1800 || target > 2200 || strings.Contains(strings.Join(profileArgs(j), " "), "-cq") {
		t.Fatal(target)
	}
	if mb := estimateMB(j); mb > 1950 || mb < 1700 {
		t.Fatal(mb)
	}
	j.Dialog, j.AudioChannels = true, 6
	if !strings.Contains(strings.Join(profileArgs(j), " "), "pan=stereo") {
		t.Fatal("dialog")
	}
	if !strings.Contains(tidySRT("1\n00:00:01,000 --> 00:00:01,200\nO replică destul de lungă pentru citit\n\n2\n00:00:05,000 --> 00:00:06,000\nB\n"), "00:00:01,000 --> 00:00:03,") {
		t.Fatal(tidySRT("1\n00:00:01,000 --> 00:00:01,200\nO replică destul de lungă pentru citit\n"))
	}
	if strings.Contains(tidySRT("1\n00:00:01,000 --> 00:00:04,000\nA\n\n2\n00:00:02,000 --> 00:00:03,000\nB\n"), "00:00:04,000") {
		t.Fatal("overlap")
	}
}

// A film with a low bitrate must not come out bigger; the chosen audio
// track, chapters and the yellow boxed style must survive the export.
func TestNotBigger(t *testing.T) {
	ff, probe = os.Getenv("FF"), os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	d := t.TempDir()
	meta := filepath.Join(d, "ch.txt")
	os.WriteFile(meta, []byte(";FFMETADATA1\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=0\nEND=4000\ntitle=Unu\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=4000\nEND=8000\ntitle=Doi\n"), 0600)
	v := filepath.Join(d, "Low.2024.mkv")
	run(context.Background(), d, "-f", "lavfi", "-i", "testsrc2=s=1280x720:d=8", "-f", "lavfi", "-i", "sine=f=300:d=8", "-f", "lavfi", "-i", "sine=f=800:d=8", "-i", meta,
		"-map", "0", "-map", "1", "-map", "2", "-map_chapters", "3", "-c:v", "libx264", "-b:v", "400k", "-c:a", "aac", "-metadata:s:a:1", "language=ron", "-disposition:a:0", "0", "-disposition:a:1", "default", v)
	check(os.WriteFile(filepath.Join(d, "Low.2024.ro.srt"), []byte("1\n00:00:00,100 --> 00:00:00,300\nȘi mâine.\n"), 0600))
	j := scan(v)
	if j.Audio != 2 || j.Bitrate < 200 || j.Bitrate > 700 {
		t.Fatal(j.Audio, j.Bitrate, j.AudioTracks)
	}
	j.Preset, j.Tidy, j.SubYellow, j.SubBox, j.SubHigh = "cpu", true, true, true, true
	out := process(context.Background(), j, false)
	a, _ := os.Stat(v)
	b, _ := os.Stat(out)
	if b.Size() > a.Size()*11/10 {
		t.Fatal(a.Size(), b.Size())
	}
	info, _ := command(probe, "-v", "error", "-show_chapters", "-show_entries", "stream=codec_type:stream_tags=language", "-of", "csv=p=0", out).Output()
	if !strings.Contains(string(info), "Doi") || strings.Count(string(info), "audio") != 1 {
		t.Fatal(string(info))
	}
	_ = strconv.Itoa
}
