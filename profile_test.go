package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTurbo(t *testing.T) {
	for _, copyAudio := range []bool{false, true} {
		args := strings.Join(profileArgs(Job{Preset: "turbo", CopyAudio: copyAudio}), " ")
		if strings.Contains(args, "faststart") || !strings.Contains(args, "-preset p1") || strings.Contains(args, "-c:a:0 copy") != copyAudio {
			t.Fatal(args)
		}
	}
	dir := t.TempDir()
	vf := renderFilter(dir, "1\n00:00:00,000 --> 00:00:01,000\nȘi mâine.\n", "M", 1280, 720, true)
	b, _ := os.ReadFile(filepath.Join(dir, "ro.ass"))
	if strings.Count(string(b), "Dialogue:") != 1 {
		t.Fatal(string(b))
	}
	if ff = os.Getenv("FF"); ff != "" {
		run(context.Background(), dir, "-f", "lavfi", "-i", "color=c=black:s=1280x720:d=1", "-vf", vf, "-frames:v", "1", "-pix_fmt", "gray", "-f", "rawvideo", "frame.gray")
		img, e := os.ReadFile(filepath.Join(dir, "frame.gray"))
		check(e)
		for _, v := range img {
			if v > 140 {
				return
			}
		}
		t.Fatal("missing subtitle")
	}
}

func TestFourKToHD(t *testing.T) {
	if scaleFilter(Job{Width: 1920, Height: 800}) != "" || !strings.HasPrefix(scaleFilter(Job{Width: 3840, Height: 1600}), "scale=") || !strings.Contains(scaleFilter(Job{Width: 1920, Height: 1080, Res720: true}), "1280") {
		t.Fatal("scale")
	}
	if strings.Contains(strings.Join(decodeArgs(Job{Preset: "cpu"}), " "), "cuda") || !strings.Contains(strings.Join(decodeArgs(Job{Preset: "turbo"}), " "), "cuda") {
		t.Fatal("decode")
	}
	ff, probe = os.Getenv("FF"), os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	d := t.TempDir()
	v := filepath.Join(d, "Big.2024.mkv")
	run(context.Background(), d, "-f", "lavfi", "-i", "color=c=black:s=3840x1600:d=1", "-c:v", "libx264", "-preset", "ultrafast", v)
	check(os.WriteFile(filepath.Join(d, "Big.2024.ro.srt"), []byte("1\n00:00:00,100 --> 00:00:00,900\nȘi mâine.\n"), 0600))
	j := scan(v)
	j.Preset = "cpu"
	out := process(context.Background(), j, false)
	if !strings.HasPrefix(scan(out).Info, "1920 × 800") {
		t.Fatal(scan(out).Info)
	}
}
