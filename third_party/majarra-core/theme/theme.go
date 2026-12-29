// Package theme holds the six shared looks for Najm and Majarra, each in a
// light and a dark version, as CSS custom properties. Both apps serve the
// same CSS, so they look like one family. App icons never change with the
// theme.
package theme

import (
	"fmt"
	"sort"
	"strings"
)

// Mode is light or dark.
type Mode string

const (
	Light Mode = "light"
	Dark  Mode = "dark"
)

// Tokens are the colors of one theme in one mode. Every field is a #rrggbb color.
type Tokens struct {
	Bg      string // page background
	Panel   string // cards, editor, dialogs
	Side    string // sidebar, table headers
	Ink     string // main text
	Muted   string // secondary text
	Line    string // borders (decorative, not checked for contrast)
	Accent  string // links, focus ring, primary buttons
	OnAcc   string // text on an Accent button
	Code    string // code block background
	BrandBg string // top bar
	Good    string // success text
	Bad     string // error text

	BrandInk string // text on the top bar
	Ctl      string // edge of a box you type in, a checkbox or a button
	Dot      string // the "not saved" dot, on the top bar
	Hl       string // the line the cursor is on
	Sel      string // the selected file in a list
	SelInk   string // text on Sel
	Star     string // gold, for the logo and a favorite's star
}

// Theme is one named look.
type Theme struct {
	ID        string
	Name      string
	Feel      string
	UIFont    string // CSS font-family list
	HeadFont  string // CSS font-family list for headings
	Radius    string // corner radius
	Light     Tokens
	Dark      Tokens
	IsDefault bool
}

// Default is the theme used when none is chosen.
const Default = "plain"

// All lists the themes in the order shown in Settings.
var All = []Theme{
	{ID: "plain", Name: "Plain", Feel: "White or black, nothing else", IsDefault: true,
		UIFont: `"Segoe UI Variable Text", "Segoe UI", "Noto Sans Arabic", system-ui, sans-serif`, HeadFont: `"Segoe UI Variable Text", "Segoe UI", "Noto Sans Arabic", system-ui, sans-serif`, Radius: "8px",
		Light: Tokens{"#ffffff", "#ffffff", "#f7f7f7", "#141414", "#5a5a5a", "#e3e3e3", "#141414", "#ffffff", "#f3f3f3", "#ffffff", "#1c6b36", "#b3261e", "#141414", "#868686", "#946000", "#f4f4f4", "#e6e6e6", "#141414", "#f5b83d"},
		Dark:  Tokens{"#000000", "#121212", "#0a0a0a", "#f1f1f1", "#a8a8a8", "#2a2a2a", "#f1f1f1", "#000000", "#161616", "#000000", "#7fd79a", "#ff8a80", "#f1f1f1", "#767676", "#f5b83d", "#131313", "#242424", "#ffffff", "#f5b83d"}},
	{ID: "night", Name: "Night", Feel: "Indigo with a gold star",
		UIFont: `Inter, "Noto Sans Arabic", system-ui, sans-serif`, HeadFont: `Inter, "Noto Sans Arabic", system-ui, sans-serif`, Radius: "10px",
		Light: Tokens{"#f6f5fc", "#ffffff", "#ecebf8", "#1b1840", "#56537f", "#dad7ef", "#8a5200", "#ffffff", "#efeefa", "#1e1b4b", "#15803d", "#b91c1c", "#ffffff", "#8380a5", "#f5b83d", "#ede8e8", "#dcd3d0", "#1b1840", "#f5b83d"},
		Dark:  Tokens{"#0f0d2b", "#17153d", "#121033", "#ecebff", "#a9a6d8", "#2b2862", "#f5b83d", "#1e1b4b", "#1d1a4c", "#0a0920", "#4ade80", "#f87171", "#ffffff", "#67649b", "#f5b83d", "#211b2c", "#362b35", "#ecebff", "#f5b83d"}},
	{ID: "leaf", Name: "Leaf", Feel: "Greens, serif headings",
		UIFont: `Inter, "Noto Sans Arabic", system-ui, sans-serif`, HeadFont: `"Source Serif 4", "Noto Naskh Arabic", Georgia, serif`, Radius: "8px",
		Light: Tokens{"#f7f6ef", "#fcfbf6", "#ebeee2", "#1b2a1f", "#4e6153", "#d7ddcc", "#15803d", "#ffffff", "#eef1e6", "#14532d", "#15803d", "#b91c1c", "#ffffff", "#788779", "#f5b83d", "#e5ede1", "#c9dcc8", "#1b2a1f", "#f5b83d"},
		Dark:  Tokens{"#0f1a13", "#152319", "#101c14", "#e8f1ea", "#a0b8a6", "#25392c", "#4ade80", "#0f1a13", "#1a2b20", "#0a140e", "#4ade80", "#f87171", "#ffffff", "#5e7364", "#f5b83d", "#142a1c", "#193b25", "#e8f1ea", "#f5b83d"}},
	{ID: "bloom", Name: "Bloom", Feel: "Berry pink and leaf green, rounded",
		UIFont: `Nunito, "Noto Sans Arabic", system-ui, sans-serif`, HeadFont: `Nunito, "Noto Sans Arabic", system-ui, sans-serif`, Radius: "14px",
		Light: Tokens{"#fdf5f9", "#ffffff", "#f9e8f0", "#3b1028", "#74445d", "#efd2df", "#be185d", "#ffffff", "#fbeef4", "#831843", "#15803d", "#b91c1c", "#ffffff", "#a2798d", "#f5b83d", "#f8e3ed", "#f0c7d8", "#3b1028", "#f5b83d"},
		Dark:  Tokens{"#1f0d17", "#2a1220", "#230f1b", "#fde8f1", "#dba9c1", "#46213b", "#f472b6", "#2a1220", "#36182a", "#14070e", "#4ade80", "#fca5a5", "#ffffff", "#885d76", "#f5b83d", "#301524", "#441f34", "#fde8f1", "#f5b83d"}},
	{ID: "sprout", Name: "Sprout", Feel: "Earthy amber and young green",
		UIFont: `Inter, "Noto Sans Arabic", system-ui, sans-serif`, HeadFont: `Inter, "Noto Sans Arabic", system-ui, sans-serif`, Radius: "10px",
		Light: Tokens{"#fbf7ef", "#fffdf8", "#f2ebdb", "#2e2210", "#6a583a", "#e6d9bf", "#4d7c0f", "#ffffff", "#f5eedf", "#78350f", "#4d7c0f", "#b91c1c", "#ffffff", "#928165", "#f5b83d", "#ededdd", "#d8d9ba", "#2e2210", "#f5b83d"},
		Dark:  Tokens{"#1a140b", "#231b10", "#1d160c", "#f7efe0", "#ccb791", "#3d301b", "#f59e0b", "#1a140b", "#2c2214", "#100c06", "#a3e635", "#f87171", "#ffffff", "#79694d", "#f5b83d", "#2c1f0b", "#402c0c", "#f7efe0", "#f5b83d"}},
	{ID: "ocean", Name: "Ocean", Feel: "Deep blues, smooth curves",
		UIFont: `Inter, "Noto Sans Arabic", system-ui, sans-serif`, HeadFont: `Inter, "Noto Sans Arabic", system-ui, sans-serif`, Radius: "12px",
		Light: Tokens{"#f2f8fb", "#ffffff", "#e3eef5", "#0b2536", "#45606f", "#cde0eb", "#0369a1", "#ffffff", "#e8f2f8", "#0c4a6e", "#047857", "#b91c1c", "#ffffff", "#6f8895", "#f5b83d", "#dfedf4", "#bfd9e8", "#0b2536", "#f5b83d"},
		Dark:  Tokens{"#071a26", "#0c2534", "#08202d", "#e3f2fb", "#97bacf", "#18394c", "#38bdf8", "#071a26", "#0f2e40", "#041019", "#34d399", "#f87171", "#ffffff", "#527488", "#f5b83d", "#0b2737", "#10394d", "#e3f2fb", "#f5b83d"}},
}

// Get returns a theme by ID, or the default theme if the ID is unknown.
func Get(id string) Theme {
	for _, t := range All {
		if t.ID == id {
			return t
		}
	}
	for _, t := range All {
		if t.IsDefault {
			return t
		}
	}
	return All[0]
}

func (t Tokens) vars() []string {
	m := map[string]string{"bg": t.Bg, "panel": t.Panel, "side": t.Side, "ink": t.Ink, "muted": t.Muted, "line": t.Line,
		"accent": t.Accent, "onacc": t.OnAcc, "code": t.Code, "brandbg": t.BrandBg, "good": t.Good, "bad": t.Bad,
		"brandink": t.BrandInk, "ctl": t.Ctl, "dot": t.Dot, "hl": t.Hl, "sel": t.Sel, "selink": t.SelInk, "star": t.Star}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, fmt.Sprintf("--mj-%s:%s", k, m[k]))
	}
	return out
}

// CSS returns a stylesheet that sets --mj-* custom properties for every
// theme and mode. Put data-mj-theme="<id>" and data-mj-mode="light|dark|auto"
// on <html>. With "auto" (or no mode) the OS setting decides. With no theme
// attribute the default theme is used.
func CSS() string {
	var b strings.Builder
	b.WriteString("/* Generated by majarra-core/theme. Do not edit by hand. */\n")
	block := func(sel string, t Theme, tk Tokens, scheme Mode) {
		fmt.Fprintf(&b, "%s{color-scheme:%s;%s;--mj-ui-font:%s;--mj-head-font:%s;--mj-radius:%s}\n",
			sel, scheme, strings.Join(tk.vars(), ";"), t.UIFont, t.HeadFont, t.Radius)
	}
	for _, t := range All {
		sel := fmt.Sprintf(`:root[data-mj-theme="%s"]`, t.ID)
		if t.IsDefault {
			sel = ":root:not([data-mj-theme])," + sel
		}
		block(sel, t, t.Light, Light) // light is the base
		darkSel := joinSel(sel, `[data-mj-mode="dark"]`)
		block(darkSel, t, t.Dark, Dark)
		fmt.Fprintf(&b, "@media (prefers-color-scheme: dark){")
		block(joinSel(sel, `:not([data-mj-mode="light"])`), t, t.Dark, Dark)
		b.WriteString("}\n")
	}
	return b.String()
}

// joinSel adds suffix to each comma-separated selector.
func joinSel(sel, suffix string) string {
	parts := strings.Split(sel, ",")
	for i, p := range parts {
		parts[i] = p + suffix
	}
	return strings.Join(parts, ",")
}
