// Command genassets writes Najm's generated assets: the theme CSS from
// majarra-core, the app icon (PNG and Windows ICO) and the installer's
// pictures. Run from the repo root:
//
//	go run ./internal/tools/genassets
//
// It uses the standard library only. A test (assets_test.go at the repo
// root's internal/tools/genassets) checks the committed files are current.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/AhmedElbedfy/majarra-core/theme"
)

func main() {
	if err := Write("."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Files returns every generated file, by path, with its content.
func Files() (map[string][]byte, error) {
	out := map[string][]byte{
		"frontend/dist/theme.css": []byte(theme.CSS()),
	}
	type opt struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Feel   string `json:"feel"`
		Brand  string `json:"brand"`
		Accent string `json:"accent"`
	}
	var opts []opt
	for _, t := range theme.All {
		opts = append(opts, opt{t.ID, t.Name, t.Feel, t.Dark.BrandBg, t.Dark.Accent})
	}
	tj, err := json.MarshalIndent(opts, "", "  ")
	if err != nil {
		return nil, err
	}
	out["frontend/dist/themes.json"] = append(tj, '\n')
	big, err := pngBytes(Icon(512))
	if err != nil {
		return nil, err
	}
	out["build/appicon.png"] = big
	ico, err := ICO([]int{16, 24, 32, 48, 64, 128, 256})
	if err != nil {
		return nil, err
	}
	out["build/windows/icon.ico"] = ico
	out["installer/dialog.bmp"] = BMP(InstallerDialog())
	out["installer/banner.bmp"] = BMP(InstallerBanner())
	return out, nil
}

// Write writes the generated files under root.
func Write(root string) error {
	files, err := Files()
	if err != nil {
		return err
	}
	for name, b := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

var (
	indigo = color.NRGBA{0x1e, 0x1b, 0x4b, 0xff} // night brand
	gold   = color.NRGBA{0xf5, 0xb8, 0x3d, 0xff} // star
)

// Icon draws the Najm icon (a gold five-point star on a night-indigo rounded
// square) at size x size pixels, with 4x4 supersampling.
func Icon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	s := float64(size)
	radius := s * 0.22
	star := starPoints(s/2, s*0.53, s*0.36, s*0.155)
	const ss = 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var bgCov, starCov float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := float64(x) + (float64(sx)+0.5)/ss
					py := float64(y) + (float64(sy)+0.5)/ss
					if inRoundRect(px, py, s, radius) {
						bgCov++
						if inPoly(px, py, star) {
							starCov++
						}
					}
				}
			}
			bgCov /= ss * ss
			starCov /= ss * ss
			if bgCov == 0 {
				continue
			}
			// Blend star over background, then apply the square's coverage.
			f := starCov / bgCov
			r := float64(indigo.R)*(1-f) + float64(gold.R)*f
			g := float64(indigo.G)*(1-f) + float64(gold.G)*f
			b := float64(indigo.B)*(1-f) + float64(gold.B)*f
			img.SetNRGBA(x, y, color.NRGBA{uint8(r + .5), uint8(g + .5), uint8(b + .5), uint8(255*bgCov + .5)})
		}
	}
	return img
}

func starPoints(cx, cy, outer, inner float64) [][2]float64 {
	var pts [][2]float64
	for i := 0; i < 10; i++ {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		pts = append(pts, [2]float64{cx + r*math.Cos(a), cy + r*math.Sin(a)})
	}
	return pts
}

func inPoly(x, y float64, pts [][2]float64) bool {
	in := false
	for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
		xi, yi, xj, yj := pts[i][0], pts[i][1], pts[j][0], pts[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			in = !in
		}
	}
	return in
}

func inRoundRect(x, y, s, r float64) bool {
	if x < 0 || y < 0 || x > s || y > s {
		return false
	}
	cx := math.Max(r, math.Min(x, s-r))
	cy := math.Max(r, math.Min(y, s-r))
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

func pngBytes(img image.Image) ([]byte, error) {
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// ICO builds a Windows icon file holding one PNG per size (Vista+ format).
func ICO(sizes []int) ([]byte, error) {
	var imgs [][]byte
	for _, sz := range sizes {
		b, err := pngBytes(Icon(sz))
		if err != nil {
			return nil, err
		}
		imgs = append(imgs, b)
	}
	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, sz := range sizes {
		dim := uint8(sz)
		if sz >= 256 {
			dim = 0
		}
		out.Write([]byte{dim, dim, 0, 0})
		binary.Write(&out, binary.LittleEndian, uint16(1))  // planes
		binary.Write(&out, binary.LittleEndian, uint16(32)) // bit count
		binary.Write(&out, binary.LittleEndian, uint32(len(imgs[i])))
		binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(imgs[i])
	}
	for _, b := range imgs {
		out.Write(b)
	}
	return out.Bytes(), nil
}
