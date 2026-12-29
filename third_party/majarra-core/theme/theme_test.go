package theme

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func lum(hex string) float64 {
	v, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	ch := func(c uint64) float64 {
		s := float64(c) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(v>>16&255) + 0.7152*ch(v>>8&255) + 0.0722*ch(v&255)
}

func contrast(a, b string) float64 {
	x, y := lum(a), lum(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// WCAG 2.1 AA: 4.5:1 for normal text, 3:1 for large text and UI parts.
func TestContrast(t *testing.T) {
	type pair struct {
		name   string
		fg, bg string
		min    float64
	}
	for _, th := range All {
		for mode, tk := range map[Mode]Tokens{Light: th.Light, Dark: th.Dark} {
			pairs := []pair{
				{"text on page", tk.Ink, tk.Bg, 4.5}, {"text on panel", tk.Ink, tk.Panel, 4.5}, {"text on sidebar", tk.Ink, tk.Side, 4.5},
				{"text on code", tk.Ink, tk.Code, 4.5}, {"muted on page", tk.Muted, tk.Bg, 4.5}, {"muted on panel", tk.Muted, tk.Panel, 4.5},
				{"muted on sidebar", tk.Muted, tk.Side, 4.5}, {"link on page", tk.Accent, tk.Bg, 4.5}, {"link on panel", tk.Accent, tk.Panel, 4.5},
				{"button text", tk.OnAcc, tk.Accent, 4.5}, {"focus ring on page", tk.Accent, tk.Bg, 3}, {"top bar text", tk.BrandInk, tk.BrandBg, 4.5},
				{"success text", tk.Good, tk.Panel, 4.5}, {"error text", tk.Bad, tk.Panel, 4.5},
				{"selected file", tk.SelInk, tk.Sel, 4.5}, {"text on the cursor's line", tk.Ink, tk.Hl, 4.5}, {"muted on the cursor's line", tk.Muted, tk.Hl, 4.5},
				{"edge on page", tk.Ctl, tk.Bg, 3}, {"edge on panel", tk.Ctl, tk.Panel, 3}, {"edge on sidebar", tk.Ctl, tk.Side, 3},
				{"unsaved dot", tk.Dot, tk.BrandBg, 3},
			}
			for _, p := range pairs {
				if c := contrast(p.fg, p.bg); c < p.min {
					t.Errorf("%s/%s %s: %.2f:1, need %.1f:1 (%s on %s)", th.ID, mode, p.name, c, p.min, p.fg, p.bg)
				}
			}
		}
	}
}

var reHex = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func TestTokensAndCSS(t *testing.T) {
	if len(All) != 6 || Default != "plain" || Get("nope").ID != Default || Get("ocean").Name != "Ocean" {
		t.Fatal("theme list wrong")
	}
	for _, th := range All {
		for _, tk := range []Tokens{th.Light, th.Dark} {
			for _, v := range []string{tk.Bg, tk.Panel, tk.Side, tk.Ink, tk.Muted, tk.Line, tk.Accent, tk.OnAcc, tk.Code, tk.BrandBg, tk.Good, tk.Bad, tk.BrandInk, tk.Ctl, tk.Dot, tk.Hl, tk.Sel, tk.SelInk, tk.Star} {
				if !reHex.MatchString(v) {
					t.Errorf("%s: bad color %q", th.ID, v)
				}
			}
		}
	}
	css := CSS()
	for _, want := range []string{`:root:not([data-mj-theme]),:root[data-mj-theme="plain"]{color-scheme:light`, `data-mj-theme="night"`, `--mj-ctl:#868686`, `[data-mj-mode="dark"]{color-scheme:dark`,
		`@media (prefers-color-scheme: dark)`, `--mj-accent:#f5b83d`, `data-mj-theme="ocean"`, `--mj-head-font:"Source Serif 4"`} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS missing %s", want)
		}
	}
	if strings.Contains(css, "url(") || strings.Contains(css, "@import") || strings.Contains(css, "expression(") {
		t.Error("CSS must not load anything")
	}
}
