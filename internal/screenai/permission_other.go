//go:build !darwin || !cgo

package screenai

func CheckPermission() error { return nil }

func CaptureAllowed() bool { return true }
