package computeruse

import (
	"context"
	"crypto/rand"
	"errors"
	"kabin/internal/computeruse/native"
	"kabin/internal/control"
	"time"
)

func (s *Service) input(ctx context.Context, t *task, pad native.Recipient, kind, text string) error {
	cursor := 0
	err := s.inputBatch(ctx, t, pad, kind, text, &cursor)
	for {
		if t.ctx.Err() != nil || !s.Gate.Ready() || (!errors.Is(err, context.Canceled) && !errors.Is(err, native.ErrRevoked)) {
			return err
		}
		if errors.Is(err, native.ErrRevoked) {
			_ = s.Control(t.ID, "pause", 0, "")
		}
		// The original window remains private. Continue at the first character
		// without a receipt. A fresh ticket never covers previously handled input.
		err = s.step(t, "Kiểm tra và tiếp tục nhập", func(next context.Context) error {
			return s.inputBatch(next, t, pad, kind, text, &cursor)
		})
	}
}
func (s *Service) inputBatch(ctx context.Context, t *task, pad native.Recipient, kind, text string, cursor *int) error {
	release := "keyUp"
	chars := []rune(text)
	if kind == "click" && text == "" {
		release = "mouseUp"
		chars = []rune{0}
	} else if kind != "type" || !native.Printable(text) {
		return ErrProposal
	}
	ticket, err := s.Gate.Begin(ctx, control.Ticket{Owner: t.ID, Actor: "input_" + kind, Worker: rand.Text()})
	if err != nil {
		return err
	}
	for i := *cursor; i < len(chars); i++ {
		c := chars[i]
		if i > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(28 * time.Millisecond):
			}
		}
		if ctx.Err() != nil {
			err = ctx.Err()
			break
		}
		b := native.Binding{Ticket: ticket, Index: i, Nonce: rand.Text(), Release: release}
		ack, e := pad.Deliver(ctx, native.Segment{Binding: b, Character: c})
		if errors.Is(e, native.ErrRevoked) {
			err = e
			break
		}
		if e != nil || ack.Binding != b || !ack.Handled || !ack.Released || !ack.Drained {
			return native.ErrUnconfirmed
		}
		*cursor = i + 1
	}
	if e := s.Gate.Complete(ticket); e != nil {
		return e
	}
	return err
}

func (s *Service) trialInput(t *task, text string) (string, error) {
	var target native.Recipient
	defer func() {
		if target != nil {
			target.Close()
		}
	}()
	err := s.step(t, "Chọn vùng nhập thử", func(ctx context.Context) error {
		var e error
		target, e = s.Recipient()
		if e != nil {
			return e
		}
		return s.input(ctx, t, target, "click", "")
	})
	if err != nil {
		return "", err
	}
	err = s.step(t, "Nhập bản nháp thử", func(ctx context.Context) error {
		return s.input(ctx, t, target, "type", text)
	})
	if err != nil {
		return "", err
	}
	err = s.step(t, "Đã kiểm tra bản nháp", func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(800 * time.Millisecond):
			return nil
		}
	})
	return "Đã nhập và kiểm tra bản nháp thử. " + text, err
}
