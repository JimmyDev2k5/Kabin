//go:build bundledhost

package main

import _ "embed"

//go:embed build/bin/kabin-browser-host.exe
var bundledChromeHost []byte
