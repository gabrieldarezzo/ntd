// Package assets embeds the static frontend files into the binary.
package assets

import "embed"

//go:embed static
var StaticFS embed.FS
