package main

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/png"
	"math"
)

// surfaceBuf is a 32-bit BGRX picture the window paints in one copy.
type surfaceBuf struct {
	Pix  []byte
	W, H int
}

// fillRound draws an anti-aliased rounded rectangle (x, y, w, h, radius in
// device pixels) using the distance to its edge for coverage.
func (s surfaceBuf) fillRound(x, y, w, h, r float64, color uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	r = math.Max(0, math.Min(r, math.Min(w, h)/2))
	cr, cg, cb := float64(color>>16&255), float64(color>>8&255), float64(color&255)
	x0, y0 := max(0, int(math.Floor(x))), max(0, int(math.Floor(y)))
	x1, y1 := min(s.W, int(math.Ceil(x+w))), min(s.H, int(math.Ceil(y+h)))
	for py := y0; py < y1; py++ {
		cy := float64(py) + 0.5
		row := py * s.W * 4
		for px := x0; px < x1; px++ {
			cx := float64(px) + 0.5
			// coverage along each axis for straight edges
			a := math.Min(clamp01(cx-x+0.5), clamp01(x+w-cx+0.5)) * math.Min(clamp01(cy-y+0.5), clamp01(y+h-cy+0.5))
			if r > 0 {
				dx := math.Max(math.Max(x+r-cx, cx-(x+w-r)), 0)
				dy := math.Max(math.Max(y+r-cy, cy-(y+h-r)), 0)
				if dx > 0 && dy > 0 {
					a = math.Min(a, clamp01(r-math.Hypot(dx, dy)+0.5))
				}
			}
			if a <= 0 {
				continue
			}
			k := row + px*4
			if a >= 1 {
				s.Pix[k], s.Pix[k+1], s.Pix[k+2] = byte(cb), byte(cg), byte(cr)
				continue
			}
			s.Pix[k] = byte(float64(s.Pix[k])*(1-a) + cb*a + 0.5)
			s.Pix[k+1] = byte(float64(s.Pix[k+1])*(1-a) + cg*a + 0.5)
			s.Pix[k+2] = byte(float64(s.Pix[k+2])*(1-a) + cr*a + 0.5)
		}
	}
}
func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// blend draws a premultiplied BGRA image at (x, y).
func (s surfaceBuf) blend(img []byte, iw, ih, x, y int) {
	for j := 0; j < ih; j++ {
		py := y + j
		if py < 0 || py >= s.H {
			continue
		}
		for i := 0; i < iw; i++ {
			px := x + i
			if px < 0 || px >= s.W {
				continue
			}
			src := img[(j*iw+i)*4:]
			a := int(src[3])
			if a == 0 {
				continue
			}
			k := (py*s.W + px) * 4
			for c := 0; c < 3; c++ {
				s.Pix[k+c] = byte(int(src[c]) + int(s.Pix[k+c])*(255-a)/255)
			}
		}
	}
}

// iconPixels decodes a PNG and resamples it to size×size by area averaging,
// returning premultiplied BGRA rows ready for blend.
func iconPixels(png []byte, size int) []byte {
	src, _, e := image.Decode(bytes.NewReader(png))
	if e != nil || size <= 0 {
		return nil
	}
	b := src.Bounds()
	rgba := image.NewNRGBA(b)
	draw.Draw(rgba, b, src, b.Min, draw.Src)
	sw, sh := b.Dx(), b.Dy()
	out := make([]byte, size*size*4)
	fx, fy := float64(sw)/float64(size), float64(sh)/float64(size)
	for j := 0; j < size; j++ {
		for i := 0; i < size; i++ {
			var acc [4]float64
			var wsum float64
			ys, ye := float64(j)*fy, float64(j+1)*fy
			xs, xe := float64(i)*fx, float64(i+1)*fx
			for sy := int(ys); sy < int(math.Ceil(ye)) && sy < sh; sy++ {
				wy := math.Min(ye, float64(sy+1)) - math.Max(ys, float64(sy))
				for sx := int(xs); sx < int(math.Ceil(xe)) && sx < sw; sx++ {
					wx := math.Min(xe, float64(sx+1)) - math.Max(xs, float64(sx))
					wgt := wx * wy
					p := rgba.Pix[sy*rgba.Stride+sx*4:]
					al := float64(p[3]) / 255
					acc[0] += float64(p[2]) * al * wgt
					acc[1] += float64(p[1]) * al * wgt
					acc[2] += float64(p[0]) * al * wgt
					acc[3] += float64(p[3]) * wgt
					wsum += wgt
				}
			}
			k := (j*size + i) * 4
			for c := 0; c < 4; c++ {
				out[k+c] = byte(math.Min(255, acc[c]/wsum+0.5))
			}
		}
	}
	return out
}
