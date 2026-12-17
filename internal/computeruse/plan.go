package computeruse

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"kabin/internal/computeruse/native"
	"kabin/internal/store"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Request struct {
	ID           string `json:"id"`
	Generation   string `json:"generation"`
	Conversation string `json:"conversationId"`
	Prompt       string `json:"prompt"`
	Explicit     bool   `json:"explicit"`
	Agent        string `json:"agent"`
	Model        string `json:"model"`
	Effort       string `json:"effort"`
	Locale       string `json:"locale"`
}
type plan struct {
	localAI                                    bool
	windowsAction, label                       string
	batch                                      []plan
	document                                   bool
	search                                     bool
	report, lookup                             bool
	trial, editor                              bool
	agent                                      *scope
	site, name, text                           string
	selection, count, open, replace, summarize bool
}

var (
	localDocument = regexp.MustCompile(`(?i)^(đếm từ|count words|lưu|save)(?: ([\pL\pN _-]{1,72}\.txt))? (?:từ |from )?(?:tài liệu đang mở trong|open document in) (textedit|notepad)$`)
	batchHeader   = regexp.MustCompile(`(?i)^(?:chuỗi lệnh|chuoi lenh|batch):[ \t]*\r?\n`)
	editorInput   = regexp.MustCompile(`(?is)^(?:(?:mở|mo|open) +)?(textedit|notepad) +(?:rồi gõ|roi go|và nhập|and type) *: *(.*)$`)
	typeInput     = regexp.MustCompile(`(?is)^(?:(?:gõ|go|nhập|nhap|viết|viet)(?: vào| vao)?|type into|type in) +(textedit|notepad) *: *(.*)$`)
	editorCompose = regexp.MustCompile(`(?i)^(?:soạn|viết|write|draft|tóm tắt|summarize|dịch|translate) .+ (?:rồi gõ vào|và gõ vào|and type into) (textedit|notepad)[.!]?$`)
	trialInput    = regexp.MustCompile(`(?i)^(gõ thử|type test):[ ]*(.+)$`)
	launch        = regexp.MustCompile(`(?i)^(mở|mo|bật|bat|open|launch) +(textedit|notepad)[.!]?$`)
	note          = regexp.MustCompile(`(?is)^(lưu|save|ghi đè|replace) ([\pL\pN _-]{1,72}\.txt)\s*:\s*(.+)$`)
	selection     = regexp.MustCompile(`(?i)^(đếm từ|count words|tóm tắt|summarize|lưu|save)(?: ([\pL\pN _-]{1,72}\.txt))? (?:từ vùng chọn|vùng chọn|selection|from selection) (?:trong |in )?(textedit|notepad|https?://[^\s]+)$`)
	submission    = regexp.MustCompile(`^[A-Za-z0-9_-]{16,80}$`)
)

func Route(q Request) string {
	s := strings.TrimSpace(q.Prompt)
	switch {
	case q.Explicit && batchHeader.MatchString(s):
		if strings.Contains(s, "://") {
			return "mixed"
		}
		return "desktop"
	case q.Explicit && (reportCommand.MatchString(s) || searchCommand.MatchString(s) || searchCompose.MatchString(s)):
		return "mixed"
	case (typeInput.MatchString(s) || editorInput.MatchString(s) || editorCompose.MatchString(s)) && q.Explicit:
		if editorCompose.MatchString(s) && strings.Contains(s, "://") {
			return "mixed"
		}
		return "desktop"
	case (trialInput.MatchString(s) || localDocument.MatchString(s)) && q.Explicit:
		return "desktop"
	case selection.MatchString(s):
		if strings.Contains(s, "://") {
			return "mixed"
		}
		return "desktop"
	case launch.MatchString(s):
		return "desktop"
	case note.MatchString(s) && q.Explicit:
		return "desktop"
	case q.Explicit:
		return "clarify"
	default:
		return "existing"
	}
}
func parse(q Request) (plan, error) {
	s := strings.TrimSpace(q.Prompt)
	if len(s) > 8000 || strings.ContainsRune(s, 0) || store.RedactSecrets(s) != s {
		return plan{}, errors.New("Yêu cầu quá dài hoặc có dữ liệu nhạy cảm.")
	}
	if header := batchHeader.FindString(s); q.Explicit && header != "" {
		lines := strings.Split(s[len(header):], "\n")
		if len(lines) < 2 || len(lines) > 8 {
			return plan{}, errors.New("Chuỗi lệnh cần 2–8 lệnh, mỗi dòng một lệnh.")
		}
		var result plan
		for i, line := range lines {
			child, err := parse(Request{Prompt: line, Explicit: true})
			if err != nil || child.trial || child.summarize || child.report {
				return plan{}, fmt.Errorf("Dòng %d cần một lệnh cục bộ hợp lệ. %w", i+1, ErrHelp)
			}
			result.batch = append(result.batch, child)
		}
		return result, nil
	}
	if m := searchCommand.FindStringSubmatch(s); m != nil && q.Explicit {
		if !searchURL(m[1]) || !native.Printable(m[2]) || privateText.MatchString(m[2]) {
			return plan{}, ErrHelp
		}
		return plan{site: m[1], text: m[2], search: true}, nil
	}
	if q.Explicit && reportCommand.MatchString(s) {
		return parseReport(s)
	}
	if m := localDocument.FindStringSubmatch(s); m != nil && q.Explicit {
		count := strings.EqualFold(m[1], "đếm từ") || strings.EqualFold(m[1], "count words")
		if !strings.EqualFold(m[3], native.Editor) || count != (m[2] == "") {
			return plan{}, ErrHelp
		}
		return plan{selection: true, document: true, count: count, name: m[2], open: !count}, nil
	}
	input := typeInput.FindStringSubmatch(s)
	if input == nil {
		input = editorInput.FindStringSubmatch(s)
	}
	if m := input; m != nil && q.Explicit {
		if !strings.EqualFold(m[1], native.Editor) || !native.Printable(m[2]) || privateText.MatchString(m[2]) {
			return plan{}, ErrHelp
		}
		return plan{editor: true, text: m[2]}, nil
	}
	if m := trialInput.FindStringSubmatch(s); m != nil && q.Explicit {
		if !native.Printable(m[2]) {
			return plan{}, ErrHelp
		}
		return plan{trial: true, text: m[2]}, nil
	}
	if launch.MatchString(s) && strings.EqualFold(launch.FindStringSubmatch(s)[2], native.Editor) {
		return plan{open: true}, nil
	}
	if m := note.FindStringSubmatch(s); m != nil && q.Explicit {
		return plan{name: m[2], text: m[3], open: true, replace: strings.EqualFold(m[1], "ghi đè") || strings.EqualFold(m[1], "replace")}, nil
	}
	if m := selection.FindStringSubmatch(s); m != nil {
		p := plan{selection: true, name: m[2], open: m[2] != ""}
		switch strings.ToLower(m[1]) {
		case "đếm từ", "count words":
			p.count = true
		case "tóm tắt", "summarize":
			p.summarize = true
		}
		if p.count && p.open || !p.summarize && !p.count && !p.open {
			return plan{}, ErrHelp
		}
		if !strings.EqualFold(m[3], native.Editor) {
			u, e := url.Parse(m[3])
			if e != nil || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" || u.Scheme != "https" && u.Scheme != "http" {
				return plan{}, ErrHelp
			}
			p.site = u.String()
		}
		return p, nil
	}
	return plan{}, ErrHelp
}

var ErrHelp = fmt.Errorf("Hãy thử “Mở %s”, “Gõ vào %s: Xin chào”, “Lưu ghichu.txt: Xin chào”, “Đếm từ vùng chọn %s” hoặc “Lưu tin.txt từ vùng chọn https://example.org/”. Thao tác khác cần làm thủ công.", native.Editor, native.Editor, native.Editor)

type output struct {
	root       *os.Root
	name, path string
	old        os.FileInfo
	digest     [32]byte
}

func prepare(dir, name string, replace bool) (*output, error) {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || strings.TrimSpace(name) != name {
		return nil, ErrHelp
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	info, e := os.Lstat(dir)
	if e != nil || !info.IsDir() {
		return nil, errors.New("Thư mục không hợp lệ.")
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return nil, e
	}
	f := &output{root: root, name: name, path: filepath.Join(dir, name)}
	prev, e := root.Lstat(name)
	if os.IsNotExist(e) && !replace {
		return f, nil
	}
	if replace && e == nil && prev.Mode().IsRegular() && prev.Size() <= 65536 {
		f.old = prev
		if b, e := f.read(); e == nil {
			f.digest = sha256.Sum256(b)
			return f, nil
		}
	}
	root.Close()
	return nil, errors.New("Tệp đã tồn tại hoặc không thể xác minh. Dùng tên mới để tránh ghi đè.")
}
func (f *output) read() ([]byte, error) {
	file, e := f.root.Open(f.name)
	if e != nil {
		return nil, e
	}
	defer file.Close()
	st, e := file.Stat()
	if e != nil || !st.Mode().IsRegular() || !os.SameFile(f.old, st) {
		return nil, ErrHelp
	}
	return io.ReadAll(io.LimitReader(file, 65537))
}
func (f *output) write(ctx context.Context, text string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	tmp := ".kabin-" + rand.Text() + ".tmp"
	target := f.name
	if f.old != nil {
		target = tmp
	}
	file, e := f.root.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	st, e := file.Stat()
	if target == tmp {
		defer func() {
			if cur, err := f.root.Lstat(tmp); err == nil && st != nil && os.SameFile(cur, st) {
				_ = f.root.Remove(tmp)
			}
		}()
	}
	if e == nil {
		_, e = file.WriteString(text)
	}
	if e == nil {
		e = file.Sync()
	}
	closeErr := file.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if f.old != nil {
		b, e := f.read()
		if e != nil || sha256.Sum256(b) != f.digest || ctx.Err() != nil {
			return errors.New("Tệp đã đổi. Không ghi đè.")
		}
		candidate, err := f.root.Lstat(tmp)
		if err != nil || !os.SameFile(candidate, st) {
			return ErrHelp
		}
		if e = f.root.Rename(tmp, f.name); e != nil {
			return e
		}
	}
	f.old = st
	return f.verify(text)
}
func (f *output) verify(text string) error {
	b, e := f.read()
	if e != nil || string(b) != text {
		return errors.New("Không xác minh được tệp đã lưu.")
	}
	return nil
}
