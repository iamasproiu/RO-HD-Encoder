package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestColourInfo(t *testing.T) {
	for _, c := range []struct {
		trc, prim  string
		dv, compat int
		want       string
	}{
		{"smpte2084", "bt2020", 0, -1, "pq"},
		{"arib-std-b67", "bt2020", 0, -1, "hlg"},
		{"bt709", "bt709", 0, -1, ""},
		{"bt709", "bt2020", 0, -1, "wide"},
		{"smpte2084", "bt2020", 8, 1, "pq"},
		{"arib-std-b67", "bt2020", 8, 4, "hlg"},
		{"bt709", "bt709", 8, 2, ""},
		{"", "", 5, 0, "dv5"},
	} {
		if got, _ := colourInfo(c.trc, c.prim, c.dv, c.compat, ""); got != c.want {
			t.Error(c, got)
		}
	}
}

// An HDR10 film with 5.1 sound: kept as HEVC 10-bit PQ with stereo plus the
// original surround track, or converted to SDR H.264 when asked.
func TestHDRAndSurround(t *testing.T) {
	ff, probe = os.Getenv("FF"), os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	d := t.TempDir()
	v := filepath.Join(d, "Hdr.2024.mkv")
	run(context.Background(), d, "-f", "lavfi", "-i", "testsrc2=s=1280x720:d=3", "-f", "lavfi", "-i", "sine=d=3",
		"-filter_complex", "[1]pan=5.1|FL=c0|FR=c0|FC=c0|LFE=c0|BL=c0|BR=c0[a]", "-map", "0:v", "-map", "[a]",
		"-c:v", "libx265", "-pix_fmt", "yuv420p10le", "-color_primaries", "bt2020", "-color_trc", "smpte2084", "-colorspace", "bt2020nc",
		"-x265-params", "log-level=error", "-c:a", "eac3", v)
	check(os.WriteFile(filepath.Join(d, "Hdr.2024.ro.srt"), []byte("1\n00:00:00,100 --> 00:00:02,000\nȘi mâine.\n"), 0600))
	j := scan(v)
	if j.HDR != "pq" || j.Block != "" || j.AudioChannels != 6 || !strings.Contains(j.Info, "HDR10") {
		t.Fatal(j.HDR, j.Block, j.AudioChannels, j.Info)
	}
	j.Preset, j.Codec, j.Surround, j.Dialog = "cpu", "h264", true, true
	probeOut := func(out string) string {
		b, _ := command(probe, "-v", "error", "-show_entries", "stream=codec_name,pix_fmt,color_transfer,channels", "-of", "csv=p=0", out).Output()
		return string(b)
	}
	out := process(context.Background(), j, false)
	if s := probeOut(out); !strings.Contains(s, "hevc,yuv420p10le") || !strings.Contains(s, "smpte2084") || !strings.Contains(s, "eac3,6") || !strings.Contains(s, "aac,2") {
		t.Fatal(s)
	}
	os.Remove(out)
	j.ToSDR, j.Surround = true, false
	out = process(context.Background(), j, false)
	if s := probeOut(out); !strings.Contains(s, "h264,yuv420p") || !strings.Contains(s, "bt709") || strings.Contains(s, "eac3") {
		t.Fatal(s)
	}
	if !strings.HasPrefix(process(context.Background(), j, true), "data:image/jpeg") {
		t.Fatal("preview")
	}
}
