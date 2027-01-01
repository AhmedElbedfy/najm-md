//go:build js && wasm

// Command online is Najm's reading code for the browser: the same
// majarra-core render and sanitize packages the app uses, compiled to
// WebAssembly for the try-it page on the website (docs/online). It is not
// part of the app.
package main

import (
	"errors"
	"syscall/js"

	"github.com/AhmedElbedfy/majarra-core/render"
)

// maxText is smaller than the app's 8 MiB: phones open this page too.
const maxText = 1 << 20

func main() {
	js.Global().Set("najmRender", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return map[string]any{"error": "text"}
		}
		r, err := render.Render([]byte(args[0].String()), &render.Options{MaxSize: maxText})
		if errors.Is(err, render.ErrTooLarge) {
			return map[string]any{"error": "large"}
		}
		if err != nil {
			return map[string]any{"error": "text"}
		}
		return map[string]any{"html": r.HTML}
	}))
	select {}
}
