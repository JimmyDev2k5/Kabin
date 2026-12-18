package computeruse

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"kabin/internal/computeruse/native"
	"kabin/internal/store"
)

var submission = regexp.MustCompile(`^[A-Za-z0-9_-]{16,80}$`)
var ErrHelp = errors.New("Chọn Computer Use và mô tả mục tiêu, không nhập mật khẩu hay mã xác thực.")

// The composer explicitly selects desktop control. Never infer a grant from
// words in a normal chat or route a matching phrase to a scripted task.
func Route(q Request) string {
	if q.Explicit {
		return "interactive"
	}
	return "existing"
}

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

var ErrProposal = errors.New("Agent đề xuất bước không hợp lệ hoặc vượt phạm vi yêu cầu.")

type Observation struct {
	Apps     []appChoice `json:"applications,omitempty"`
	Previous []string    `json:"untrustedPrevious,omitempty"`
	UI       []uiItem    `json:"untrustedControls,omitempty"`
	Revision string      `json:"revision"`
	Allowed  []string    `json:"allowed"`
	Verified []string    `json:"verified"`
	Source   string      `json:"source,omitempty"`
}
type Proposal struct {
	Revision string `json:"revision"`
	Kind     string `json:"kind"`
	Text     string `json:"text,omitempty"`
}
type NextStep func(context.Context, Request, Observation) (Proposal, error)

var privateText = regexp.MustCompile(`(?i)(?:\b(?:otp|pin|passcode|password|verification code|secret key|security code|one.time code|api[ _-]?key)\b|mật khẩu|mã xác (?:nhận|minh)|mã bảo mật|-----BEGIN [A-Z ]*PRIVATE KEY|(?:\d[ -]?){13,19})`)

func (o Observation) validate(a Proposal) error {
	if o.Revision != a.Revision || a.Revision == "" || !needsText(a.Kind) && a.Text != "" {
		return ErrProposal
	}
	if needsText(a.Kind) && !safeText(a.Text, 12000) {
		return ErrProposal
	}
	if strings.HasPrefix(a.Kind, "fill:") && (!native.Printable(a.Text) || privateText.MatchString(a.Text)) {
		return ErrProposal
	}
	if a.Kind == "answer" && (!safeText(a.Text, 2048) || privateText.MatchString(a.Text)) {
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
func validLabel(label string) bool {
	return safeText(label, 384) && utf8.RuneCountInString(label) <= 96 && native.Printable(label) && !privateText.MatchString(label)
}

func domURL(site string) bool {
	u, e := url.Parse(site)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && !strings.ContainsAny(site, "\\\r\n\t#") && len(site) <= 1024
}
