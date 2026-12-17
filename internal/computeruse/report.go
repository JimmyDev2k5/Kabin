package computeruse

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Limit the QA journey to the synthetic loopback fixture. There is no
// selector, free-form message, recipient or HTTP request supplied by the model.
var reportCommand = regexp.MustCompile(`(?i)^(báo cáo qa|qa report|tra mã qa|qa lookup) (http://127\.0\.0\.1:[0-9]{4,5}/) (?:lưu|save) ([\pL\pN_-]{1,72}\.txt)$`)

const reportBody = "KB-01 · Lỗi dấu tiếng Việt\nKB-02 · Mất tiêu điểm\nKB-03 · Tên tệp trùng"

type qaBrowser interface {
	QA(context.Context, string, string, string, string) (string, error)
}

func parseReport(q string) (plan, error) {
	m := reportCommand.FindStringSubmatch(q)
	if m == nil {
		return plan{}, ErrHelp
	}
	u, e := url.Parse(m[2])
	if e != nil {
		return plan{}, ErrHelp
	}
	port, e := strconv.Atoi(u.Port())
	if e != nil || port < 1024 || port > 65535 || strconv.Itoa(port) != u.Port() {
		return plan{}, ErrHelp
	}
	return plan{report: true, lookup: strings.EqualFold(m[1], "tra mã qa") || strings.EqualFold(m[1], "qa lookup"), site: m[2], name: m[3]}, nil
}
func (s *Service) qaReport(t *task, p plan) (string, error) {
	b, ok := s.Web.(qaBrowser)
	if !ok {
		return "", ErrHelp
	}
	id := rand.Text()
	var epoch int
	s.mu.Lock()
	epoch = t.epoch
	s.mu.Unlock()
	valid := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return t.epoch == epoch && t.Phase == "running" && t.ctx.Err() == nil
	}
	call := func(ctx context.Context, verb, expected string) error {
		if !valid() {
			return context.Canceled
		}
		v, e := b.QA(ctx, t.ID, id, p.site, verb)
		if e != nil || v != expected {
			return errors.New("Không xác minh được trang QA hoặc kết quả. Không tự thử lại.")
		}
		return ctx.Err()
	}
	if p.lookup {
		e := s.step(t, "Kiểm tra mã đã chọn", func(ctx context.Context) error {
			v, e := s.Device.Inspect()
			if e != nil || strings.Join(strings.Fields(v), " ") != "KB-01 KB-02 KB-03" {
				return errors.New("Chọn đúng ba mã thử KB-01 KB-02 KB-03.")
			}
			return ctx.Err()
		})
		if e != nil {
			return "", e
		}
		// This handoff is intentional. No page has been bound yet.
		s.mu.Lock()
		if t.ctx.Err() == nil {
			s.update(t, "paused", "Mở trang QA rồi bấm Tiếp tục")
		}
		s.mu.Unlock()
	}
	e := s.step(t, "Chrome · Đọc ba mục QA", func(ctx context.Context) error {
		if p.lookup {
			s.mu.Lock()
			epoch = t.epoch
			s.mu.Unlock()
		}
		return call(ctx, "read", reportBody)
	})
	if e != nil {
		return "", e
	}
	f, e := prepare(s.Directory, p.name, false)
	if e != nil {
		return "", e
	}
	defer f.root.Close()
	e = s.step(t, "Lưu và kiểm tra ba mã", func(ctx context.Context) error {
		if !valid() {
			return context.Canceled
		}
		return s.effect(t, ctx, "save", func() error { return f.write(ctx, reportBody) })
	})
	if e != nil {
		return "", e
	}
	msg := "Đã lưu và kiểm tra " + f.path + ". "
	if p.lookup {
		return msg, nil
	}
	e = s.step(t, "Chrome · Soạn bản nháp QA", func(ctx context.Context) error {
		if e := f.verify(reportBody); e != nil {
			return e
		}
		return call(ctx, "draft", reportBody)
	})
	if e != nil {
		return msg, e
	}
	if e = s.approve(t, "Gửi thử một lần tới Nhóm QA · "+p.site+"\n\n"+reportBody); e != nil {
		return msg + "Chưa gửi. ", e
	}
	attempted := false
	e = s.step(t, "Chrome · Gửi thử một lần", func(ctx context.Context) error {
		if !valid() {
			return context.Canceled
		}
		if e := f.verify(reportBody); e != nil {
			return e
		}
		s.mu.Lock()
		allowed := t.allowed
		t.allowed = false
		s.mu.Unlock()
		if !allowed {
			return context.Canceled
		}
		attempted = true
		return call(ctx, "send", "accepted")
	})
	if e != nil {
		if attempted {
			return msg + "Chưa xác minh được việc gửi. ", e
		}
		return msg + "Chưa gửi. ", e
	}
	return msg + "Trang thử nghiệm đã nhận báo cáo QA.", nil
}
