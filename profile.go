package main

func profileArgs(j Job) []string {
	a := []string{"-c:v", "libx264", "-preset", "veryfast", "-crf", "22"}
	if j.Preset != "cpu" {
		p := "p3"
		if j.Preset == "fast" || j.Preset == "turbo" {
			p = "p1"
		}
		a = []string{"-c:v", "h264_nvenc", "-preset", p, "-rc", "vbr", "-cq", "22", "-b:v", "0", "-multipass", "disabled", "-rc-lookahead", "0"}
		if j.Preset == "turbo" {
			a = append(a, "-bf", "0", "-tune", "ull")
		}
	}
	a = append(a, "-pix_fmt", "yuv420p")
	if j.Preset == "turbo" && j.CopyAudio {
		a = append(a, "-c:a", "copy")
	} else {
		a = append(a, "-c:a", "aac", "-b:a", "160k", "-ac", "2")
	}
	if j.Preset != "turbo" {
		a = append(a, "-movflags", "+faststart")
	}
	return a
}
