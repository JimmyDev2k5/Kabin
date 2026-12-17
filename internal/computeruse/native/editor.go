package native

import (
	"context"
	"errors"
)

// Draft is bound once to the same editor window and control. A successful
// Insert means the provider returned and the complete value was read back.
// No attribute or text read from another document crosses this boundary.
type Draft interface {
	Focus(context.Context) error
	Insert(ctx context.Context, before, chunk string) error
	Close()
}
type DraftDevice interface {
	BindBlank(ctx context.Context, allowNew bool) (Draft, error)
}

var ErrBlank = errors.New("Mở trang trắng mới trong " + Editor + " rồi bấm Tiếp tục.")
var ErrChanged = errors.New("Tài liệu, nội dung hoặc vị trí nhập đã đổi. Kabin đã dừng nhập.")
