package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShadow(t *testing.T) {
	if !strings.Contains(wrapRO("Astăzi mergem împreună în oraș pentru a vedea luminile de Crăciun."), `\N`) {
		t.Fatal("lines")
	}
	d := t.TempDir()
	filter := styledFilter(d, "1\r\n00:00:00,000 --> 00:00:02,000\r\nȘtii că în seara asta\r\nne întoarcem acasă?\r\n", "M", 1920, 800)
	b, _ := os.ReadFile(filepath.Join(d, "ro.ass"))
	if strings.Count(string(b), "Dialogue:") != 3 {
		t.Fatal("layers")
	}
	if os.Getenv("QA") != "" {
		ff = os.Getenv("FF")
		out, _ := filepath.Abs("../style.png")
		run(context.Background(), d, "-y", "-f", "lavfi", "-i", "color=c=0x203042:s=1920x800:d=1", "-vf", "drawbox=x=960:y=0:w=960:h=800:c=0xeedbc4:t=fill,"+filter+",crop=1200:280:360:520", "-frames:v", "1", out)
	}
}

func TestNetflixRank(t *testing.T) {
	if netflixRank(fontInfo{Family: "Netflix Sans", Style: "Medium", Full: "Netflix Sans Medium"}) <= netflixRank(fontInfo{Family: "Netflix Sans", Style: "Regular", Full: "Netflix Sans Regular"}) {
		t.Fatal("medium first")
	}
	if netflixRank(fontInfo{Family: "Netflix Sans", Style: "Medium Italic"}) >= netflixRank(fontInfo{Family: "Netflix Sans", Style: "Bold"}) {
		t.Fatal("italic last")
	}
	if netflixRank(fontInfo{Family: "Segoe UI", Style: "Regular"}) >= 0 {
		t.Fatal("other fonts")
	}
	if b, e := os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"); e == nil {
		f, ok := readFontInfo(b)
		if !ok || f.Family != "DejaVu Sans" || f.Full != "DejaVu Sans Bold" {
			t.Fatal(f)
		}
	}
}
func TestRoundRect(t *testing.T) {
	s := surfaceBuf{make([]byte, 40*40*4), 40, 40}
	s.fillRound(5, 5, 30, 30, 10, 0xffffff)
	if s.Pix[(20*40+20)*4] != 255 || s.Pix[(5*40+5)*4] != 0 {
		t.Fatal("fill")
	}
	if v := s.Pix[(8*40+7)*4]; v == 0 || v == 255 {
		t.Fatal("corner antialias", v)
	}
}
