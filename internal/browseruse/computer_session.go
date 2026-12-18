package browseruse

import (
	"context"
	"crypto/rand"
	"errors"
	"kabin/internal/store"
	"net/url"
	"strings"
)

// ReadSelection pins a single active document. Never invoke the repairing browser paths.
func (d *Desktop) ReadSelection(ctx context.Context, run, raw string) (string, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || u.User != nil || u.Scheme != "https" && u.Scheme != "http" {
		return "", errors.New("invalid site")
	}
	p, e := d.waitForChrome(ctx)
	if e != nil {
		return "", e
	}
	id := rand.Text()
	var r packet
	for _, command := range []string{"mixed_bind", "mixed_install", "mixed_read"} {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		r, e = p.call(ctx, packet{Command: command, TaskID: run, Binding: id, URL: raw})
		if e != nil {
			return "", e
		}
		if r.Image != "" || r.Status != "ready" {
			return "", errors.New("invalid Chrome observation")
		}
	}
	if len(r.Message) > 16384 || store.RedactSecrets(r.Message) != r.Message {
		return "", errors.New("protected selection")
	}
	return r.Message, nil
}

// DOMField keeps a single document binding through inspection and approval.
// Only the final grant may carry the draft. Only list returns page metadata.
func (d *Desktop) DOMField(ctx context.Context, run, binding, raw, verb, label, text string) (string, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.ContainsAny(raw, "#\\\r\n\t") || binding == "" ||
		len(text) > 1024 || store.RedactSecrets(text) != text || len(label) > 384 || store.RedactSecrets(label) != label {
		return "", errors.New("invalid DOM target")
	}
	var commands []string
	switch {
	case verb == "inspect" && text == "", verb == "list" && text == "" && label == "":
		commands = []string{"mixed_bind", "mixed_install", "mixed_dom_" + verb}
	case verb == "focus" && text == "" && label == "", verb == "fill" && text != "" && label == "":
		commands = []string{"mixed_dom_" + verb}
	default:
		return "", errors.New("invalid DOM action")
	}
	peer, e := d.waitForChrome(ctx)
	if e != nil {
		return "", e
	}
	var result packet
	for _, cmd := range commands {
		request := packet{TaskID: run, Binding: binding, URL: raw, Command: cmd}
		if cmd == "mixed_dom_inspect" {
			request.Label = label
		}
		if cmd == "mixed_dom_fill" {
			request.Prompt = text
		}
		result, e = peer.call(ctx, request)
		if e != nil || result.Status != "ready" || result.Image != "" || len(result.Message) > 32768 {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", errors.New("Không xác minh được trang hoặc ô nhập. Kiểm tra tab, quyền trang, nhãn duy nhất và phiên bản tiện ích.")
		}
	}
	if verb == "list" {
		return result.Message, nil
	}
	return "", nil
}
