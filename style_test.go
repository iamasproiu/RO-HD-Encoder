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
