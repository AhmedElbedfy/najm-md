package main

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

const root = "../../.."

var gold = color.NRGBA{0xf5, 0xb8, 0x3d, 0xff}

// TestCommittedAssetsAreCurrent fails when theme.css or the installer's
// pictures are out of date. Fix it with: go run ./internal/tools/genassets
func TestCommittedAssetsAreCurrent(t *testing.T) {
	files, err := Files(root)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("%s: %v (run go run ./internal/tools/genassets)", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date: run go run ./internal/tools/genassets", name)
		}
	}
}

// The icons are finished files. Every size Windows asks for has its own
// drawing, the corners are clear, and the app's icon holds the gold star.
func TestIcons(t *testing.T) {
	for _, name := range []string{"icon.ico", "file.ico"} {
		b, err := os.ReadFile(filepath.Join(root, "build", "windows", name))
		if err != nil {
			t.Fatal(err)
		}
		n := int(binary.LittleEndian.Uint16(b[4:]))
		seen := map[int]bool{}
		for i := 0; i < n; i++ {
			e := b[6+16*i:]
			size, at := binary.LittleEndian.Uint32(e[8:]), binary.LittleEndian.Uint32(e[12:])
			img, err := png.Decode(bytes.NewReader(b[at : at+size]))
			if err != nil {
				t.Fatalf("%s, picture %d: %v", name, i, err)
			}
			w := img.Bounds().Dx()
			if int(e[0]) != w%256 || img.Bounds().Dy() != w {
				t.Errorf("%s: a picture says %d but is %v", name, e[0], img.Bounds())
			}
			if _, _, _, a := img.At(0, 0).RGBA(); a > 0x4000 {
				t.Errorf("%s at %d: the corner isn't clear", name, w)
			}
			seen[w] = true
			if name != "icon.ico" {
				continue
			}
			stars := 0
			for y := 0; y < w; y++ {
				for x := 0; x < w; x++ {
					if color.NRGBAModel.Convert(img.At(x, y)) == gold {
						stars++
					}
				}
			}
			if stars < w*w/50 {
				t.Errorf("%s at %d: %d gold pixels", name, w, stars)
			}
		}
		for _, w := range []int{16, 20, 24, 32, 40, 48, 64, 256} {
			if !seen[w] {
				t.Errorf("%s has no %d x %d picture", name, w, w)
			}
		}
	}
}

// Windows Installer stretches pictures of another size, and its dialogs
// write black text over the right part.
func TestInstallerPictures(t *testing.T) {
	logo, err := Logo(root)
	if err != nil {
		t.Fatal(err)
	}
	d, b := InstallerDialog(logo), InstallerBanner(logo)
	if d.Bounds().Dx() != 493 || d.Bounds().Dy() != 312 || b.Bounds().Dx() != 493 || b.Bounds().Dy() != 58 {
		t.Fatalf("sizes: %v, %v", d.Bounds(), b.Bounds())
	}
	if c := d.NRGBAAt(103, 100); c != gold {
		t.Errorf("the dialog's star is %v", c)
	}
	for _, p := range [][2]int{{164, 0}, {300, 150}, {492, 311}} {
		if c := d.NRGBAAt(p[0], p[1]); c.R != 0xff || c.G != 0xff || c.B != 0xff {
			t.Errorf("text area at %v is %v, want white", p, c)
		}
	}
	bmp := BMP(b)
	if string(bmp[:2]) != "BM" || len(bmp) != 54+1480*58 {
		t.Errorf("banner is %d bytes, starts with %q", len(bmp), bmp[:2])
	}
}
