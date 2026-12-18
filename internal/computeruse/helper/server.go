package helper

import (
	"context"
	"io"
	"kabin/internal/computeruse/native"
	"kabin/internal/uicontrol"
	"net/rpc"
	"net/rpc/jsonrpc"
	"runtime"
	"sync"
)

type job struct {
	q     Request
	reply chan Response
}
type server struct {
	requestAccess func() bool
	ctx           context.Context
	jobs          chan job
	mu            sync.Mutex
	panel         native.Panel
	cancelled     uint64
	active        uint64
	cancel        context.CancelFunc
	// Worker-thread state. Windows requires all UIA calls, including
	// releases, to share the same COM apartment.
	surfaces map[uint64]uicontrol.Surface
}

// net/rpc waits for active calls on EOF. Cancel the worker immediately
// when the owner goes away, before waiting for those calls to finish.
type sessionConn struct {
	io.ReadWriteCloser
	cancel context.CancelFunc
}

func (c sessionConn) Read(b []byte) (int, error) {
	n, err := c.ReadWriteCloser.Read(b)
	if err != nil {
		c.cancel()
	}
	return n, err
}

func Serve(conn io.ReadWriteCloser, requestAccess func() bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &server{ctx: ctx, requestAccess: requestAccess, jobs: make(chan job), surfaces: make(map[uint64]uicontrol.Surface)}
	service := rpc.NewServer()
	if err := service.RegisterName("Desktop", s); err != nil {
		panic(err)
	}
	go s.worker()
	service.ServeCodec(jsonrpc.NewServerCodec(sessionConn{conn, cancel}))
}

func (s *server) Call(q Request, r *Response) error {
	r.Version = protocol
	switch q.Op {
	case "status":
		r.AX = native.Accessibility()
		r.Ready = native.Ready()
	case "permission":
		if s.requestAccess == nil || !s.requestAccess() {
			r.Err = native.ErrUnavailable.Error()
		}
	case "cancel", "event", "update", "rearm":
		s.mu.Lock()
		defer s.mu.Unlock()
		if q.Op == "cancel" {
			s.cancelled = max(s.cancelled, q.Handle)
			if q.Handle == s.active && s.cancel != nil {
				s.cancel()
			}
		} else if s.panel == nil {
			r.Err = native.ErrUnavailable.Error()
		} else if q.Op == "event" {
			r.Event = s.panel.Event()
		} else if q.Op == "update" {
			s.panel.Update(q.Cursor)
		} else if p, ok := s.panel.(interface{ Rearm() bool }); ok {
			r.OK = p.Rearm()
		}
	default:
		j := job{q, make(chan Response, 1)}
		select {
		case s.jobs <- j:
			*r = <-j.reply
		case <-s.ctx.Done():
			return context.Canceled
		}
	}
	return nil
}
func (s *server) worker() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer s.close()
	for {
		select {
		case <-s.ctx.Done():
			return
		case j := <-s.jobs:
			ctx, cancel := context.WithCancel(s.ctx)
			s.mu.Lock()
			s.active, s.cancel = j.q.ID, cancel
			if j.q.ID <= s.cancelled {
				cancel()
			}
			s.mu.Unlock()
			r := Response{Version: protocol}
			if e := s.execute(ctx, j.q, &r); e != nil {
				r.Err = e.Error()
			}
			cancel()
			j.reply <- r
		}
	}
}
func (s *server) close() {
	for id, f := range s.surfaces {
		f.Close()
		delete(s.surfaces, id)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.panel != nil {
		s.panel.Close()
		s.panel = nil
	}
}

func (s *server) execute(ctx context.Context, q Request, r *Response) (e error) {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	d := native.System{}
	if q.Op == "open" {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.panel != nil {
			return native.ErrRevoked
		}
		s.panel, e = d.Open(q.Text)
		return e
	}
	if s.panel == nil {
		return native.ErrRevoked
	}
	switch q.Op {
	case "close":
		s.close()
	case "document":
		r.Text, e = d.InspectDocument()
	case "front":
		r.Window, e = d.Foreground(ctx)
	case "activate":
		// Revalidate the target independently, including on return visits.
		approved := false
		for _, a := range d.Applications() {
			if a == q.App {
				approved = true
				break
			}
		}
		if q.App.Key == "other" {
			a, err := native.CustomApplication(q.App.Path)
			approved = err == nil && a == q.App
		}
		if !approved {
			return native.ErrApplication
		}
		e = d.Activate(ctx, q.App, q.Window)
	case "bind":
		if len(s.surfaces) >= 32 {
			return native.ErrUnavailable
		}
		var f uicontrol.Surface
		f, e = d.BindUI(ctx, q.Window)
		if e == nil {
			s.surfaces[q.ID] = f
			r.Handle = q.ID
		}
	case "observe", "apply", "release":
		f := s.surfaces[q.Handle]
		if f == nil {
			return native.ErrChanged
		}
		switch q.Op {
		case "observe":
			r.Controls, e = f.Observe(ctx)
		case "apply":
			e = f.Apply(ctx, q.Index, q.Text, q.Value)
		case "release":
			f.Close()
			delete(s.surfaces, q.Handle)
		}
	case "blank":
		e = d.CheckBlank(ctx)
	default:
		return native.ErrUnavailable
	}
	return e
}
