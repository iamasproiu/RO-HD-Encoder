package main

// decodeArgs go before the source -i. NVENC presets decode on the same GPU
// (NVDEC); FFmpeg falls back to the CPU decoder when the codec is not supported.
func decodeArgs(j Job) []string {
	if j.Preset == "cpu" {
		return nil
	}
	return []string{"-hwaccel", "cuda"}
}

// scaleFilter caps the picture at 1920×1080 (like HandBrake's 1080p presets),
// before the subtitle is drawn: 4K sources encode several times faster.
func scaleFilter(width, height int) string {
	if width <= 1920 && height <= 1080 {
		return ""
	}
	return "scale=w=1920:h=1080:force_original_aspect_ratio=decrease:force_divisible_by=2:flags=bicubic,"
}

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
		} else {
			// Adaptive quantization spends bits on flat areas (skies, faces, dark
			// scenes) where banding shows first; it runs on the GPU at almost no cost.
			a = append(a, "-tune", "hq", "-spatial-aq", "1", "-aq-strength", "8")
		}
	}
	a = append(a, "-pix_fmt", "yuv420p", "-max_muxing_queue_size", "4096")
	// AAC stereo is already what the MP4 needs: copy it in every profile.
	if j.CopyAudio {
		a = append(a, "-c:a", "copy")
	} else {
		a = append(a, "-c:a", "aac", "-b:a", "160k", "-ac", "2")
	}
	if j.Preset != "turbo" {
		a = append(a, "-movflags", "+faststart")
	}
	return a
}
