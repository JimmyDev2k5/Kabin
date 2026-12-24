package screenai

import "sync"

var keyMu sync.Mutex
var current string

func Register(shortcut string, notify func()) bool {
	keyMu.Lock()
	defer keyMu.Unlock()
	if current == shortcut && current != "" {
		return true
	}
	if len(shortcut) != 2 || shortcut[1] < 'A' || shortcut[1] > 'Z' {
		return false
	}
	flags := int(shortcut[0] - 'A')
	if flags < 1 || flags > 15 || flags&13 == 0 {
		return false
	}
	if !registerKey(shortcut[1], flags, notify) {
		return false
	}
	current = shortcut
	return true
}
