// Command genassets writes Najm's generated assets: the theme CSS from
// majarra-core and the installer's pictures, drawn around the logo in
// build/appicon.png. The logo and the icons themselves are finished files,
// not generated ones. Run from the repo root:
//
//	go run ./internal/tools/genassets
//
// It uses the standard library only. A test (assets_test.go at the repo
// root's internal/tools/genassets) checks the committed files are current.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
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

// Files returns every generated file, by path, with its content. root is the
// repo root: the logo is read from there.
func Files(root string) (map[string][]byte, error) {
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
	if out["frontend/dist/licenses.txt"], err = Licenses(root); err != nil {
		return nil, err
	}
	logo, err := Logo(root)
	if err != nil {
		return nil, err
	}
	out["installer/dialog.bmp"] = BMP(InstallerDialog(logo))
	out["installer/banner.bmp"] = BMP(InstallerBanner(logo))
	return out, nil
}

// Logo reads the app's logo, 512 x 512 with clear corners.
func Logo(root string) (image.Image, error) {
	f, err := os.Open(filepath.Join(root, "build", "appicon.png"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

// Write writes the generated files under root.
func Write(root string) error {
	files, err := Files(root)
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
