//go:build !bundledhost

package main

// Plain Go tests and development builds have no generated host dependency.
var bundledChromeHost []byte
