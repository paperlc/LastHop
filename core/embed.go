package core

import _ "embed"

// ChainScript is the shared Clash Verge script block embedded into both
// LastHop Panel and the Clash Verge Rev sidebar edition.
//
//go:embed chain.js
var ChainScript string
