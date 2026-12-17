package native

import "errors"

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

type Panel interface {
	Event() int
	Update(label string, paused bool)
	Close()
}
type Device interface {
	Open(string) (Panel, error)
	Launch(string) error
	Inspect() (string, error)
}
type DocumentReader interface {
	InspectDocument() (string, error)
}
type System struct{}
