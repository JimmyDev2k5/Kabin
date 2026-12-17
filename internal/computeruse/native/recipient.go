package native

import (
	"context"
	"errors"
	"kabin/internal/control"
	"unicode"
	"unicode/utf8"
)

var ErrUnconfirmed = errors.New("Chưa xác nhận được thao tác nhập đã kết thúc.")

type Binding struct {
	Ticket  control.Ticket
	Nonce   string
	Index   int
	Release string
}
type Segment struct {
	Binding
	Character rune
}
type Receipt struct {
	Binding
	Handled, Released, Drained bool
}
type Recipient interface {
	Deliver(context.Context, Segment) (Receipt, error)
	Close()
}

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

// One serialized sender calls the private receiver on its owning UI thread.
// Neither a global hook nor a successful OS insertion counts as a receipt.
type pad struct {
	dispatch func(click bool, c rune, expected string) int
	close    func()
	clicked  bool
	text     string
}

func (p *pad) Close() { p.close(); p.dispatch = nil }
func (p *pad) Deliver(ctx context.Context, s Segment) (Receipt, error) {
	click := s.Release == "mouseUp"
	if ctx.Err() != nil || p.dispatch == nil || s.Ticket.ID == "" || s.Nonce == "" || s.Index < 0 ||
		click && (s.Character != 0 || s.Index != 0 || p.clicked || s.Ticket.Actor != "input_click") ||
		!click && (!p.clicked || s.Release != "keyUp" || s.Ticket.Actor != "input_type" || s.Index != utf8.RuneCountInString(p.text) || !unicode.IsPrint(s.Character)) {
		return Receipt{}, ErrRevoked
	}
	expected := p.text
	if !click {
		expected += string(s.Character)
	}
	switch p.dispatch(click, s.Character, expected) {
	case -1:
		return Receipt{}, ErrRevoked
	case 1:
		p.clicked = true
		p.text = expected
		return Receipt{Binding: s.Binding, Handled: true, Released: true, Drained: true}, nil
	default:
		return Receipt{}, ErrUnconfirmed
	}
}
