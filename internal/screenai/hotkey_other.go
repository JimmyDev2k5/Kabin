//go:build (!darwin && !windows) || (darwin && !cgo)

package screenai

func registerKey(byte, int, func()) bool { return false }
