package main

import (
	"context"
	"os"
	"path/filepath"
)

// remux writes the MP4 without re-encoding the picture: the subtitle becomes
// a separate track (players can switch it off), the picture is copied bit for
// bit (HDR10 and Dolby Vision included), so the export takes seconds and loses
// nothing. Sound follows the same plan as a normal export.
func remux(ctx context.Context, dir string, j Job, srt, dest string) string {
	assert(remuxable(j), "Pista separată merge doar cu filme H.264, H.265 sau AV1. Alege „Lipită în imagine” în Setări › Subtitrare.")
	check(os.WriteFile(filepath.Join(dir, "ro.srt"), []byte(srt), 0600))
	a := []string{"-i", j.Path, "-i", "ro.srt"}
	poster := ""
	if j.Poster != "" {
		poster = posterFetcher(j.Poster, filepath.Join(dir, "poster.jpg"))
	}
	if poster != "" {
		a = append(a, "-i", "poster.jpg")
	}
	a = append(a, "-map", "0:V:0", "-c:v:0", "copy")
	if j.VCodec == "hevc" {
		a = append(a, "-tag:v:0", "hvc1")
	}
	audio, _ := audioPlan(j)
	a = append(a, audio...)
	a = append(a, "-map", "1:0", "-c:s", "mov_text", "-metadata:s:s:0", "language=ron", "-metadata:s:s:0", "title=Română", "-disposition:s:0", "default")
	if poster != "" {
		a = append(a, "-map", "2:v:0", "-c:v:1", "copy", "-disposition:v:1", "attached_pic")
	}
	tmp := dest + ".partial.mp4"
	_, e := os.Stat(tmp)
	assert(os.IsNotExist(e), "Există un export parțial")
	defer os.Remove(tmp)
	a = append(a, "-map_metadata:g", "-1", "-map_chapters", "0", "-strict", "unofficial", "-max_muxing_queue_size", "4096", "-movflags", "+faststart",
		"-metadata", "title="+j.Title, "-metadata", "description="+j.Desc, "-metadata", "synopsis="+j.Desc, "-metadata", "date="+j.Year, "-metadata", "genre="+j.Genre, "-metadata", "comment=RO HD", "-n", tmp)
	run(ctx, dir, a...)
	_, e = os.Stat(dest)
	assert(os.IsNotExist(e), "Destinația există deja")
	check(os.Rename(tmp, dest))
	return dest
}
