package computeruse

import (
	"context"
	"crypto/rand"
	"errors"
	"kabin/internal/computeruse/native"
	"net/url"
	"regexp"
	"strings"
)

var searchCommand = regexp.MustCompile(`(?i)^(?:điền ô tìm kiếm|fill search) (https://[^ ]+) (?:với|with) (.+)$`)
var searchCompose = regexp.MustCompile(`(?i)^(?:soạn từ khóa cho .+ và điền ô tìm kiếm|compose keywords for .+ and fill search) (https://[^ ]+)$`)

func searchURL(site string) bool {
	u, e := url.Parse(site)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && !strings.ContainsAny(site, "\\\r\n\t#") && len(site) <= 1024
}

type searchBrowser interface {
	SearchField(context.Context, string, string, string, string, string) error
}

// A search box can transmit text on input, even without Enter. Ask once
// before focusing it, then spend independent grants for focus and fill.
func (s *Service) fillSearch(t *task, site, text string, epoch int) error {
	b, ok := s.Web.(searchBrowser)
	if !ok || !searchURL(site) || !safeText(text, 1024) || !native.Printable(text) || privateText.MatchString(text) {
		return ErrHelp
	}
	binding := rand.Text()
	valid := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return t.Phase == "running" && t.epoch == epoch && t.ctx.Err() == nil
	}
	if e := s.step(t, "Chrome · Kiểm tra ô tìm kiếm", func(ctx context.Context) error {
		if !valid() {
			return context.Canceled
		}
		return b.SearchField(ctx, t.ID, binding, site, "inspect", "")
	}); e != nil {
		return e
	}
	if !valid() {
		return context.Canceled
	}
	if e := s.approve(t, "Bấm và điền ô tìm kiếm trên "+site+"\nTrang có thể gửi nội dung ngay khi nhập. Kabin không nhấn Enter.\n\n"+text); e != nil {
		return e
	}
	return s.step(t, "Chrome · Điền và xác minh", func(ctx context.Context) error {
		s.mu.Lock()
		allow := t.allowed
		t.allowed = false
		s.mu.Unlock()
		if !allow || !valid() {
			return context.Canceled
		}
		if e := b.SearchField(ctx, t.ID, binding, site, "focus", ""); e != nil {
			return e
		}
		if !valid() || ctx.Err() != nil {
			return context.Canceled
		}
		if e := b.SearchField(ctx, t.ID, binding, site, "fill", text); e != nil {
			return errors.New("Chưa xác minh được nội dung trên trang. Không tự nhập lại.")
		}
		return ctx.Err()
	})
}
