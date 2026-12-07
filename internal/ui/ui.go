// Package ui embeds the graphical console (HTML/CSS/JS) served on 127.0.0.1.
package ui

import "embed"

// Files contains the static console.
//
//go:embed static
var Files embed.FS
