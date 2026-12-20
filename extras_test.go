package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShiftAndSync(t *testing.T) {
	s := "1\n00:00:01,000 --> 00:00:02,500\nA\n\n2\n00:00:10,000 --> 00:00:12,000\nB\n"
	out := shiftSRT(s, -1.5)
	if !strings.Contains(out, "00:00:00,000 --> 00:00:01,000") || !strings.Contains(out, "00:00:08,500 --> 00:00:10,500") {
		t.Fatal(out)
	}
	if strings.Contains(shiftSRT(s, -3), "\nA") {
		t.Fatal("cue before start kept")
	}
	var long strings.Builder
	for i := 0; i < 20; i++ {
		long.WriteString(srtStamp(float64(i*400)) + " --> " + srtStamp(float64(i*400+2)) + "\nx\n\n")
	}
	if syncWarning(long.String(), 7700, 0) != "" || syncWarning(long.String(), 5000, 0) == "" || syncWarning(long.String(), 20000, 0) == "" {
		t.Fatal("sync")
	}
}
func TestHEVCAndPoster(t *testing.T) {
	args := strings.Join(profileArgs(Job{Preset: "balanced", Codec: "hevc"}), " ")
	if !strings.Contains(args, "hevc_nvenc") || !strings.Contains(args, "hvc1") {
		t.Fatal(args)
	}
	ff, probe = os.Getenv("FF"), os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	d := t.TempDir()
	v := filepath.Join(d, "Poster.2024.mkv")
	run(context.Background(), d, "-f", "lavfi", "-i", "color=c=black:s=640x360:d=2", "-f", "lavfi", "-i", "sine=d=2", "-c:v", "libx264", "-c:a", "aac", v)
	run(context.Background(), d, "-f", "lavfi", "-i", "color=c=red:s=200x300", "-frames:v", "1", "poster.jpg")
	check(os.WriteFile(filepath.Join(d, "Poster.2024.ro.srt"), []byte("1\n00:00:00,100 --> 00:00:01,900\nMâine.\n"), 0600))
	posterFetcher = func(_, path string) string {
		b, _ := os.ReadFile(filepath.Join(d, "poster.jpg"))
		os.WriteFile(path, b, 0600)
		return path
	}
	defer func() { posterFetcher = fetchPoster }()
	j := scan(v)
	j.Preset, j.Codec, j.Poster, j.Offset = "cpu", "hevc", "https://image.tmdb.org/x.jpg", 0.2
	out := process(context.Background(), j, false)
	b, _ := command(probe, "-v", "error", "-show_entries", "stream=codec_name:stream_disposition=attached_pic", "-of", "csv=p=0", out).Output()
	if !strings.Contains(string(b), "hevc") || !strings.Contains(string(b), "mjpeg,1") {
		t.Fatal(string(b))
	}
}
