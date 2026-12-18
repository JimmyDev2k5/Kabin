//go:build !bundledhost

package buildassets

// Plain Go tests and development builds have no generated host dependency.
var ChromeHost []byte
