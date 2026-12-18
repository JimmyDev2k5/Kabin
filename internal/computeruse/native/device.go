package native

import (
	"errors"
	"kabin/internal/uicontrol"
)

const (
	Idle = iota
	Takeover
	Pause
	Resume
	Stop
	Lost
)

var ErrRevoked = errors.New("Kabin đã ngừng điều khiển khi bạn tiếp quản.")
var ErrUnavailable = errors.New("Không thể giám sát thao tác. Kiểm tra quyền hệ thống và phiên desktop đang hoạt động.")

// CursorPhase is independent of localized status text and contains no UI data.
// Keep these values in sync with the AppKit cursor renderer.
type CursorPhase int

const (
	CursorHidden CursorPhase = iota
	CursorThink
	CursorOpen
	CursorRead
	CursorFill
	CursorClick
	CursorVerify
	CursorPaused
)

type Panel interface {
	Event() int
	Update(CursorPhase)
	Close()
}
type Device interface {
	Open(string) (Panel, error)
}
type System struct{}

type Control = uicontrol.Control
