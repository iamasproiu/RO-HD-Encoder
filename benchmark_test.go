package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSampleIsolation(t *testing.T) {
	ff = os.Getenv("FF")
	probe = os.Getenv("FP")
	if ff == "" {
		t.Skip()
	}
	d := t.TempDir()
	v := filepath.Join(d, "Clip.2025.mkv")
	run(context.Background(), d, "-f", "lavfi", "-i", "color=c=black:s=640x360:d=2", "-c:v", "libx264", v)
	check(os.WriteFile(filepath.Join(d, "Clip.2025.ro.srt"), []byte("1\n00:00:00,100 --> 00:00:01,900\nMâine.\n"), 0600))
	j := scan(v)
	r := compareSamples(context.Background(), j, []string{"cpu"})
	items, _ := os.ReadDir(d)
	if len(items) != 2 || !strings.Contains(r, "CPU") {
		t.Fatal(r, items)
	}
}
