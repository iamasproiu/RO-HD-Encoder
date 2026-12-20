package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type clockView struct {
	Elapsed, Remaining, Finish, FPS string
	Percent                         int
}

func hhmmss(n int) string { n = max(0, n); return fmt.Sprintf("%02d:%02d:%02d", n/3600, n/60%60, n%60) }

// runtime formats a film's length as 2 h 49 min (or 49 min).
func runtimeLabel(seconds float64) string {
	n := int(seconds + 0.5)
	if n <= 0 {
		return ""
	}
	if n < 3600 {
		return fmt.Sprintf("%d min", (n+30)/60)
	}
	return fmt.Sprintf("%d h %02d min", n/3600, n/60%60)
}
func clockAt(start, now time.Time, duration float64, raw string) clockView {
	elapsed := now.Sub(start).Seconds()
	r := clockView{Elapsed: hhmmss(int(elapsed)), Remaining: "Se calculează", Finish: "—", FPS: "—"}
	p, f, _ := strings.Cut(raw, " · ")
	var h, m, sec int
	if n, _ := fmt.Sscanf(p, "%d:%d:%d", &h, &m, &sec); n != 3 {
		return r
	}
	fps, _ := strconv.ParseFloat(strings.TrimSuffix(f, " fps"), 64)
	if fps > 0 {
		r.FPS = fmt.Sprintf("%.0f fps", fps)
	}
	pos := float64(3600*h + 60*m + sec)
	if duration <= 0 || pos <= 0 || fps <= 0 {
		return r
	}
	r.Percent = min(99, int(100*pos/duration))
	if duration-pos < 1 {
		r.Remaining = "Finalizare"
		return r
	}
	if elapsed < 3 {
		return r
	}
	eta := int(math.Ceil(elapsed * (duration - pos) / pos))
	r.Remaining = hhmmss(eta)
	r.Finish = now.Add(time.Duration(eta) * time.Second).Format("15:04:05")
	return r
}
