package computeruse

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"kabin/internal/computeruse/native"
	"kabin/internal/store"
)

const maxDecisions = 30

var ErrProposal = errors.New("Agent đề xuất bước không hợp lệ hoặc vượt phạm vi yêu cầu.")

type Observation struct {
	Revision  string   `json:"revision"`
	Allowed   []string `json:"allowed"`
	Verified  []string `json:"verified"`
	Target    string   `json:"target,omitempty"`
	Source    string   `json:"source,omitempty"`
	Selection string   `json:"untrustedSelection,omitempty"`
	Draft     string   `json:"draft,omitempty"`
	File      string   `json:"file,omitempty"`
}
type Proposal struct {
	Revision string `json:"revision"`
	Kind     string `json:"kind"`
	Text     string `json:"text,omitempty"`
}
type NextStep func(context.Context, Request, Observation) (Proposal, error)
type scope struct {
	search, editor                               bool
	document                                     bool
	site, name                                   string
	read, compose, count, launch, replace, input bool
}
type progress struct {
	filled                                                 bool
	read, composed, counted, saved, opened, focused, typed bool
	selection, draft, result                               string
	facts                                                  []string
}

var sitePattern = regexp.MustCompile(`https?://[^\s<>"']+`)
var namePattern = regexp.MustCompile(`(?i)[\pL\pN_-]+\.txt\b`)
var negation = regexp.MustCompile(`(?i)(?:đừng |không |do not |don't |never )(?:mở|ghi|lưu|gõ|đọc|launch|open|save|read|type|replace)`)
var privateText = regexp.MustCompile(`(?i)(?:\b(?:otp|pin|passcode|password|verification code|secret key|security code|one.time code|api[ _-]?key)\b|mật khẩu|mã xác (?:nhận|minh)|mã bảo mật|-----BEGIN [A-Z ]*PRIVATE KEY|(?:\d[ -]?){13,19})`)
var protected = regexp.MustCompile(`(?i)\b(password|otp|send|delete|pay|terminal|powershell|cmd|shell|captcha|upload|admin|sudo|run script)\b|mật khẩu|thanh toán|chuyển tiền|đăng nhập|gửi |xóa |xoá |tải lên|chạy lệnh`)

// The model may choose amongst capabilities granted by Chat. It cannot provide
// a URL, path, coordinates, process ID, shortcut or approval.
func scopeFor(r Request, p plan) (scope, error) {
	if p.selection || p.open {
		return scope{document: p.document, site: p.site, name: p.name, read: p.selection, compose: p.summarize, count: p.count, launch: p.open, replace: p.replace}, nil
	}
	q := strings.TrimSpace(r.Prompt)
	if !r.Explicit || q == "" || negation.MatchString(q) || protected.MatchString(q) || strings.ContainsAny(q, "\x00\r\n") || store.RedactSecrets(q) != q {
		return scope{}, ErrHelp
	}
	if privateText.MatchString(q) {
		return scope{}, ErrHelp
	}
	editor := editorCompose.FindStringSubmatch(q)
	if editor != nil {
		if !strings.EqualFold(editor[1], native.Editor) {
			return scope{}, ErrHelp
		}
	} else if typeInput.MatchString(q) || editorInput.MatchString(q) {
		return scope{}, ErrHelp
	}
	if match := searchCompose.FindStringSubmatch(q); match != nil {
		if !searchURL(match[1]) || len(sitePattern.FindAllString(q, -1)) != 1 {
			return scope{}, ErrHelp
		}
		return scope{site: match[1], compose: true, search: true}, nil
	}
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(strings.ToLower(q), w) {
				return true
			}
		}
		return false
	}
	var c scope
	urls := sitePattern.FindAllString(q, -1)
	if len(urls) > 1 {
		return c, ErrHelp
	}
	if len(urls) == 1 {
		u, e := url.Parse(urls[0])
		if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return c, ErrHelp
		}
		c.site = u.String()
		q = strings.Replace(q, urls[0], " ", 1)
	}
	names := namePattern.FindAllString(q, -1)
	if len(names) > 1 || strings.ContainsAny(q, "/\\") {
		return c, ErrHelp
	}
	if len(names) == 1 {
		if !has("lưu ", "save ", "ghi đè ", "replace ") || len(names[0]) > 80 {
			return c, ErrHelp
		}
		c.name = names[0]
		q = strings.Replace(q, c.name, " ", 1)
		c.replace = has("ghi đè ", "replace ")
	}
	c.read = has("vùng chọn", "đang chọn", "bôi đen", "selection", "selected text")
	c.document = has("tài liệu đang mở trong "+strings.ToLower(native.Editor), "open document in "+strings.ToLower(native.Editor))
	if !c.document && has("tài liệu đang mở", "open document") {
		return scope{}, ErrHelp
	}
	if c.document {
		if c.read || c.site != "" || has("không đọc", "do not read", "đừng đọc") {
			return scope{}, ErrHelp
		}
		c.read = true
		// The requested source already exists. The words "mở trong" here
		// identify the source, they do not authorize an application launch.
		q = strings.ReplaceAll(strings.ToLower(q), "tài liệu đang mở trong "+strings.ToLower(native.Editor), " ")
		q = strings.ReplaceAll(q, "open document in "+strings.ToLower(native.Editor), " ")
	}
	c.input = has("bản nháp thử", "test draft", "gõ bản nháp", "type a draft")
	c.launch = has("mở "+strings.ToLower(native.Editor), "mở trong "+strings.ToLower(native.Editor), "open "+strings.ToLower(native.Editor), "open in "+strings.ToLower(native.Editor), "launch "+strings.ToLower(native.Editor))
	c.compose = has("gõ bản nháp", "soạn ", "viết ", "summarize ", "tóm tắt ", "dịch ", "translate ", "write ", "draft ")
	c.count = has("đếm từ", "count words")
	if editor != nil {
		if c.name != "" || c.launch || c.count || c.input || c.document || c.read && c.site == "" {
			return scope{}, ErrHelp
		}
		c.editor = true
		c.compose = true
	}
	if c.document && !c.compose || c.read && has("không đọc", "do not read", "đừng đọc") {
		return scope{}, ErrHelp
	}
	if c.read && !c.document && c.site == "" && !has(strings.ToLower(native.Editor)) || c.site != "" && !c.read || c.count && !c.read || c.name != "" && !c.read && !c.compose || c.input && (!c.compose || c.replace) || !c.read && !c.compose && !c.launch {
		return c, ErrHelp
	}
	return c, nil
}

func (c scope) observe(p progress) Observation {
	o := Observation{Revision: rand.Text(), Verified: append([]string(nil), p.facts...), File: c.name, Selection: p.selection, Draft: p.draft}
	if c.read {
		o.Source = native.Editor
		if c.document {
			o.Source += " (focused document)"
		}
		if c.site != "" {
			o.Source = c.site
		}
	}
	add := func(kind string) { o.Allowed = append(o.Allowed, kind) }
	if c.read && !p.read {
		if c.document {
			add("read_document")
		} else {
			add("read_selection")
		}
	} else {
		if c.count && !p.counted {
			add("count")
		}
		if c.compose && !p.composed {
			add("compose")
		}
		if c.editor {
			o.Target = native.Editor + " (blank document)"
			if p.composed && !p.typed {
				add("write_editor")
			}
		}
		if c.search && p.composed && !p.filled {
			add("fill_search")
		}
		if c.name != "" && !p.saved && (!c.compose || p.composed) && (!c.input || p.typed) {
			add("save")
		}
		if c.input && !p.focused {
			add("click")
		}
		if c.input && p.focused && p.composed && !p.typed {
			add("type")
		}
	}
	if c.launch && !p.opened && (c.name == "" || p.saved) && (!c.read || p.read) && (!c.input || p.typed) {
		add("open")
	}
	if len(o.Allowed) == 0 {
		add("done")
	}
	add("handoff")
	return o
}
func (o Observation) validate(a Proposal) error {
	if o.Revision != a.Revision || a.Revision == "" || a.Kind != "compose" && a.Text != "" {
		return ErrProposal
	}
	if a.Kind == "compose" && !safeText(a.Text, 12000) {
		return ErrProposal
	}
	for _, k := range o.Allowed {
		if k == a.Kind {
			return nil
		}
	}
	return ErrProposal
}
func safeText(s string, max int) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" && len(s) <= max && !strings.ContainsRune(s, 0) && store.RedactSecrets(s) == s
}
func (p progress) report() string {
	text := p.result
	if p.composed && !p.saved && !p.typed {
		text += p.draft
	}
	return strings.TrimSpace(text)
}

func (s *Service) autonomous(t *task, r Request, initial plan, cap scope) (string, error) {
	state := progress{draft: initial.text}
	stateEpoch := 0
	var file *output
	var pad native.Recipient
	defer func() {
		if file != nil {
			file.root.Close()
		}
		if pad != nil {
			pad.Close()
		}
	}()
	for n := 0; n < maxDecisions; n++ {
		var a Proposal
		var epoch int
		err := s.step(t, "ACP · Chọn bước tiếp theo", func(ctx context.Context) error {
			s.mu.Lock()
			epoch = t.epoch
			s.mu.Unlock()
			if epoch != stateEpoch {
				if cap.input && state.focused && !state.saved && !state.opened && !cap.read {
					stateEpoch = epoch
				} else {
					if state.saved || state.opened || state.typed || state.filled {
						return errors.New("Đã tiếp quản sau một thao tác. Không tự thực hiện lại.")
					}
					state = progress{draft: initial.text}
					stateEpoch = epoch
				}
			}
			o := cap.observe(state)
			// Keep raw selections out of subsequent requests once transformed.
			if state.composed || !cap.compose {
				o.Selection = ""
			}
			if !cap.compose || state.saved || state.typed || state.filled {
				o.Draft = ""
			}
			attempt, cancel := context.WithTimeout(ctx, 60*time.Second)
			defer cancel()
			decision, e := t.planner(attempt, r, o)
			if attempt.Err() != nil {
				return attempt.Err()
			}
			if e != nil {
				return e
			}
			if e = o.validate(decision); e != nil {
				return e
			}
			a = decision
			return nil
		})
		if err != nil {
			if errors.Is(err, context.Canceled) && t.ctx.Err() == nil {
				continue
			}
			return state.report(), err
		}
		s.mu.Lock()
		current := t.epoch == epoch && t.Phase == "running"
		s.mu.Unlock()
		if t.ctx.Err() != nil {
			return state.report(), t.ctx.Err()
		}
		if !current {
			continue
		}
		if a.Kind == "handoff" {
			return state.report(), errors.New("Bước tiếp theo cần thao tác thủ công.")
		}
		if a.Kind == "done" {
			return state.report(), nil
		}
		if a.Kind == "write_editor" {
			// The complete draft is already bound. No model output can
			// change the target, append keystrokes or select another file.
			return s.editorInput(t, state.draft)
		}
		if a.Kind == "fill_search" {
			if e := s.fillSearch(t, cap.site, state.draft, epoch); e != nil {
				return state.report(), e
			}
			state.filled = true
			state.facts = append(state.facts, a.Kind)
			state.result += "Đã kiểm tra nội dung ô tìm kiếm. Kabin không nhấn Enter. "
			continue
		}
		if a.Kind == "save" {
			if file != nil {
				file.root.Close()
			}
			file, err = prepare(s.Directory, cap.name, cap.replace)
			if err != nil {
				return state.report(), err
			}
			if cap.replace {
				if err = s.approve(t, "Ghi đè "+file.path+"\n\n"+state.draft); err != nil {
					return state.report(), err
				}
			}
		}
		label := map[string]string{"read_selection": "Đọc vùng chọn", "read_document": "Đọc tài liệu đang mở", "count": "Đếm từ", "compose": "Soạn văn bản", "save": "Lưu và kiểm tra", "open": "Mở " + native.Editor, "click": "Chọn vùng nhập thử", "type": "Nhập văn bản thử"}[a.Kind]
		issued := false
		err = s.step(t, label, func(ctx context.Context) error {
			s.mu.Lock()
			valid := epoch == t.epoch && t.Phase == "running"
			s.mu.Unlock()
			if !valid || ctx.Err() != nil {
				return native.ErrRevoked
			}
			switch a.Kind {
			case "read_selection", "read_document":
				var v string
				var e error
				if cap.document {
					reader, ok := s.Device.(native.DocumentReader)
					if !ok {
						return native.ErrUnavailable
					}
					v, e = reader.InspectDocument()
				} else if cap.site != "" {
					v, e = s.Web.ReadSelection(ctx, t.ID, cap.site)
				} else {
					v, e = s.Device.Inspect()
				}
				if e != nil {
					return e
				}
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if !safeText(v, 16384) || privateText.MatchString(v) {
					return ErrProposal
				}
				state.selection = v
				state.read = true
				if !cap.compose {
					state.draft = v
				}
			case "count":
				state.result += fmt.Sprintf("Vùng chọn có %d từ và %d ký tự. ", len(strings.Fields(state.selection)), len([]rune(state.selection)))
				state.counted = true
			case "compose":
				if (cap.input || cap.search || cap.editor) && (!native.Printable(a.Text) || privateText.MatchString(a.Text)) {
					return ErrProposal
				}
				state.draft = a.Text
				state.composed = true
			case "save":
				if !safeText(state.draft, 16384) {
					return ErrProposal
				}
				issued = true
				e := s.effect(t, ctx, "save", func() error {
					if cap.replace {
						s.mu.Lock()
						allow := t.allowed
						t.allowed = false
						s.mu.Unlock()
						if !allow {
							return context.Canceled
						}
					}
					return file.write(ctx, state.draft)
				})
				if e != nil {
					return e
				}
				state.saved = true
				state.result += "Đã lưu và kiểm tra " + file.path + ". "
			case "open":
				path := ""
				if file != nil {
					if e := file.verify(state.draft); e != nil {
						return e
					}
					path = file.path
				}
				issued = true
				e := s.effect(t, ctx, "launch", func() error { return s.Device.Launch(path) })
				if e != nil {
					return e
				}
				state.opened = true
				state.result += "Đã mở " + native.Editor + ". "
			case "click", "type":
				if s.Recipient == nil {
					return native.ErrUnavailable
				}
				if pad == nil {
					var e error
					pad, e = s.Recipient()
					if e != nil {
						return e
					}
				}
				issued = true
				text := ""
				if a.Kind == "type" {
					text = state.draft
				}
				if e := s.input(ctx, t, pad, a.Kind, text); e != nil {
					return e
				}
				if a.Kind == "click" {
					state.focused = true
				} else {
					state.typed = true
					state.result += "Đã nhập và kiểm tra bản nháp trong Kabin. "
				}
			default:
				return ErrProposal
			}
			state.facts = append(state.facts, a.Kind)
			return nil
		})
		if err != nil {
			if !issued && errors.Is(err, native.ErrRevoked) && t.ctx.Err() == nil {
				continue
			}
			return state.report(), err
		}
	}
	return state.report(), errors.New("Đã đạt giới hạn 30 quyết định.")
}
