//go:build !darwin || !cgo

package screenai

func Panel(string) bool { return false }

func HideCapturePanel() bool { return false }
func RestoreCapturePanel()   {}
