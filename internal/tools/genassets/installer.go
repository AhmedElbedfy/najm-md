package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
)

// The two pictures in the installer's windows, at the sizes Windows
// Installer's standard dialogs expect. Both dialogs write black text on the
// white part.

// InstallerDialog is the background of the first and last page: a black strip
// with the logo on the left, white on the right.
func InstallerDialog(logo image.Image) *image.NRGBA {
	const w, h, strip, size = 493, 312, 164, 96
	img := white(w, h)
	draw.Draw(img, image.Rect(0, 0, strip, h), image.Black, image.Point{}, draw.Src)
	place(img, logo, (strip-size)/2, 76, size)
	return img
}

// InstallerBanner is the strip at the top of the pages in between: white,
// with the logo on the right.
func InstallerBanner(logo image.Image) *image.NRGBA {
	const w, h, size = 493, 58, 40
	img := white(w, h)
	place(img, logo, w-size-10, (h-size)/2, size)
	return img
}

func white(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	return img
}

// place puts the logo on img, scaled down to size pixels: each pixel is the
// average of the part of the logo it covers. Whole numbers only, so every PC
// draws the same bytes.
func place(img *image.NRGBA, logo image.Image, x0, y0, size int) {
	b := logo.Bounds()
	n := b.Dx()
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// Work on a grid of n*size steps, so that both pictures' pixels
			// have whole edges: a logo pixel is size steps, ours is n.
			var r, g, bl, a, area uint64
			for ly := y * n / size; ly*size < (y+1)*n; ly++ {
				hy := min((ly+1)*size, (y+1)*n) - max(ly*size, y*n)
				for lx := x * n / size; lx*size < (x+1)*n; lx++ {
					part := uint64(hy * (min((lx+1)*size, (x+1)*n) - max(lx*size, x*n)))
					cr, cg, cb, ca := logo.At(b.Min.X+lx, b.Min.Y+ly).RGBA() // times alpha
					r, g, bl, a = r+uint64(cr)*part, g+uint64(cg)*part, bl+uint64(cb)*part, a+uint64(ca)*part
					area += part
				}
			}
			under := img.NRGBAAt(x0+x, y0+y)
			over := func(sum uint64, u uint8) uint8 {
				return uint8((sum + uint64(u)*257*(area*0xffff-a)/0xffff + area*0xffff/510) * 255 / (area * 0xffff))
			}
			img.SetNRGBA(x0+x, y0+y, color.NRGBA{over(r, under.R), over(g, under.G), over(bl, under.B), 0xff})
		}
	}
}

// BMP writes an opaque picture as a 24-bit Windows bitmap, the only format
// Windows Installer's dialogs show.
func BMP(img *image.NRGBA) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	stride := (w*3 + 3) &^ 3
	const header = 14 + 40
	var out bytes.Buffer
	le := func(v any) { binary.Write(&out, binary.LittleEndian, v) }
	out.WriteString("BM")
	le(uint32(header + stride*h))
	le(uint32(0))
	le(uint32(header))
	le(uint32(40))
	le([2]int32{int32(w), int32(h)}) // positive height: rows run bottom to top
	le([2]uint16{1, 24})
	le([6]uint32{0, uint32(stride * h), 3780, 3780, 0, 0}) // 96 dpi
	row := make([]byte, stride)
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			row[x*3], row[x*3+1], row[x*3+2] = c.B, c.G, c.R
		}
		out.Write(row)
	}
	return out.Bytes()
}
