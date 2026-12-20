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
// or 1280×720 for phones, before the subtitle is drawn: 4K sources encode
// several times faster.
func scaleFilter(j Job) string {
	w, h := 1920, 1080
	if j.Res720 {
		w, h = 1280, 720
	}
	if j.Width <= w && j.Height <= h {
		return ""
	}
	return fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease:force_divisible_by=2:flags=bicubic,", w, h)
}

// keepHDR: the export stays HDR (HEVC 10-bit with the source's colour tags).
func keepHDR(j Job) bool { return (j.HDR == "pq" || j.HDR == "hlg") && !j.ToSDR }

// remuxable: the source picture can go into MP4 untouched.
func remuxable(j Job) bool { return j.VCodec == "h264" || j.VCodec == "hevc" || j.VCodec == "av1" }

// colourFilter goes after scaling, before the subtitle. HDR kept: 10-bit
// planes for the subtitle. HDR to SDR: tone mapping
// with zimg (Hable, like the HandBrake and mpv defaults). BT.2020 SDR: gamut to BT.709.
func colourFilter(j Job) string {
	switch {
	case j.HDR == "pq" || j.HDR == "hlg":
		if keepHDR(j) {
			return "format=yuv420p10le,"
		}
		tin := "smpte2084"
		if j.HDR == "hlg" {
			tin = "arib-std-b67"
		}
		return "zscale=tin=" + tin + ":min=bt2020nc:pin=bt2020:rin=tv:t=linear:npl=100,format=gbrpf32le,zscale=p=bt709,tonemap=tonemap=hable:desat=0,zscale=t=bt709:m=bt709:r=tv,format=yuv420p,"
	case j.HDR == "wide":
		return "zscale=tin=bt709:min=bt2020nc:pin=bt2020:rin=tv:t=bt709:m=bt709:p=bt709:r=tv,format=yuv420p,"
	}
	return ""
}

// sizePresets: target sizes offered in Settings, in MB (4 GB fits FAT32 sticks).
var sizePresets = []int{0, 3900, 1950, 975}

// audioPlan returns the audio maps, codec options and the total audio bitrate.
// The first track is stereo (plays everywhere); with Surround, the original
// 5.1/7.1/Atmos track follows: E-AC-3 (Atmos included), AC-3 and AAC are
// copied untouched, TrueHD, DTS, FLAC and PCM (not playable from MP4 on most
// devices) become E-AC-3 5.1 at 640 kbit/s.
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
		args = append(args, "-filter:a:0", "aformat=channel_layouts=5.1,pan=stereo|FL=FC+0.30*FL+0.30*BL|FR=FC+0.30*FR+0.30*BR,dynaudnorm=f=250:g=15:m=6:p=0.89,aresample=48000",
			"-c:a:0", "aac", "-b:a:0", "192k")
		kbps = 192
	case j.CopyAudio:
		args = append(args, "-c:a:0", "copy")
		kbps = max(j.AudioKbps, 128)
	default:
		args = append(args, "-c:a:0", "aac", "-b:a:0", "160k", "-ac:a:0", "2")
		kbps = 160
	}
	if j.Surround && j.AudioChannels > 2 && j.AudioTracks != nil {
		args = append(args, "-map", fmt.Sprintf("0:%d", j.Audio))
		title := "Surround 5.1"
		switch j.AudioCodec {
		case "eac3", "ac3", "aac":
			args = append(args, "-c:a:1", "copy")
			kbps += max(j.AudioKbps, 384)
			if j.AudioChannels >= 8 {
				title = "Surround 7.1"
			}
		default:
			args = append(args, "-c:a:1", "eac3", "-b:a:1", "640k", "-ac:a:1", "6")
			kbps += 640
		}
		args = append(args, "-disposition:a:0", "default", "-disposition:a:1", "0", "-metadata:s:a:0", "title=Stereo", "-metadata:s:a:1", "title="+title)
	}
	return args, kbps
}

// videoRate decides the bitrate limit: never above the source's video
// bitrate (so the MP4 is not bigger than the original), or the bitrate that
// reaches the chosen file size. target > 0 means "encode to this bitrate".
func videoRate(j Job) (target, ceiling int) {
	_, audio := audioPlan(j)
	ceiling = j.Bitrate
	if j.Res720 && j.Width*j.Height > 1280*720 && ceiling > 0 {
		// Fewer pixels need fewer bits: scale the ceiling, with some headroom.
		ceiling = min(ceiling, int(float64(ceiling)*1.3*1280*720/float64(j.Width*j.Height)))
	}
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
	if j.SoftSub && remuxable(j) {
		_, audio := audioPlan(j)
		if j.Bitrate == 0 || j.Duration <= 0 {
			return 0
		}
		return int(float64(j.Bitrate+audio) * j.Duration / 8000)
	}
	target, ceiling := videoRate(j)
	v := max(target, ceiling)
	if v == 0 || j.Duration <= 0 {
		return 0
	}
	_, audio := audioPlan(j)
	return int(float64(v+audio) * j.Duration / 8000)
}

func profileArgs(j Job) []string {
	av1 := j.Codec == "av1"
	hevc := j.Codec == "hevc" || keepHDR(j) && !av1 // 10-bit HDR needs HEVC or AV1
	target, ceiling := videoRate(j)
	k := func(v int) string { return fmt.Sprintf("%dk", v) }
	var a []string
	if j.Preset == "cpu" {
		enc, crf, preset := "libx264", "22", "veryfast"
		switch {
		case av1:
			enc, crf, preset = "libsvtav1", "30", "8"
		case hevc:
			enc, crf = "libx265", "24"
		}
		a = []string{"-c:v:0", enc, "-preset", preset}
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
		if keepHDR(j) && hevc {
			a = append(a, "-profile:v:0", "main10")
		}
	} else {
		p := "p3"
		if j.Preset == "fast" || j.Preset == "turbo" {
			p = "p1"
		}
		enc, cq := "h264_nvenc", "22"
		switch {
		case av1:
			enc, cq = "av1_nvenc", "30"
		case hevc:
			enc, cq = "hevc_nvenc", "24"
		}
		a = []string{"-c:v:0", enc, "-preset", p, "-rc", "vbr", "-rc-lookahead", "0"}
		if keepHDR(j) && hevc {
			a = append(a, "-profile:v:0", "main10")
		}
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
	switch {
	case keepHDR(j):
		// Mastering display and light level metadata travel with the frames.
		pix, trc := "yuv420p10le", "smpte2084"
		if j.Preset != "cpu" {
			pix = "p010le"
		}
		if j.HDR == "hlg" {
			trc = "arib-std-b67"
		}
		a = append(a, "-pix_fmt:v:0", pix, "-color_primaries:v:0", "bt2020", "-color_trc:v:0", trc, "-colorspace:v:0", "bt2020nc", "-color_range:v:0", "tv")
	case j.HDR != "":
		a = append(a, "-pix_fmt:v:0", "yuv420p", "-color_primaries:v:0", "bt709", "-color_trc:v:0", "bt709", "-colorspace:v:0", "bt709")
	default:
		a = append(a, "-pix_fmt:v:0", "yuv420p")
	}
	a = append(a, "-max_muxing_queue_size", "4096")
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
