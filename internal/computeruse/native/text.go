package native

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

var ErrUnconfirmed = errors.New("Chưa xác nhận được thao tác nhập đã kết thúc.")

func Printable(text string) bool {
	if !utf8.ValidString(text) || text == "" || utf8.RuneCountInString(text) > 256 {
		return false
	}
	for _, c := range text {
		if !unicode.IsPrint(c) {
			return false
		}
	}
	return true
}
