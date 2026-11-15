//go:build wasip1

// The plugin Kite loads: every video link an author pasted on a line of its
// own becomes a player.
package main

import "github.com/extism/go-pdk"

// input is the page Kite hands a build-time transform.
type input struct {
	HTML string `json:"html"`
}

// transform_html rewrites one rendered page.
//
//go:wasmexport transform_html
func transformHTML() int32 {
	var in input
	if err := pdk.InputJSON(&in); err != nil {
		pdk.SetError(err)
		return 1
	}
	out := Player(in.HTML)
	if out == in.HTML {
		// Nothing to say, so the page is kept as it is.
		return 0
	}
	if err := pdk.OutputJSON(map[string]string{"html": out}); err != nil {
		pdk.SetError(err)
		return 1
	}
	return 0
}

func main() {}
