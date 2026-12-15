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
	"time"

	"kabin/internal/store"
	"kabin/internal/winproc"
)

type rendezvous struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

type packet struct {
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
	browserPID uint32
	conn       net.Conn
	results    chan packet
	done       chan struct{}
	sendMu     sync.Mutex
	writeMu    sync.Mutex
	seq        uint64
}

func newBridgePeer(conn net.Conn, browserPID uint32, handlePopup func(packet) packet) *bridgePeer {
	p := &bridgePeer{conn: conn, browserPID: browserPID, results: make(chan packet, 2), done: make(chan struct{})}
	go func() {
		defer close(p.done)
		defer conn.Close()
		for {
			message, err := readPacket(conn)
			if err != nil {
				return
			}
			if message.PopupID != "" && message.Seq == 0 {
				reply := handlePopup(message)
				reply.PopupID = message.PopupID
				if p.send(reply) != nil {
					return
				}
				continue
			}
			select {
			case p.results <- message:
			default:
				return
			}
		}
	}()
	return p
}

func (p *bridgePeer) send(message packet) error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	_ = p.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return writeJSON(p.conn, message)
}

var errBridgeDisconnected = errors.New("Chrome đã ngắt kết nối với Kabin.")

func (p *bridgePeer) call(ctx context.Context, command packet) (packet, error) {
	p.sendMu.Lock()
	defer p.sendMu.Unlock()
	if err := ctx.Err(); err != nil {
		return packet{}, err
	}
	p.seq++
	command.Seq = p.seq
	if err := p.send(command); err != nil {
		return packet{}, errBridgeDisconnected
	}
	for {
		select {
		case reply := <-p.results:
			if reply.Seq == command.Seq {
				if reply.Status == "error" {
					return reply, errors.New(reply.Message)
				}
				return reply, nil
			}
		case <-ctx.Done():
			return packet{}, ctx.Err()
		case <-p.done:
			return packet{}, errBridgeDisconnected
		}
	}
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

func authenticated(conn net.Conn, token string) (uint32, bool) {
	_ = conn.SetReadDeadline(time.Now().Add(4 * time.Second))
	hello, err := readPacket(conn)
	_ = conn.SetReadDeadline(time.Time{})
	return hello.BrowserPID, err == nil && hello.Command == "hello" && subtle.ConstantTimeCompare([]byte(hello.Token), []byte(token)) == 1
}

// relayToDesktop waits for a local Kabin instance and forwards Chrome's framed
// native messages. It does not evaluate browser actions or start a model.
func relayToDesktop(in io.Reader, out io.Writer) error {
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
				if err := writeJSON(conn, packet{Command: "hello", Token: info.Token, BrowserPID: winproc.ChromeAncestorPID()}); err != nil {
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
		case <-time.After(time.Second):
		}
	}
	return nil
}
