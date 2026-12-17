package computeruse

import (
	"context"
	"errors"
	"fmt"
	"kabin/internal/computeruse/native"
	"time"
	"unicode/utf8"
)

// Local and agent-driven commands share the same executor. Once bound, a
// paused task must never reacquire a different document, even another blank.
func (s *Service) editorInput(t *task, text string) (string, error) {
	d, ok := s.Device.(native.DraftDevice)
	if !ok || !native.Printable(text) || !safeText(text, 1024) || privateText.MatchString(text) {
		return "", ErrProposal
	}
	var draft native.Draft
	defer func() {
		if draft != nil {
			draft.Close()
		}
	}()
	err := s.step(t, "Mở "+native.Editor, func(ctx context.Context) error {
		return s.effect(t, ctx, "launch", func() error { return s.Device.Launch("") })
	})
	if err != nil {
		return "", err
	}
	for attempt := 0; attempt < 3; attempt++ {
		err = s.step(t, "Chọn trang trắng trong "+native.Editor, func(ctx context.Context) error {
			return s.effect(t, ctx, "editor_focus", func() error {
				var e error
				draft, e = d.BindBlank(ctx, attempt == 0)
				if e != nil {
					return e
				}
				return draft.Focus(ctx)
			})
		})
		if draft != nil || !errors.Is(err, native.ErrBlank) || attempt == 2 {
			break
		}
		s.mu.Lock()
		if t.ctx.Err() == nil && t.Phase == "running" {
			t.epoch++
			s.update(t, "paused", "Mở trang trắng trong "+native.Editor)
		}
		s.mu.Unlock()
	}
	if err != nil {
		return "", err
	}
	offset := 0
	for offset < len(text) {
		err = s.step(t, "Nhập vào "+native.Editor, func(ctx context.Context) error {
			// Small Unicode segments bound the amount in flight on takeover.
			for offset < len(text) {
				end := offset
				for n := 0; n < 4 && end < len(text); n++ {
					_, size := utf8.DecodeRuneInString(text[end:])
					end += size
				}
				if e := s.effect(t, ctx, "editor_insert", func() error {
					return draft.Insert(ctx, text[:offset], text[offset:end])
				}); e != nil {
					return e
				}
				offset = end
				if offset < len(text) {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(72 * time.Millisecond):
					}
				}
			}
			return nil
		})
		if t.ctx.Err() == nil && s.Gate.Ready() {
			if errors.Is(err, native.ErrRevoked) {
				_ = s.Control(t.ID, "pause", 0, "")
				continue
			}
			if errors.Is(err, context.Canceled) {
				continue
			}
		}
		if err != nil {
			return fmt.Sprintf("Đã xác minh %d ký tự trong %s. ", utf8.RuneCountInString(text[:offset]), native.Editor), err
		}
	}
	return fmt.Sprintf("Đã nhập và kiểm tra %d ký tự trong %s. Kabin chưa lưu tệp.", utf8.RuneCountInString(text), native.Editor), nil
}
