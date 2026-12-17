package browseruse

import (
	"context"
	"crypto/rand"
	"errors"
	"kabin/internal/store"
	"net/url"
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

// QA binds exactly one loopback fixture document for the entire journey.
// The page owns fixed synthetic data. No desktop text crosses this bridge.
func (d *Desktop) QA(ctx context.Context, run, binding, raw, verb string) (string, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil || u.Path != "/" || u.RawQuery != "" || u.Fragment != "" || binding == "" {
		return "", errors.New("invalid QA fixture")
	}
	var commands []string
	switch verb {
	case "read":
		commands = []string{"mixed_bind", "mixed_install", "mixed_qa_read"}
	case "draft", "send":
		commands = []string{"mixed_qa_" + verb}
	default:
		return "", errors.New("unknown QA operation")
	}
	peer, e := d.waitForChrome(ctx)
	if e != nil {
		return "", e
	}
	var result packet
	for _, command := range commands {
		result, e = peer.call(ctx, packet{TaskID: run, Binding: binding, URL: raw, Command: command})
		if e != nil || result.Status != "ready" || result.Image != "" || len(result.Message) > 512 {
			return "", errors.New("QA verification failed")
		}
	}
	return result.Message, nil
}

// SearchField pins a unique empty HTML search input on an explicitly
// requested HTTPS page. Inspection and focus never carry the input value.
func (d *Desktop) SearchField(ctx context.Context, run, binding, raw, verb, text string) error {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" || binding == "" || len(text) > 1024 || store.RedactSecrets(text) != text {
		return errors.New("invalid search target")
	}
	var commands []string
	switch {
	case verb == "inspect" && text == "":
		commands = []string{"mixed_bind", "mixed_install", "mixed_search_inspect"}
	case verb == "focus" && text == "":
		commands = []string{"mixed_search_focus"}
	case verb == "fill" && text != "":
		commands = []string{"mixed_search_fill"}
	default:
		return errors.New("invalid search action")
	}
	peer, e := d.waitForChrome(ctx)
	if e != nil {
		return e
	}
	for _, cmd := range commands {
		result, e := peer.call(ctx, packet{TaskID: run, Binding: binding, URL: raw, Command: cmd, Prompt: text})
		if e != nil || result.Status != "ready" || result.Image != "" {
			return errors.New("Không xác minh được ô tìm kiếm trống trên tab đã chọn.")
		}
	}
	return nil
}
