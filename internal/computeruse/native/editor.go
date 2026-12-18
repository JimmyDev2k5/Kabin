package native

import "errors"

var ErrBlank = errors.New("Mở trang trắng mới trong " + Editor + " rồi bấm Tiếp tục.")
var ErrChanged = errors.New("Tài liệu, nội dung hoặc vị trí nhập đã đổi. Kabin đã dừng nhập.")
