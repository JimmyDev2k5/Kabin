package browseruse

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"kabin/internal/uicontrol"
	"strconv"
)

// No URL is selected by a model. The extension binds the currently focused
// tab, document and origin, and retains the node references in isolation.
type pageSurface struct {
	peer                    *bridgePeer
	task, binding, revision string
	controls                []uicontrol.Control
}

func (d *Desktop) BindPage(ctx context.Context, task string) (uicontrol.Surface, string, error) {
	peer, err := d.waitForChrome(ctx)
	if err != nil {
		return nil, "", err
	}
	p := &pageSurface{peer: peer, task: task, binding: rand.Text()}
	reply, err := p.call(ctx, "bind", "", "")
	if err != nil {
		return nil, "", err
	}
	if reply.Message == "" {
		return nil, "", errors.New("Không xác minh được nguồn trang.")
	}
	return p, reply.Message, nil
}

func (p *pageSurface) call(ctx context.Context, verb, label, value string) (packet, error) {
	r, err := p.peer.call(ctx, packet{Command: "mixed_ui_" + verb, TaskID: p.task, Binding: p.binding, Challenge: p.revision, Label: label, Prompt: value})
	if ctx.Err() != nil {
		return packet{}, ctx.Err()
	}
	if err != nil || r.Status != "ready" || r.Image != "" || len(r.Message) > 32768 {
		return packet{}, errors.New("Không xác minh được giao diện Chrome. Kiểm tra quyền trang HTTPS, tab và tiện ích mới. Kabin không tự lặp thao tác.")
	}
	return r, nil
}
func (p *pageSurface) Observe(ctx context.Context) ([]uicontrol.Control, error) {
	p.controls = nil
	p.revision = rand.Text()
	r, err := p.call(ctx, "observe", "", "")
	if err != nil {
		return nil, err
	}
	var controls []uicontrol.Control
	if json.Unmarshal([]byte(r.Message), &controls) != nil || len(controls) > 64 {
		return nil, errors.New("Phản hồi DOM không hợp lệ.")
	}
	p.controls = controls
	return controls, nil
}
func (p *pageSurface) Apply(ctx context.Context, index int, action, text string) error {
	controls := p.controls
	p.controls = nil
	if index < 0 || index >= len(controls) || controls[index].Action != action ||
		!(action == "fill" && text != "" || action == "click" && text == "") {
		return errors.New("Thao tác DOM không hợp lệ.")
	}
	_, err := p.call(ctx, action, strconv.Itoa(index), text)
	return err
}
func (p *pageSurface) Close() { p.controls = nil; p.revision = "" }
