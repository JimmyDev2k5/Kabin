//go:build bundledhost

package main

import _ "embed"

// A signed app executable is tied to its bundle's Info.plist. Install the
// separately signed relay, never a copy of Contents/MacOS/kabin.
//
//go:embed build/bin/kabin-browser-host
var bundledChromeHost []byte
