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

// InstallerDialog is the background of the first and last page: a night-sky
// strip with Najm's star on the left, white on the right.
func InstallerDialog() *image.NRGBA {
	const w, h, strip = 493, 312, 164
	img := white(w, h)
	dusk := color.NRGBA{0x31, 0x2e, 0x81, 0xff}
	for y := 0; y < h; y++ {
		c := mix(indigo, dusk, float64(y)/(h-1))
		for x := 0; x < strip; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	drawStar(img, strip/2, 124, 44)
	for _, s := range [][3]float64{{34, 44, 5}, {128, 58, 7}, {24, 176, 6}, {136, 196, 4}, {62, 232, 5}, {112, 266, 7}, {30, 284, 4}} {
		drawStar(img, s[0], s[1], s[2])
	}
	return img
}

// InstallerBanner is the strip at the top of the pages in between: white,
// with the Najm icon on the right.
func InstallerBanner() *image.NRGBA {
	const w, h, size = 493, 58, 40
	img := white(w, h)
	at := image.Rect(w-size-10, (h-size)/2, w-10, (h+size)/2)
	draw.Draw(img, at, Icon(size), image.Point{}, draw.Over)
	return img
}

func white(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	return img
}

func mix(a, b color.NRGBA, f float64) color.NRGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x)*(1-f) + float64(y)*f + .5) }
	return color.NRGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
}

// drawStar puts a gold star of the icon's shape on img, with 4x4 supersampling.
func drawStar(img *image.NRGBA, cx, cy, r float64) {
	star := starPoints(cx, cy, r, r*0.43)
	const ss = 4
	for y := int(cy - r); y <= int(cy+r)+1; y++ {
		for x := int(cx - r); x <= int(cx+r)+1; x++ {
			hit := 0
			for i := 0; i < ss*ss; i++ {
				if inPoly(float64(x)+(float64(i%ss)+0.5)/ss, float64(y)+(float64(i/ss)+0.5)/ss, star) {
					hit++
				}
			}
			if hit > 0 {
				img.SetNRGBA(x, y, mix(img.NRGBAAt(x, y), gold, float64(hit)/(ss*ss)))
			}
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
