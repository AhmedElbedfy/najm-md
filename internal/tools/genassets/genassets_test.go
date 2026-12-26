package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCommittedAssetsAreCurrent fails when theme.css or the icons are out of
// date. Fix it with: go run ./internal/tools/genassets
func TestCommittedAssetsAreCurrent(t *testing.T) {
	files, err := Files()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("%s: %v (run go run ./internal/tools/genassets)", name, err)
		}
		if strings.HasSuffix(name, ".png") {
			// Floating-point rounding can differ by CPU and build flags, so
			// compare pixels with a small tolerance instead of bytes.
			if !similarPNG(t, got, want) {
				t.Errorf("%s is out of date: run go run ./internal/tools/genassets", name)
			}
			continue
		}
		if strings.HasSuffix(name, ".ico") {
			if len(got) < 6 || !bytes.Equal(got[:6], want[:6]) {
				t.Errorf("%s is out of date: run go run ./internal/tools/genassets", name)
			}
			continue
		}
		if strings.HasSuffix(name, ".bmp") {
			// The same rounding tolerance as for PNG.
			if !similarBMP(got, want) {
				t.Errorf("%s is out of date: run go run ./internal/tools/genassets", name)
			}
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date: run go run ./internal/tools/genassets", name)
		}
	}
}

func TestIconCornersTransparentCentreGold(t *testing.T) {
	img := Icon(64)
	if a := img.NRGBAAt(0, 0).A; a != 0 {
		t.Errorf("corner alpha %d, want 0", a)
	}
	c := img.NRGBAAt(32, 30)
	if c.R < 0xe0 || c.G < 0xa0 {
		t.Errorf("centre %v is not gold", c)
	}
	if e := img.NRGBAAt(32, 4); e != indigo {
		t.Errorf("top edge %v is not indigo", e)
	}
}

func similarPNG(t *testing.T, a, b []byte) bool {
	ia, err := png.Decode(bytes.NewReader(a))
	if err != nil {
		return false
	}
	ib, err := png.Decode(bytes.NewReader(b))
	if err != nil || ia.Bounds() != ib.Bounds() {
		return false
	}
	r := ia.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, a1 := ia.At(x, y).RGBA()
			r2, g2, b2, a2 := ib.At(x, y).RGBA()
			for _, d := range []int{int(r1) - int(r2), int(g1) - int(g2), int(b1) - int(b2), int(a1) - int(a2)} {
				if d > 0x400 || d < -0x400 {
					return false
				}
			}
		}
	}
	return true
}

func similarBMP(a, b []byte) bool {
	if len(a) != len(b) || len(a) < 54 || !bytes.Equal(a[:54], b[:54]) {
		return false
	}
	for i := 54; i < len(a); i++ {
		if d := int(a[i]) - int(b[i]); d < -3 || d > 3 {
			return false
		}
	}
	return true
}

// Windows Installer stretches pictures of another size, and its dialogs
// write black text over the right part.
func TestInstallerPictures(t *testing.T) {
	d, b := InstallerDialog(), InstallerBanner()
	if d.Bounds().Dx() != 493 || d.Bounds().Dy() != 312 || b.Bounds().Dx() != 493 || b.Bounds().Dy() != 58 {
		t.Fatalf("sizes: %v, %v", d.Bounds(), b.Bounds())
	}
	if c := d.NRGBAAt(82, 122); c != gold {
		t.Errorf("the dialog's star is %v", c)
	}
	for _, p := range [][2]int{{165, 0}, {300, 150}, {492, 311}} {
		if c := d.NRGBAAt(p[0], p[1]); c.R != 0xff || c.G != 0xff || c.B != 0xff {
			t.Errorf("text area at %v is %v, want white", p, c)
		}
	}
	bmp := BMP(b)
	if string(bmp[:2]) != "BM" || len(bmp) != 54+1480*58 {
		t.Errorf("banner is %d bytes, starts with %q", len(bmp), bmp[:2])
	}
}
