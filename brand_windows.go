package main

import _ "embed"

//go:embed header.bgra
var brandPixels []byte

//go:embed rohdlogo_liquid.svg
var brandSVG []byte

func drawBrand(dc, x, y H) {
	info := [11]int32{40, 56, -56, 32<<16 | 1, 0, 56 * 56 * 4}
	if call(g, "SetDIBitsToDevice", dc, x, y, 56, 56, 0, 0, 0, 56, ptr(&brandPixels[0]), ptr(&info), 0) == 0 {
		w("DrawIconEx", dc, x, y, logo, 56, 56, 0, 0, 3)
	}
}
