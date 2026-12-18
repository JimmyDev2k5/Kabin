//go:build bundledhost

package buildassets

import _ "embed"

// A signed app executable is tied to its bundle's Info.plist. Install the
// separately signed relay, never a copy of Contents/MacOS/kabin.
//
//go:embed bin/kabin-browser-host
var ChromeHost []byte
