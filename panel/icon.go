package main

import _ "embed"

// The Linux window icon is embedded so the binary stays a single file.
//
//go:embed icon.png
var iconPNG []byte
