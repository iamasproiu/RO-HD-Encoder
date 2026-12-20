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
		if strings.Contains(args, "faststart") || !strings.Contains(args, "-preset p1") || strings.Contains(args, "-c:a copy") != copyAudio {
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
