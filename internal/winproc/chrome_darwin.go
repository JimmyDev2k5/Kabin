package winproc

// Chrome handles tab focus through chrome.windows.update on macOS.
// Only Windows needs a foreground activation grant from the native host.
func ChromeAncestorPID() uint32    { return 0 }
func AllowChromeForeground(uint32) {}
