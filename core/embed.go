package core

import _ "embed"

// ChainScript is the shared Clash Verge script block embedded into both
// ChainPanel and the Clash Verge Rev sidebar edition.
//
//go:embed chain.js
var ChainScript string
