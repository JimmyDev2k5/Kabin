package helper

import (
	"context"
	"net/rpc"
	"net/rpc/jsonrpc"
	"sync"
	"sync/atomic"
	"time"

	"kabin/internal/computeruse/native"
	"kabin/internal/uicontrol"
)

// Only status, permission and Open may start a process. A failed connection
// during a task is terminal: no replay, no fallback to the main application.
type Device struct {
	mu   sync.Mutex
	peer *peer
	idle *time.Timer
	busy bool
}
type peer struct {
	client *rpc.Client
	seq    atomic.Uint64
}

func (p *peer) call(ctx context.Context, q Request) (Response, error) {
	var r Response
	if ctx.Err() != nil {
		return r, ctx.Err()
	}
	q.ID = p.seq.Add(1)
	call := p.client.Go("Desktop.Call", q, &r, nil)
	timer := time.NewTimer(90 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		p.client.Go("Desktop.Call", Request{Op: "cancel", Handle: q.ID}, new(Response), nil)
		timer.Reset(3 * time.Second)
		select {
		case <-call.Done:
		case <-timer.C:
			p.client.Close()
			return Response{}, lost(q.Op)
		}
	case <-timer.C:
		p.client.Close()
		return Response{}, lost(q.Op)
	case <-call.Done:
	}
	if call.Error != nil || r.Version != protocol {
		return Response{}, lost(q.Op)
	}
	return r, remoteError(r.Err)
}
func lost(op string) error {
	switch op {
	case "apply", "activate":
		return native.ErrUnconfirmed
	}
	return ErrHelper
}

func (d *Device) disconnect() {
	if d.idle != nil {
		d.idle.Stop()
		d.idle = nil
	}
	if d.peer != nil {
		d.peer.client.Close()
		d.peer = nil
	}
}
func (d *Device) Shutdown() { d.mu.Lock(); defer d.mu.Unlock(); d.disconnect() }
func (d *Device) start(op, text string) (Response, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.busy && op == "open" {
		return Response{}, native.ErrRevoked
	}
	if d.peer == nil {
		if d.busy {
			return Response{}, ErrHelper
		}
		conn, e := connect()
		if e != nil {
			return Response{}, e
		}
		d.peer = &peer{client: jsonrpc.NewClient(conn)}
	}
	r, e := d.peer.call(context.Background(), Request{Op: op, Text: text})
	if d.busy {
		return r, e
	}
	if e != nil {
		d.disconnect()
		return r, e
	}
	if d.idle != nil {
		d.idle.Stop()
	}
	if op == "open" {
		d.busy = true
	} else {
		var timer *time.Timer
		timer = time.AfterFunc(15*time.Second, func() {
			d.mu.Lock()
			defer d.mu.Unlock()
			if !d.busy && d.idle == timer {
				d.disconnect()
			}
		})
		d.idle = timer
	}
	return r, nil
}
func (d *Device) Status() (bool, bool, error) {
	r, e := d.start("status", "")
	return r.AX, r.Ready, e
}
func (d *Device) RequestAccess() error { _, e := d.start("permission", ""); return e }
func (d *Device) call(ctx context.Context, q Request) (Response, error) {
	d.mu.Lock()
	p, active := d.peer, d.busy
	d.mu.Unlock()
	if !active || p == nil {
		return Response{}, native.ErrRevoked
	}
	return p.call(ctx, q)
}
func (d *Device) simple(op string) (Response, error) {
	return d.call(context.Background(), Request{Op: op})
}

type panel struct{ d *Device }

func (d *Device) Open(label string) (native.Panel, error) {
	if _, e := d.start("open", label); e != nil {
		return nil, e
	}
	return panel{d}, nil
}
func (p panel) Event() int {
	r, e := p.d.simple("event")
	if e != nil {
		return native.Lost
	}
	return r.Event
}
func (p panel) Rearm() bool { r, e := p.d.simple("rearm"); return e == nil && r.OK }
func (p panel) Update(phase native.CursorPhase) {
	p.d.call(context.Background(), Request{Op: "update", Cursor: phase})
}
func (p panel) Close() {
	p.d.simple("close")
	p.d.mu.Lock()
	defer p.d.mu.Unlock()
	p.d.busy = false
	p.d.disconnect()
}
func (d *Device) InspectDocument() (string, error)   { r, e := d.simple("document"); return r.Text, e }
func (d *Device) Applications() []native.Application { return (native.System{}).Applications() }
func (d *Device) Foreground(ctx context.Context) (uicontrol.Window, error) {
	r, e := d.call(ctx, Request{Op: "front"})
	return r.Window, e
}
func (d *Device) Activate(ctx context.Context, a native.Application, w uicontrol.Window) error {
	_, e := d.call(ctx, Request{Op: "activate", App: a, Window: w})
	return e
}

type surface struct {
	d  *Device
	id uint64
}

func (d *Device) BindUI(ctx context.Context, w uicontrol.Window) (uicontrol.Surface, error) {
	r, e := d.call(ctx, Request{Op: "bind", Window: w})
	if e != nil {
		return nil, e
	}
	return surface{d, r.Handle}, nil
}
func (f surface) Observe(ctx context.Context) ([]native.Control, error) {
	r, e := f.d.call(ctx, Request{Op: "observe", Handle: f.id})
	return r.Controls, e
}
func (f surface) Apply(ctx context.Context, index int, action, text string) error {
	_, e := f.d.call(ctx, Request{Op: "apply", Handle: f.id, Index: index, Text: action, Value: text})
	return e
}
func (f surface) Close() { f.d.call(context.Background(), Request{Op: "release", Handle: f.id}) }

// CheckBlank is a read-only precondition for the opt-in round-trip test.
func (d *Device) CheckBlank(ctx context.Context) error {
	_, err := d.call(ctx, Request{Op: "blank"})
	return err
}
