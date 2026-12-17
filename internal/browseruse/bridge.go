package browseruse

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"kabin/internal/control"
	"kabin/internal/store"
	"kabin/internal/winproc"
)

type rendezvous struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

type packet struct {
	Protocol       int              `json:"protocolMajor,omitempty"`
	Login          uint32           `json:"login,omitempty"`
	Worker         string           `json:"worker,omitempty"`
	Grant          string           `json:"grant,omitempty"`
	Binding        string           `json:"binding,omitempty"`
	Settled        bool             `json:"settled,omitempty"`
	Enabled        bool             `json:"enabled,omitempty"`
	Challenge      string           `json:"challenge,omitempty"`
	Seq            uint64           `json:"seq,omitempty"`
	PopupID        string           `json:"popupId,omitempty"`
	Token          string           `json:"token,omitempty"`
	BrowserPID     uint32           `json:"browserPid,omitempty"`
	Command        string           `json:"command,omitempty"`
	TaskID         string           `json:"taskId,omitempty"`
	URL            string           `json:"url,omitempty"`
	Prompt         string           `json:"prompt,omitempty"`
	TabID          *int             `json:"tabId,omitempty"`
	Verify         bool             `json:"verify,omitempty"`
	CaptureImage   bool             `json:"captureImage,omitempty"`
	AllowedOrigins []string         `json:"allowedOrigins,omitempty"`
	Action         *action          `json:"action,omitempty"`
	Status         string           `json:"status,omitempty"`
	Message        string           `json:"message,omitempty"`
	Label          string           `json:"label,omitempty"`
	Effect         string           `json:"effect,omitempty"`
	Path           string           `json:"path,omitempty"`
	Image          string           `json:"image,omitempty"`
	Errors         []string         `json:"errors,omitempty"`
	Controls       []browserControl `json:"controls,omitempty"`
	Page           json.RawMessage  `json:"page,omitempty"`
	Download       *downloadedImage `json:"download,omitempty"`
	Task           *DesktopState    `json:"task,omitempty"`
}

type browserControl struct {
	ID   int    `json:"id"`
	Kind string `json:"kind"`
}

func bridgePath() (string, error) {
	database, err := store.DefaultDBPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(database), "browser-host", "desktop-bridge.json"), nil
}

type bridgePeer struct {
	browserPID    uint32
	worker        string
	gate          *control.Gate
	conn          net.Conn
	done          chan struct{}
	queue, urgent chan packet
	seq           atomic.Uint64
	pending       sync.Map
}

var errBridgeDisconnected = errors.New("Chrome đã ngắt kết nối với Kabin.")

func newBridgePeer(conn net.Conn, h packet, g *control.Gate, handlePopup func(packet) packet) *bridgePeer {
	p := &bridgePeer{browserPID: h.BrowserPID, worker: h.Worker, gate: g, conn: conn, done: make(chan struct{}), queue: make(chan packet, 8), urgent: make(chan packet, 4)}
	go p.writer()
	go func() {
		defer close(p.done)
		defer conn.Close()
		for {
			m, e := readPacket(conn)
			if e != nil {
				return
			}
			if m.PopupID != "" && m.Seq == 0 {
				go func() {
					r := handlePopup(m)
					r.PopupID = m.PopupID
					select {
					case p.queue <- r:
					case <-p.done:
					}
				}()
			} else if ch, ok := p.pending.LoadAndDelete(m.Seq); ok {
				ch.(chan packet) <- m
			}
		}
	}()
	return p
}
func (p *bridgePeer) writer() {
	defer p.conn.Close()
	for {
		var m packet
		select {
		case m = <-p.urgent:
		default:
			select {
			case <-p.done:
				return
			case m = <-p.urgent:
			case m = <-p.queue:
			}
		}
		_ = p.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if m.Seq != 0 {
			if _, ok := p.pending.Load(m.Seq); !ok {
				continue
			}
		}
		if writeJSON(p.conn, m) != nil {
			return
		}
	}
}
func (p *bridgePeer) exchange(ctx context.Context, m packet, interrupt bool) (packet, error) {
	m.Seq = p.seq.Add(1)
	m.Worker = p.worker
	ch := make(chan packet, 1)
	p.pending.Store(m.Seq, ch)
	defer p.pending.Delete(m.Seq)
	q := p.queue
	if interrupt {
		q = p.urgent
	}
	select {
	case q <- m:
	case <-ctx.Done():
		return packet{}, ctx.Err()
	case <-p.done:
		return packet{}, errBridgeDisconnected
	}
	select {
	case r := <-ch:
		return r, nil
	case <-ctx.Done():
		return packet{}, ctx.Err()
	case <-p.done:
		return packet{}, errBridgeDisconnected
	}
}
func (p *bridgePeer) recover(t control.Ticket) {
	if t.ID == "" || t.Worker != p.worker {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	q := packet{Command: "revoke", Grant: t.ID, TaskID: t.Owner, Binding: t.Page, Challenge: rand.Text()}
	r, e := p.exchange(ctx, q, true)
	if e == nil && r.TaskID == t.Owner && r.Challenge == q.Challenge && r.Worker == p.worker && r.Grant == t.ID && r.Settled && r.Binding == t.Page {
		_ = p.gate.Complete(t)
	}
}
func (p *bridgePeer) call(ctx context.Context, m packet) (packet, error) {
	if ctx.Err() != nil {
		return packet{}, ctx.Err()
	}
	t, e := p.gate.Begin(ctx, control.Ticket{Owner: m.TaskID, Actor: m.Command, Worker: p.worker, Page: m.Binding})
	if e != nil {
		return packet{}, e
	}
	m.Grant = t.ID
	r, e := p.exchange(ctx, m, false)
	if e != nil {
		go p.recover(t)
		return packet{}, e
	}
	if r.TaskID != m.TaskID || r.Worker != p.worker || r.Grant != t.ID || r.Binding != m.Binding || !r.Settled {
		return packet{}, control.ErrBusy
	}
	if e = p.gate.Complete(t); e != nil {
		return packet{}, e
	}
	if r.Status == "error" {
		return r, errors.New(r.Message)
	}
	return r, nil
}

func readPacket(in io.Reader) (packet, error) {
	var message packet
	data, err := readFrame(in)
	if err == nil {
		err = json.Unmarshal(data, &message)
	}
	return message, err
}

func listenDesktop(path string) (net.Listener, rendezvous, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, rendezvous{}, err
	}
	info := rendezvous{Port: listener.Addr().(*net.TCPAddr).Port, Token: rand.Text() + rand.Text()}
	data, _ := json.Marshal(info)
	if err = os.MkdirAll(filepath.Dir(path), 0700); err == nil {
		temp := path + "." + rand.Text()
		defer os.Remove(temp)
		if err = os.WriteFile(temp, data, 0600); err == nil {
			err = os.Rename(temp, path)
		}
	}
	if err != nil {
		_ = listener.Close()
		return nil, rendezvous{}, err
	}
	return listener, info, nil
}

func authenticated(conn net.Conn, token string) (packet, bool) {
	_ = conn.SetReadDeadline(time.Now().Add(4 * time.Second))
	h, err := readPacket(conn)
	_ = conn.SetReadDeadline(time.Time{})
	return h, err == nil && h.Protocol == 2 && h.Login != 0 && h.Login == control.Login() && len(h.Worker) == 36 && h.Command == "hello" && subtle.ConstantTimeCompare([]byte(h.Token), []byte(token)) == 1
}

// relayToDesktop waits for a local Kabin instance and forwards Chrome's framed
// native messages. It does not evaluate browser actions or start a model.
func relayToDesktop(in io.Reader, out io.Writer, worker string) error {
	path, err := bridgePath()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	frames := make(chan []byte)
	go func() {
		defer cancel()
		for {
			frame, err := readFrame(in)
			if err != nil {
				return
			}
			select {
			case frames <- frame:
			case <-ctx.Done():
				return
			}
		}
	}()
	for ctx.Err() == nil {
		var info rendezvous
		data, err := os.ReadFile(path)
		if err == nil && json.Unmarshal(data, &info) == nil && info.Port > 0 && info.Port <= 65535 && info.Token != "" {
			conn, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(info.Port)), time.Second)
			if err == nil {
				defer conn.Close()
				_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
				if err := writeJSON(conn, packet{Command: "hello", Protocol: 2, Login: control.Login(), Worker: worker, Token: info.Token, BrowserPID: winproc.ChromeAncestorPID()}); err != nil {
					return err
				}
				_ = conn.SetWriteDeadline(time.Time{})
				go func() {
					defer conn.Close()
					for {
						select {
						case frame := <-frames:
							if writeFrame(conn, frame) != nil {
								return
							}
						case <-ctx.Done():
							return
						}
					}
				}()
				_, err = io.Copy(out, conn)
				return err
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case frame := <-frames:
			// Never buffer a prompt or click across a desktop restart. The
			// popup can retry status, but an action requires a fresh request.
			var msg packet
			if json.Unmarshal(frame, &msg) == nil && msg.PopupID != "" {
				if err := writeJSON(out, packet{PopupID: msg.PopupID, Status: "error", Message: "Mở Kabin Desktop để kết nối lại."}); err != nil {
					return err
				}
			}
		case <-time.After(time.Second):
		}
	}
	return nil
}
