package main

import (
	"fmt"
	"strings"
)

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

// sizePresets: target sizes offered in Settings, in MB (4 GB fits FAT32 sticks).
var sizePresets = []int{0, 3900, 1950, 975}

// audioPlan returns the audio map, codec options and the audio bitrate.
func audioPlan(j Job) (args []string, kbps int) {
	if j.AudioTracks == nil { // queue saved by 0.12 or older
		args = []string{"-map", "0:a:0?"}
	} else if j.Audio >= 0 {
		args = []string{"-map", fmt.Sprintf("0:%d", j.Audio)}
	} else {
		return nil, 0
	}
	switch {
	case j.Dialog && j.AudioChannels > 2:
		// Centre channel (dialogue) in front, effects lower, then even loudness.
		args = append(args, "-filter:a:0", "aformat=channel_layouts=5.1,pan=stereo|FL=FC+0.30*FL+0.30*BL|FR=FC+0.30*FR+0.30*BR,loudnorm=I=-16:TP=-1.5:LRA=11,aresample=48000",
			"-c:a", "aac", "-b:a", "192k")
		kbps = 192
	case j.CopyAudio:
		args = append(args, "-c:a", "copy")
		kbps = max(j.AudioKbps, 128)
	default:
		args = append(args, "-c:a", "aac", "-b:a", "160k", "-ac", "2")
		kbps = 160
	}
	return args, kbps
}

// videoRate decides the bitrate limit: never above the source's video
// bitrate (so the MP4 is not bigger than the original), or the bitrate that
// reaches the chosen file size. target > 0 means "encode to this bitrate".
func videoRate(j Job) (target, ceiling int) {
	_, audio := audioPlan(j)
	ceiling = j.Bitrate
	if j.SizeCap > 0 && j.Duration > 0 {
		t := int(float64(j.SizeCap)*8000*0.97/j.Duration) - audio
		t = max(t, 600)
		if ceiling == 0 || t < ceiling {
			return t, t
		}
	}
	return 0, ceiling
}

// estimateMB is the largest size the export can reach, 0 if unknown.
func estimateMB(j Job) int {
	target, ceiling := videoRate(j)
	v := max(target, ceiling)
	if v == 0 || j.Duration <= 0 {
		return 0
	}
	_, audio := audioPlan(j)
	return int(float64(v+audio) * j.Duration / 8000)
}

func profileArgs(j Job) []string {
	hevc := j.Codec == "hevc"
	target, ceiling := videoRate(j)
	k := func(v int) string { return fmt.Sprintf("%dk", v) }
	var a []string
	if j.Preset == "cpu" {
		enc, crf := "libx264", "22"
		if hevc {
			enc, crf = "libx265", "24"
		}
		a = []string{"-c:v:0", enc, "-preset", "veryfast"}
		if target > 0 {
			a = append(a, "-b:v:0", k(target), "-maxrate", k(target*3/2), "-bufsize", k(target*2))
		} else {
			a = append(a, "-crf", crf)
			if ceiling > 0 {
				a = append(a, "-maxrate", k(ceiling), "-bufsize", k(ceiling*2))
			}
		}
		if hevc {
			a = append(a, "-x265-params", "log-level=error")
		}
	} else {
		p := "p3"
		if j.Preset == "fast" || j.Preset == "turbo" {
			p = "p1"
		}
		enc, cq := "h264_nvenc", "22"
		if hevc {
			enc, cq = "hevc_nvenc", "24"
		}
		a = []string{"-c:v:0", enc, "-preset", p, "-rc", "vbr", "-rc-lookahead", "0"}
		if target > 0 {
			a = append(a, "-b:v:0", k(target), "-maxrate", k(target*3/2), "-bufsize", k(target*2), "-multipass", "qres")
		} else {
			a = append(a, "-cq", cq, "-b:v:0", "0", "-multipass", "disabled")
			if ceiling > 0 {
				a = append(a, "-maxrate", k(ceiling), "-bufsize", k(ceiling*2))
			}
		}
		if j.Preset == "turbo" {
			a = append(a, "-bf", "0", "-tune", "ull")
		} else {
			// Adaptive quantization spends bits on flat areas (skies, faces, dark
			// scenes) where banding shows first; it runs on the GPU at almost no cost.
			a = append(a, "-tune", "hq", "-spatial-aq", "1", "-aq-strength", "8")
		}
	}
	a = append(a, "-pix_fmt:v:0", "yuv420p", "-max_muxing_queue_size", "4096")
	if hevc {
		a = append(a, "-tag:v:0", "hvc1") // plays in Windows, Apple and most TVs
	}
	audio, _ := audioPlan(j)
	a = append(a, audio...)
	if j.Preset != "turbo" {
		a = append(a, "-movflags", "+faststart")
	}
	return a
}

// sizeLabel: 1950 -> "1,9 GB", 820 -> "820 MB".
func sizeLabel(mb int) string {
	if mb >= 1000 {
		return strings.ReplaceAll(fmt.Sprintf("%.1f GB", float64(mb)/1000), ".", ",")
	}
	return fmt.Sprintf("%d MB", mb)
}
