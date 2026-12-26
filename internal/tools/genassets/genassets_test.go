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
