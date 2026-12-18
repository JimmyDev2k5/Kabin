//go:build bundledhost

package buildassets

import _ "embed"

//go:embed bin/kabin-browser-host.exe
var ChromeHost []byte
