package main

import (
	_ "embed"
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed brand.png
var brandPNG []byte

//go:embed rohdlogo_liquid.svg
var brandSVG []byte

var brandCache = map[int][]byte{}

// brandIcon is the SVG logo (rendered to brand.png at 256 px) resampled to
// the exact pixel size of the header, so it stays sharp at any Windows scale.
func brandIcon(size int) []byte {
	if b, ok := brandCache[size]; ok {
		return b
	}
	b := iconPixels(brandPNG, size)
	brandCache[size] = b
	return b
}

// Display scale: 1.0 at 100 %, 1.5 at 150 % and so on.
var scale = 1.0

func px(v int) int   { return int(math.Round(float64(v) * scale)) }
func unpx(v int) int { return int(math.Floor(float64(v) / scale)) }
func dpiOf(h H) H {
	if p := u.NewProc("GetDpiForWindow"); h != 0 && p.Find() == nil {
		if v, _, _ := p.Call(h); v > 0 {
			return v
		}
	}
	if p := u.NewProc("GetDpiForSystem"); p.Find() == nil {
		if v, _, _ := p.Call(); v > 0 {
			return v
		}
	}
	dc := w("GetDC", 0)
	defer w("ReleaseDC", 0, dc)
	if v := call(g, "GetDeviceCaps", dc, 88); v > 0 {
		return v
	}
	return 96
}
func enableDPI() {
	// Per-monitor v2 (also declared in the manifest): Windows draws nothing blurry.
	if p := u.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		p.Call(^H(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
	}
	scale = float64(dpiOf(0)) / 96
}

// adjust turns a client size into a window size for the current DPI.
func adjust(style H, width, height int) (int, int) {
	r := rect{R: int32(width), B: int32(height)}
	if p := u.NewProc("AdjustWindowRectExForDpi"); p.Find() == nil {
		p.Call(ptr(&r), style, 0, 0, H(math.Round(scale*96)))
	} else {
		w("AdjustWindowRect", ptr(&r), style, 0)
	}
	return int(r.R - r.L), int(r.B - r.T)
}

// setIcons gives the title bar and taskbar the icon size Windows asks for,
// taken from the multi-size icon in the executable.
func setIcons(h H) {
	for kind, metric := range map[H]H{0: 49, 1: 11} { // ICON_SMALL: SM_CXSMICON, ICON_BIG: SM_CXICON
		size := w("GetSystemMetrics", metric)
		if p := u.NewProc("GetSystemMetricsForDpi"); p.Find() == nil {
			size, _, _ = p.Call(metric, H(math.Round(scale*96)))
		}
		if icon := w("LoadImageW", inst, 1, 1, size, size, 0); icon != 0 {
			msg(h, 0x80, kind, icon)
		}
	}
}

// styleWindow: dark title bar in the app's colour, rounded corners on Windows 11.
func styleWindow(h H) {
	dwm := syscall.NewLazyDLL("dwmapi.dll")
	set := func(attr H, v uint32) {
		dwm.NewProc("DwmSetWindowAttribute").Call(h, attr, H(unsafe.Pointer(&v)), 4)
		runtime.KeepAlive(v)
	}
	set(20, 1)               // immersive dark mode
	set(33, 2)               // round corners
	set(35, uint32(rgb(bg))) // caption colour
	set(34, uint32(rgb(line)))
	set(36, uint32(rgb(white)))
}
