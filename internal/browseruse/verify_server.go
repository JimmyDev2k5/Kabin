package browseruse

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// VerifyServer exposes localhost-only self-verify endpoints for coding agents via kabin-browser CLI.
type VerifyServer struct {
	desktop  *Desktop
	listener net.Listener
	addr     string
	token    string
	port     int
	server   *http.Server
	mu       sync.Mutex
	taskID   string
}

func StartVerifyServer(d *Desktop) (*VerifyServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	tcpAddr := ln.Addr().(*net.TCPAddr)
	v := &VerifyServer{
		desktop:  d,
		listener: ln,
		addr:     ln.Addr().String(),
		token:    strings.ToLower(rand.Text()),
		port:     tcpAddr.Port,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/open", v.auth(v.handleOpen))
	mux.HandleFunc("/observe", v.auth(v.handleObserve))
	mux.HandleFunc("/act", v.auth(v.handleAct))
	mux.HandleFunc("/screenshot", v.auth(v.handleScreenshot))
	v.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = v.server.Serve(ln) }()
	return v, nil
}

func (v *VerifyServer) Addr() string  { return v.addr }
func (v *VerifyServer) Token() string { return v.token }

func (v *VerifyServer) Close() {
	if v == nil || v.server == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = v.server.Shutdown(ctx)
}

func (v *VerifyServer) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(got), []byte(v.token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (v *VerifyServer) validateLocalURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return nil, errors.New("invalid URL scheme")
	}
	host := strings.ToLower(u.Hostname())
	if host != "localhost" && host != "127.0.0.1" {
		return nil, errors.New("only localhost or 127.0.0.1 URLs are allowed")
	}
	if p, err := strconv.Atoi(u.Port()); err == nil && p == v.port {
		return nil, errors.New("cannot target Kabin verify server port")
	}
	return u, nil
}

func (v *VerifyServer) peer(ctx context.Context) (*bridgePeer, string, error) {
	v.desktop.mu.Lock()
	peer := v.desktop.peer
	v.desktop.mu.Unlock()
	if peer == nil {
		return nil, "", errors.New("Chrome extension is not connected")
	}
	v.mu.Lock()
	id := v.taskID
	v.mu.Unlock()
	return peer, id, nil
}

func (v *VerifyServer) handleOpen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u, err := v.validateLocalURL(body.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	peer, _, err := v.peer(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	id := "verify-" + strings.ToLower(rand.Text())
	v.mu.Lock()
	v.taskID = id
	v.mu.Unlock()
	res, err := peer.verify(r.Context(), packet{Command: "open", TaskID: id, URL: u.String(), Verify: true})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSONResponse(w, res)
}

func (v *VerifyServer) handleObserve(w http.ResponseWriter, r *http.Request) {
	peer, id, err := v.peer(r.Context())
	if err != nil || id == "" {
		http.Error(w, "no active verify session", http.StatusBadRequest)
		return
	}
	res, err := peer.verify(r.Context(), packet{Command: "observe", TaskID: id, CaptureImage: false})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSONResponse(w, res)
}

func (v *VerifyServer) handleAct(w http.ResponseWriter, r *http.Request) {
	peer, id, err := v.peer(r.Context())
	if err != nil || id == "" {
		http.Error(w, "no active verify session", http.StatusBadRequest)
		return
	}
	var act action
	if err := json.NewDecoder(r.Body).Decode(&act); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if act.Kind == "navigate" {
		if _, err := v.validateLocalURL(act.URL); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
	}
	res, err := peer.verify(r.Context(), packet{Command: "apply", TaskID: id, Action: &act})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSONResponse(w, res)
}

func (v *VerifyServer) handleScreenshot(w http.ResponseWriter, r *http.Request) {
	peer, id, err := v.peer(r.Context())
	if err != nil || id == "" {
		http.Error(w, "no active verify session", http.StatusBadRequest)
		return
	}
	res, err := peer.verify(r.Context(), packet{Command: "apply", TaskID: id, Action: &action{Kind: "screenshot"}})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSONResponse(w, res)
}

func writeJSONResponse(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (p *bridgePeer) verify(ctx context.Context, m packet) (packet, error) {
	if err := p.gate.Reserve(m.TaskID); err != nil {
		return packet{}, err
	}
	defer p.gate.Release(m.TaskID)
	return p.call(ctx, m)
}
