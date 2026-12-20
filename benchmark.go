package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func compareSamples(ctx context.Context, j Job, presets []string) string {
	assert(j.Duration > 0, "Nu pot determina durata filmului.")
	d, e := os.MkdirTemp(filepath.Dir(j.Path), ".rohd-test-")
	check(e)
	defer os.RemoveAll(d)
	seconds := min(60.0, j.Duration)
	lines := []string{fmt.Sprintf("Primele %.1f secunde din film", seconds)}
	for _, p := range presets {
		check(ctx.Err())
		j.Preset = p
		out := filepath.Join(d, p+".mp4")
		start := time.Now()
		processSample(ctx, j, false, out, seconds)
		elapsed := time.Since(start).Seconds()
		info, e := os.Stat(out)
		check(e)
		assert(info.Size() > 0, "Export de test gol")
		label := map[string]string{"balanced": "Echilibrat P3", "fast": "Rapid P1", "cpu": "CPU", "turbo": "Turbo P1"}[p]
		lines = append(lines, fmt.Sprintf("%s · %.2f s · %.1f MB\nEstimare film întreg ~ %s", label, elapsed, float64(info.Size())/1e6, hhmmss(int(elapsed*j.Duration/seconds+0.5))))
	}
	return strings.Join(lines, "\n\n") + "\n\nEstimarea depinde de scene și de subtitrări. Mostrele au fost șterse."
}
