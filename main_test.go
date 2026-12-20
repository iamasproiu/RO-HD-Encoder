package main

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRO(t *testing.T) {
	if decode([]byte{0xe3, 0xee, 0xba, 0xfe}, "1250") != "ăîşţ" {
		t.Fatal("cp1250")
	}
	if filename(Job{Name: "Dune: Part Two", Year: "2024"}) != "Dune.Part.Two.2024.mp4" {
		t.Fatal("name")
	}
	ff = os.Getenv("FF")
	probe = os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	d := t.TempDir()
	s := filepath.Join(d, "Test.2024.ro.srt")
	v := filepath.Join(d, "Test.2024.mkv")
	os.WriteFile(s, []byte("1\n00:00:00,200 --> 00:00:01,900\nȘtii că în țară plouă?\n"), 0600)
	run(context.Background(), d, "-f", "lavfi", "-i", "color=c=0x284560:s=960x400:d=2", "-i", s, "-c:v", "libx264", "-c:s", "srt", "-metadata:s:s:0", "language=ron", v)
	j := scan(v)
	if j.Sub != s || j.Year != "2024" {
		t.Fatal(j)
	}
	for _, k := range []string{s, "#1"} {
		j.Sub = k
		img := process(context.Background(), j, true)
		if !strings.HasPrefix(img, "data:image/jpeg") {
			t.Fatal()
		}
		data, _ := base64.StdEncoding.DecodeString(strings.Split(img, ",")[1])
		os.WriteFile("../test.jpg", data, 0600)
	}

	j.Preset = "cpu"
	j.Title = "Verificare"
	j.Desc = "Țară și cântec"
	out := process(context.Background(), j, false)
	b, e := os.ReadFile(out)
	check(e)
	if !strings.Contains(string(b), j.Desc) || strings.Index(string(b), "moov") > strings.Index(string(b), "mdat") {
		t.Fatal("mp4")
	}
	if scan(out).Info != "960 × 400 · h264" {
		t.Fatal(scan(out))
	}
}
func TestIntegratedRomanianWithoutTitle(t *testing.T) {
	ff = os.Getenv("FF")
	probe = os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	d := t.TempDir()
	v := filepath.Join(d, "The.Holiday.2006.1080p.mkv")
	os.WriteFile(filepath.Join(d, "text.srt"), []byte("1\n00:00:00,100 --> 00:00:01,900\nȘi mâine e o zi.\n"), 0600)
	run(context.Background(), d, "-f", "lavfi", "-i", "color=c=black:s=640x360:d=2", "-i", "text.srt", "-c:v", "libx264", "-c:s", "srt", "-metadata:s:s:0", "language=rum", v)
	j := scan(v)
	if j.Sub != "#1" {
		t.Fatal(j)
	}
	j.Name = ""
	j.Year = ""
	j.Preset = "cpu"
	out := process(context.Background(), j, false)
	if filepath.Base(out) != "The.Holiday.2006.mp4" {
		t.Fatal(out)
	}
	run(context.Background(), d, "-ss", "0.6", "-i", out, "-frames:v", "1", "-pix_fmt", "gray", "-f", "rawvideo", "frame.gray")
	b, e := os.ReadFile(filepath.Join(d, "frame.gray"))
	check(e)
	n := 0
	for _, p := range b[640*180:] {
		if p > 140 {
			n++
		}
	}
	if n < 50 {
		t.Fatal("missing burned subtitle")
	}
}
