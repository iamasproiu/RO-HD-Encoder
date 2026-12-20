package main

// resolutionBadge names the picture size the way streaming apps do.
func resolutionBadge(w, h int) string {
	switch {
	case w <= 0 || h <= 0:
		return ""
	case w >= 3200 || h >= 2000:
		return "4K"
	case w >= 1800 || h >= 1000:
		return "1080p"
	case w >= 1200 || h >= 700:
		return "720p"
	}
	return "SD"
}

func hdrBadge(hdr string, dv int) string {
	switch {
	case dv > 0:
		return "Dolby Vision"
	case hdr == "pq":
		return "HDR10"
	case hdr == "hlg":
		return "HLG"
	}
	return ""
}

func soundBadge(channels int, atmos bool) string {
	switch {
	case atmos:
		return "Atmos"
	case channels >= 8:
		return "7.1"
	case channels >= 6:
		return "5.1"
	case channels == 1:
		return "Mono"
	case channels == 2:
		return "Stereo"
	}
	return ""
}

// outputSize is the picture size after the 1080p or 720p cap.
func outputSize(j Job) (int, int) {
	w, h := j.Width, j.Height
	if j.SoftSub && remuxable(j) {
		return w, h
	}
	mw, mh := 1920, 1080
	if j.Res720 {
		mw, mh = 1280, 720
	}
	if w > mw || h > mh {
		f := min(float64(mw)/float64(w), float64(mh)/float64(h))
		w, h = int(float64(w)*f)&^1, int(float64(h)*f)&^1
	}
	return w, h
}

// badges: what the film is, and what the MP4 will be.
func badges(j Job) (source, output []string) {
	add := func(list *[]string, v string) {
		if v != "" {
			*list = append(*list, v)
		}
	}
	add(&source, resolutionBadge(j.Width, j.Height))
	add(&source, hdrBadge(j.HDR, j.DV))
	add(&source, soundBadge(j.AudioChannels, j.Atmos))

	ow, oh := outputSize(j)
	add(&output, resolutionBadge(ow, oh))
	switch {
	case j.SoftSub && remuxable(j):
		add(&output, hdrBadge(j.HDR, j.DV))
		add(&output, map[string]string{"h264": "H.264", "hevc": "H.265", "av1": "AV1"}[j.VCodec])
	default:
		if keepHDR(j) {
			add(&output, hdrBadge(j.HDR, 0))
		}
		codec := map[string]string{"hevc": "H.265", "av1": "AV1"}[j.Codec]
		if codec == "" {
			codec = "H.264"
			if keepHDR(j) {
				codec = "H.265"
			}
		}
		add(&output, codec)
	}
	switch {
	case j.Surround && j.AudioChannels > 2 && j.Atmos && j.AudioCodec == "eac3":
		add(&output, "Atmos")
	case j.Surround && j.AudioChannels > 2:
		add(&output, map[bool]string{true: "7.1", false: "5.1"}[j.AudioChannels >= 8 && (j.AudioCodec == "eac3" || j.AudioCodec == "ac3" || j.AudioCodec == "aac")])
	case j.AudioChannels > 0:
		add(&output, "Stereo")
	}
	if j.SoftSub && remuxable(j) {
		add(&output, "CC RO")
	}
	return
}
