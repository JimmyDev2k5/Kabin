package browseruse

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"kabin/internal/acp"
	"kabin/internal/drivers"
	"kabin/internal/store"
	"kabin/internal/winproc"
)

type DesktopRequest struct {
	Prompt             string
	URL                string
	NavigateOnly       bool
	GenerateImage      bool
	DownloadImage      bool
	SubmitPrompt       bool
	SearchGoal         bool
	PromptDestinations []string
	AutoApprove        bool
	TabID              *int
	ConversationID     string
	DefaultACP         *store.DefaultACPConfig
}

type DesktopState struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	RunID          string `json:"runId"`
	Host           string `json:"host"`
	Phase          string `json:"phase"`
	Message        string `json:"message,omitempty"`
	ConfirmAction  string `json:"confirmAction,omitempty"`
	ConfirmTarget  string `json:"confirmTarget,omitempty"`
	ConfirmURL     string `json:"confirmUrl,omitempty"`
	Running        bool   `json:"running"`
	FromExtension  bool   `json:"fromExtension,omitempty"`
}

type desktopRun struct {
	state  DesktopState
	cancel context.CancelFunc
	done   chan struct{}
	permMu sync.Mutex
	permCh chan string
}

// Desktop owns the planner and browser state for a Chat task.
type Desktop struct {
	ctx      context.Context
	cancel   context.CancelFunc
	db       *store.SQLiteStore
	drivers  *drivers.Manager
	listener net.Listener
	info     rendezvous
	path     string
	mu       sync.Mutex
	peer     *bridgePeer
	peers    []*bridgePeer
	run      *desktopRun
}

func NewDesktop(db *store.SQLiteStore, agents *drivers.Manager) (*Desktop, error) {
	path, err := bridgePath()
	if err != nil {
		return nil, err
	}
	listener, info, err := listenDesktop(path)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	d := &Desktop{ctx: ctx, cancel: cancel, db: db, drivers: agents, listener: listener, info: info, path: path}
	go d.acceptChrome()
	return d, nil
}

func (d *Desktop) acceptChrome() {
	for {
		conn, err := d.listener.Accept()
		if err != nil {
			return
		}
		browserPID, ok := authenticated(conn, d.info.Token)
		if !ok {
			_ = conn.Close()
			continue
		}
		d.mu.Lock()
		if d.ctx.Err() != nil {
			d.mu.Unlock()
			_ = conn.Close()
			continue
		}
		var peer *bridgePeer
		peer = newBridgePeer(conn, browserPID, func(message packet) packet {
			d.mu.Lock()
			d.peer = peer
			d.mu.Unlock()
			return d.handlePopup(message)
		})
		d.peers = append(d.peers, peer)
		d.peer = peer
		d.mu.Unlock()
		go func() {
			<-peer.done
			d.mu.Lock()
			filtered := d.peers[:0]
			for _, p := range d.peers {
				if p != peer {
					filtered = append(filtered, p)
				}
			}
			d.peers = filtered
			if d.peer == peer {
				if len(d.peers) > 0 {
					d.peer = d.peers[len(d.peers)-1]
				} else {
					d.peer = nil
				}
			}
			d.mu.Unlock()
		}()
	}
}

func (d *Desktop) handlePopup(message packet) packet {
	switch message.Command {
	case "popup_status":
		return packet{Status: "ready"}
	case "popup_prompt":
		if message.TabID == nil || *message.TabID < 0 {
			return packet{Status: "error", Message: "Không tìm thấy tab Chrome đã chọn."}
		}
		task, err := d.Start(requestForTab(message.Prompt, message.URL, message.TabID), nil)
		if err != nil {
			return packet{Status: "error", Message: err.Error()}
		}
		return packet{Status: "ready", Task: &task}
	default:
		return packet{Status: "error", Message: "Thao tác Kabin không được hỗ trợ."}
	}
}

func (d *Desktop) Close() {
	d.cancel()
	_ = d.listener.Close()
	d.mu.Lock()
	var done <-chan struct{}
	if d.run != nil && d.run.state.Running {
		done = d.run.done
	}
	for _, p := range d.peers {
		_ = p.conn.Close()
	}
	d.peers = nil
	d.peer = nil
	d.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(6 * time.Second):
		}
	}
	var info rendezvous
	if data, err := os.ReadFile(d.path); err == nil && json.Unmarshal(data, &info) == nil && info == d.info {
		_ = os.Remove(d.path)
	}
}

func (d *Desktop) Snapshot() *DesktopState {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.run == nil {
		return nil
	}
	state := d.run.state
	return &state
}

func (d *Desktop) OwnsRun(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.run != nil && d.run.state.Running && d.run.state.RunID == id
}

func (d *Desktop) Start(request DesktopRequest, preferredAgents []string) (DesktopState, error) {
	request.Prompt = strings.TrimSpace(request.Prompt)
	if request.Prompt == "" || len(request.Prompt) > 8000 {
		return DesktopState{}, errors.New("Nhập yêu cầu Chrome không quá 8.000 byte.")
	}
	request.URL = strings.TrimSpace(request.URL)
	u, err := url.Parse(request.URL)
	if err != nil || len(request.URL) > 2048 || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return DesktopState{}, errors.New("Nhập địa chỉ website bắt đầu bằng http:// hoặc https://.")
	}
	if len(preferredAgents) == 0 && request.DefaultACP != nil && request.DefaultACP.CLIID != "" {
		preferredAgents = []string{request.DefaultACP.CLIID}
	}
	agent := "browser"
	var command drivers.AgentCommand
	if !request.NavigateOnly {
		agent, command, err = d.browserAgent(preferredAgents)
		if err != nil {
			return DesktopState{}, err
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.ctx.Err() != nil || d.run != nil && d.run.state.Running {
		return DesktopState{}, errors.New("Kabin đang chạy một lượt Chrome khác.")
	}
	id := strings.ToLower(rand.Text())
	chat, err := d.db.StartBrowserChat(d.ctx, request.ConversationID, id, u.Host, request.Prompt, agent)
	if err != nil {
		return DesktopState{}, err
	}
	ctx, cancel := context.WithTimeout(d.ctx, 15*time.Minute)
	run := &desktopRun{
		state:  DesktopState{ID: id, RunID: chat.RunID, ConversationID: chat.ConversationID, Host: u.Host, Phase: "connecting", Running: true},
		cancel: cancel, done: make(chan struct{}),
	}
	run.state.FromExtension = request.TabID != nil
	d.run = run
	go d.execute(ctx, run, request, u, agent, command)
	return run.state, nil
}

func (d *Desktop) browserAgent(preferred []string) (string, drivers.AgentCommand, error) {
	candidates := append([]string(nil), preferred...)
	candidates = append(candidates, "codex", "agy", "claude", "gemini")
	seen := make(map[string]bool, len(candidates))
	for _, agent := range candidates {
		if agent == "" || seen[agent] {
			continue
		}
		seen[agent] = true
		command, err := d.drivers.LaunchCommand(agent)
		if err != nil {
			continue
		}
		if agent == "agy" {
			command.Args = append(command.Args, "--include-default-customizations=false")
		}
		return agent, command, nil
	}
	return "", drivers.AgentCommand{}, errors.New("Kabin cần ít nhất một agent sẵn sàng để điều khiển Chrome.")
}

// ResolveBrowserPermission resolves a paused Tier 1 confirmation card from Chat.
func (d *Desktop) ResolveBrowserPermission(id, decision string) error {
	if decision != "allow_once" && decision != "deny" {
		return errors.New("Quyết định xác nhận không hợp lệ.")
	}
	d.mu.Lock()
	run := d.run
	waiting := run != nil && run.state.Running && run.state.ID == id && run.state.Phase == "confirm_action"
	d.mu.Unlock()
	if !waiting {
		return errors.New("Lượt Chrome không còn chờ xác nhận thao tác.")
	}
	run.permMu.Lock()
	ch := run.permCh
	run.permMu.Unlock()
	if ch == nil {
		return errors.New("Không tìm thấy kênh xác nhận thao tác.")
	}
	select {
	case ch <- decision:
		return nil
	default:
		return nil
	}
}

func (d *Desktop) Stop(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.run != nil && d.run.state.ID == id && d.run.state.Running {
		d.run.cancel()
	}
}

// StopForConversation cancels any running browser task attached to convID and waits briefly for it to exit.
func (d *Desktop) StopForConversation(convID string) {
	d.mu.Lock()
	run := d.run
	var done <-chan struct{}
	if run != nil && run.state.Running && run.state.ConversationID == convID {
		run.cancel()
		done = run.done
	}
	d.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}
}

// StopAll cancels any running browser task and waits briefly for exit.
func (d *Desktop) StopAll() {
	d.mu.Lock()
	run := d.run
	var done <-chan struct{}
	if run != nil && run.state.Running {
		run.cancel()
		done = run.done
	}
	d.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}
}

func (d *Desktop) ShowPermission(id string) error {
	d.mu.Lock()
	peer, run := d.peer, d.run
	waiting := run != nil && run.state.Running && run.state.ID == id && run.state.Phase == "permission"
	d.mu.Unlock()
	if peer == nil || !waiting {
		return errors.New("Lượt Chrome không còn chờ cấp quyền.")
	}
	winproc.AllowChromeForeground(peer.browserPID)
	ctx, cancel := context.WithTimeout(d.ctx, 4*time.Second)
	defer cancel()
	_, err := peer.call(ctx, packet{TaskID: id, Command: "focus"})
	return err
}

func (d *Desktop) phase(run *desktopRun, phase, message string) {
	d.mu.Lock()
	run.state.Phase, run.state.Message = phase, message
	if phase != "confirm_action" {
		run.state.ConfirmAction, run.state.ConfirmTarget, run.state.ConfirmURL = "", "", ""
	}
	d.mu.Unlock()
}

func (d *Desktop) waitTier1Approval(ctx context.Context, run *desktopRun, act action, targetLabel, targetURL string) (bool, error) {
	ch := make(chan string, 1)
	run.permMu.Lock()
	run.permCh = ch
	run.permMu.Unlock()
	defer func() {
		run.permMu.Lock()
		run.permCh = nil
		run.permMu.Unlock()
	}()

	d.mu.Lock()
	run.state.Phase = "confirm_action"
	run.state.Message = "Kabin cần xác nhận trước khi thực hiện thao tác trên trang."
	run.state.ConfirmAction = act.Kind
	run.state.ConfirmTarget = targetLabel
	run.state.ConfirmURL = targetURL
	d.mu.Unlock()

	timer := time.NewTimer(5 * time.Minute)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-timer.C:
		d.phase(run, "working", "Hết thời gian chờ xác nhận thao tác.")
		return false, nil
	case decision := <-ch:
		d.phase(run, "working", "Đang tiếp tục thao tác trong Chrome…")
		return decision == "allow_once", nil
	}
}

func (d *Desktop) invalidatePeer(dead *bridgePeer) {
	if dead == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	filtered := d.peers[:0]
	for _, p := range d.peers {
		if p != dead {
			filtered = append(filtered, p)
		}
	}
	d.peers = filtered
	if d.peer == dead {
		if len(d.peers) > 0 {
			d.peer = d.peers[len(d.peers)-1]
		} else {
			d.peer = nil
		}
	}
}

func (d *Desktop) waitForChrome(ctx context.Context) (*bridgePeer, error) {
	connection, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	launched := false
	for {
		d.mu.Lock()
		peer := d.peer
		d.mu.Unlock()
		if peer != nil {
			return peer, nil
		}
		if !launched {
			if err := openChrome(); err != nil {
				return nil, err
			}
			launched = true
		}
		select {
		case <-connection.Done():
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, errors.New("Chrome chưa kết nối. Kiểm tra Kabin Browser Use đã được nạp trong hồ sơ đang mở.")
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func openChrome() error {
	var candidates []string
	if exe, err := exec.LookPath("chrome.exe"); err == nil {
		candidates = append(candidates, exe)
	}
	for _, name := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if base := os.Getenv(name); base != "" {
			candidates = append(candidates, filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	for _, exe := range candidates {
		if info, err := os.Stat(exe); err == nil && info.Mode().IsRegular() {
			command := exec.Command(exe, "about:blank")
			if err := command.Start(); err == nil {
				go func() { _ = command.Wait() }()
				return nil
			}
		}
	}
	return errors.New("Kabin chưa tìm được Google Chrome trên máy này.")
}

func (d *Desktop) execute(ctx context.Context, run *desktopRun, task DesktopRequest, origin *url.URL, agent string, command drivers.AgentCommand) {
	defer close(run.done)
	defer run.cancel()
	result, err := d.work(ctx, run, task, origin, agent, command)
	status, phase := "Done", "done"
	if errors.Is(ctx.Err(), context.Canceled) {
		status, phase, result = "Cancelled", "stopped", "Đã dừng thao tác trong Chrome."
	} else if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		status, phase, result = "Failed", "error", "Lượt Chrome đã hết thời gian. Kiểm tra kết quả trên tab trước khi chạy lại."
	} else if err != nil {
		status, phase, result = "Failed", "error", err.Error()
	}
	writeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := d.db.FinishBrowserChat(writeCtx, run.state.RunID, status, result); err != nil {
		phase, result = "error", "Kabin chưa lưu được trạng thái cuối của lượt Chrome."
	}
	d.mu.Lock()
	run.state.Phase, run.state.Message, run.state.Running = phase, result, false
	d.mu.Unlock()
}

func (d *Desktop) openTaskTab(ctx context.Context, run *desktopRun, peer *bridgePeer, targetURL string, tabID *int) error {
	call := func(cmd packet) (packet, error) {
		cmd.TaskID = run.state.ID
		return peer.call(ctx, cmd)
	}
	opened, err := call(packet{Command: "open", URL: targetURL, TabID: tabID})
	for err == nil && opened.Status != "ready" {
		if opened.Status == "permission" {
			d.phase(run, "permission", "Mở trang cấp quyền của Kabin trong Chrome.")
		} else {
			d.phase(run, "connecting", "Đang chờ Chrome mở website…")
		}
		delay := 120 * time.Millisecond
		if opened.Status == "permission" {
			delay = time.Second
		}
		if err := wait(ctx, delay); err != nil {
			return err
		}
		opened, err = call(packet{Command: "check"})
	}
	if err != nil {
		return err
	}
	_, err = call(packet{Command: "begin"})
	return err
}

// Publish only the command name and outcome. Page text, form values and
// screenshots stay out of the conversation's tool log.
func (d *Desktop) browserTool(ctx context.Context, runID, kind string, call func() (packet, error)) (packet, error) {
	id := rand.Text()
	record := func(event, status string) {
		data, _ := json.Marshal(map[string]string{
			"sessionUpdate": event, "toolCallId": id, "kind": "browser." + kind, "status": status,
		})
		// Progress reporting is best effort and must never retry a browser action.
		_, _ = d.db.AppendAuditEvent(ctx, store.AuditEvent{
			RunID: runID, AgentID: "browser", Kind: "acp_update", PayloadJSON: string(data),
		})
	}
	record("tool_call", "in_progress")
	result, err := call()
	status := "completed"
	if err != nil || (result.Status != "" && result.Status != "ready") || (kind == "screenshot" && result.Image == "") {
		status = "failed"
	}
	record("tool_call_update", status)
	return result, err
}

func (d *Desktop) work(ctx context.Context, run *desktopRun, task DesktopRequest, origin *url.URL, agent string, command drivers.AgentCommand) (string, error) {
	peer, err := d.waitForChrome(ctx)
	if err != nil {
		return "", err
	}
	request := func(command packet) (packet, error) {
		command.TaskID = run.state.ID
		call := func() (packet, error) { return peer.call(ctx, command) }
		switch command.Command {
		case "observe", "navigate":
			return d.browserTool(ctx, run.state.RunID, command.Command, call)
		case "apply":
			return d.browserTool(ctx, run.state.RunID, command.Action.Kind, call)
		default:
			return call()
		}
	}
	if task.TabID == nil {
		winproc.AllowChromeForeground(peer.browserPID)
	}
	if task.NavigateOnly {
		if _, err := request(packet{Command: "navigate", URL: task.URL}); err != nil {
			return "", err
		}
		return "Đã mở " + origin.Host + " trong Chrome.", nil
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		if peer != nil {
			_, _ = peer.call(cleanup, packet{Command: "cleanup", TaskID: run.state.ID})
		}
	}()
	if err := d.openTaskTab(ctx, run, peer, task.URL, task.TabID); err != nil {
		return "", err
	}
	lastURL := task.URL
	reconnects := 0
	reconnectChrome := func() error {
		if reconnects >= 2 {
			return errBridgeDisconnected
		}
		reconnects++
		d.phase(run, "connecting", "Chrome đã đóng hoặc mất kết nối. Đang mở lại trình duyệt…")
		d.invalidatePeer(peer)
		nextPeer, err := d.waitForChrome(ctx)
		if err != nil {
			return err
		}
		peer = nextPeer
		winproc.AllowChromeForeground(peer.browserPID)
		return d.openTaskTab(ctx, run, peer, lastURL, nil)
	}
	d.phase(run, "working", "Đang khởi chạy agent…")
	plannerCtx, stopPlanner := context.WithCancel(ctx)
	defer stopPlanner()
	var planner plannerResponse
	var answer string
	err = acp.RunTemporarySession(plannerCtx, agent, command, func(update acp.SessionUpdateParams) {
		if planner.observe(update) {
			stopPlanner()
		}
	}, func(client *acp.Client, session string) error {
		if task.DefaultACP != nil && task.DefaultACP.CLIID == agent && (task.DefaultACP.Model != "" || task.DefaultACP.Effort != "") {
			_ = client.ConfigurePrompt(ctx, session, acp.PromptSelection{
				Model:  task.DefaultACP.Model,
				Effort: task.DefaultACP.Effort,
			})
		}
		images := client.PromptOptions().Images
		allowedOrigins := map[string]bool{originString(origin): true}
		for _, dest := range task.PromptDestinations {
			if dest != "" {
				allowedOrigins[strings.ToLower(dest)] = true
			}
		}
		feedback := ""
		var history []string
		appendHistory := func(entry string) {
			if entry == "" {
				return
			}
			history = append(history, entry)
			if len(history) > 6 {
				history = history[len(history)-6:]
			}
		}
		submittedOrigins := make(map[string]bool)
		missingImage := false
		var sessionDownloads []string
		if existing, err := d.db.ListConversationDownloads(ctx, run.state.ConversationID); err == nil {
			for _, item := range existing {
				if p := filepath.Clean(strings.TrimSpace(item.Path)); p != "" && p != "." {
					sessionDownloads = append(sessionDownloads, p)
				}
			}
		}
		availableUploads := append([]string(nil), sessionDownloads...)
		availableUploads = append(availableUploads, extractPromptFilePaths(task.Prompt)...)
		lastActionSig := ""
		repeatCount := 0
		for step := 1; step <= maxSteps; step++ {
			d.phase(run, "working", "Đang đọc trang và chọn bước tiếp theo…")
			observed, err := request(packet{Command: "observe", CaptureImage: images})
			if errors.Is(err, errBridgeDisconnected) {
				if recErr := reconnectChrome(); recErr != nil {
					return recErr
				}
				observed, err = request(packet{Command: "observe", CaptureImage: images})
			}
			if err != nil {
				return err
			}
			reconnects = 0
			if observed.URL != "" {
				lastURL = observed.URL
			}
			currentOrigin := origin
			if parsedObs, parseErr := url.Parse(observed.URL); parseErr == nil && parsedObs.Hostname() != "" {
				currentOrigin = parsedObs
			}
			currentOriginKey := originString(currentOrigin)
			observation := requestFromPage(task.Prompt, observed, feedback)
			observation.Image = observed.Image
			observation.History = history
			observation.Step, observation.MaxSteps = step, maxSteps
			observation.CurrentOrigin = currentOriginKey
			observation.AllowedOrigins = originKeys(allowedOrigins)
			observation.CollectImage = task.DownloadImage
			observation.ImageSubmitted = submittedOrigins[currentOriginKey]
			observation.AvailableDownloads = availableUploads
			stepCtx, cancelStep := context.WithTimeout(plannerCtx, 60*time.Second)
			choice, err := planner.choose(stepCtx, client, session, observationContent(observation, images))
			cancelStep()
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
					return errors.New("Agent phản hồi quá lâu ở bước này (quá 60 giây). Thử lại hoặc chọn model nhanh hơn.")
				}
				return err
			}
			recoveryHint := ""
			setFeedback := func(msg string) {
				if recoveryHint == "" {
					feedback = msg
					return
				}
				if msg == "" {
					feedback = recoveryHint
					return
				}
				feedback = msg + " " + recoveryHint
			}
			if choice.Kind != "wait" && choice.Kind != "done" && choice.Kind != "ask_user" {
				sig := fmt.Sprintf("%s|%d|%s|%s|%s|%s", choice.Kind, choice.Target, choice.Key, choice.Text, choice.URL, observed.URL)
				if sig == lastActionSig {
					repeatCount++
				} else {
					lastActionSig = sig
					repeatCount = 1
				}
				if repeatCount == 2 {
					recoveryHint = "Cảnh báo: thao tác này vừa lặp lại; nếu trang không đổi, hãy thử cuộn trang, chờ render, đóng popup hoặc chọn control khác."
				} else if repeatCount == 3 {
					feedback = "Bạn đã lặp lại cùng một thao tác 3 lần mà trang không tiến triển. Bắt buộc đổi chiến lược ở bước này (scroll, wait, back hoặc chọn target khác) hoặc trả ask_user nếu bị chặn."
					continue
				} else if repeatCount >= 4 {
					answer = "Agent đang lặp lại cùng một thao tác trên trang này. Bạn vui lòng kiểm tra hoặc hướng dẫn bước tiếp theo."
					return nil
				}
			}
			switch choice.Kind {
			case "done":
				if task.DownloadImage && len(sessionDownloads) == 0 {
					if missingImage {
						return errors.New("Kabin chưa tải được ảnh đã yêu cầu. Kiểm tra ảnh trên tab Chrome.")
					}
					missingImage = true
					setFeedback("Chưa có ảnh được nhập vào Chat. Tìm nút tải ảnh gốc hoặc trả ask_user nếu bạn bị chặn.")
					continue
				}
				answer = choice.Text
				return nil
			case "ask_user":
				answer = choice.Text
				return nil
			case "wait":
				d.phase(run, "working", "Đang chờ website cập nhật…")
				_, err := d.browserTool(ctx, run.state.RunID, "wait", func() (packet, error) {
					result, err := request(packet{Command: "wait_visual"})
					if err == nil {
						err = wait(ctx, time.Duration(choice.Seconds)*time.Second)
					}
					return result, err
				})
				if err != nil {
					if errors.Is(err, errBridgeDisconnected) {
						if recErr := reconnectChrome(); recErr != nil {
							return recErr
						}
						setFeedback("Đã mở lại Chrome ở trang gần nhất.")
						continue
					}
					return err
				}
				setFeedback("Đã chờ website cập nhật.")
				appendHistory(fmt.Sprintf("wait %ds", choice.Seconds))
				continue
			}
			if choice.Kind == "click" {
				for _, control := range observed.Controls {
					if control.ID == choice.Target && control.Kind == "download" {
						choice.Kind = "download"
						break
					}
				}
			}
			var preview packet
			if choice.Kind == "click" || choice.Kind == "download" || choice.Kind == "fill" || choice.Kind == "select" || choice.Kind == "upload" {
				var err error
				preview, err = request(packet{Command: "preview", Action: &choice})
				if errors.Is(err, errBridgeDisconnected) {
					if recErr := reconnectChrome(); recErr != nil {
						return recErr
					}
					setFeedback("Đã mở lại Chrome ở trang gần nhất. Hãy đọc lại trang trước khi thao tác.")
					continue
				}
				if err != nil {
					return err
				}
				if preview.Status != "ready" {
					setFeedback(preview.Message)
					continue
				}
			}
			var decision clickDecision
			if choice.Kind == "upload" {
				var canonical string
				canonical, decision = evaluateUploadAction(choice.Text, sessionDownloads, task.Prompt)
				if canonical != "" {
					choice.Text = canonical
				}
			} else {
				decision = evaluateAction(task, currentOrigin, choice, preview, allowedOrigins)
			}
			if decision.tier == tier2Deny || (!decision.allowed && decision.tier != tier1Confirm) || (decision.submitImage && submittedOrigins[currentOriginKey]) {
				setFeedback("Kabin đã chặn thao tác nhạy cảm hoặc ngoài phạm vi cho phép. Chọn bước khác hoặc trả ask_user.")
				continue
			}
			if decision.tier == tier1Confirm {
				if !task.AutoApprove {
					targetLabel := preview.Label
					if targetLabel == "" && choice.Kind == "upload" {
						targetLabel = filepath.Base(choice.Text)
					}
					if targetLabel == "" {
						targetLabel = choice.URL
					}
					approved, err := d.waitTier1Approval(ctx, run, choice, targetLabel, choice.URL)
					if err != nil {
						return err
					}
					if !approved {
						setFeedback("Người dùng đã từ chối thao tác này. Chọn bước khác hoặc trả ask_user.")
						continue
					}
				}
				if choice.Kind == "navigate" {
					if parsed, err := url.Parse(choice.URL); err == nil && parsed.Host != "" {
						allowedOrigins[originString(parsed)] = true
					}
				}
			}
			submitsImage := decision.submitImage
			if choice.Kind == "download" {
				d.phase(run, "working", "Đang chờ Chrome tải ảnh…")
			}
			outcome, err := request(packet{Command: "apply", Action: &choice, AllowedOrigins: originKeys(allowedOrigins)})
			if errors.Is(err, errBridgeDisconnected) {
				if recErr := reconnectChrome(); recErr != nil {
					return recErr
				}
				setFeedback("Đã mở lại Chrome ở trang gần nhất. Hãy kiểm tra lại trạng thái trang.")
				continue
			}
			if err != nil {
				return err
			}
			if choice.Kind == "navigate" && choice.URL != "" {
				lastURL = choice.URL
			}
			appendHistory(fmt.Sprintf("%s target=%d %s", choice.Kind, choice.Target, preview.Label))
			if choice.Kind == "screenshot" && outcome.Image != "" {
				if err := saveCapturedScreenshot(ctx, d.db, run.state.RunID, outcome.URL, outcome.Image); err != nil {
					setFeedback("Chưa lưu được ảnh chụp màn hình: " + err.Error())
					continue
				}
			}
			if submitsImage && outcome.Status == "ready" && currentOriginKey != "" {
				submittedOrigins[currentOriginKey] = true
			}
			if outcome.Download != nil {
				file, err := readDownloadedImage(*outcome.Download)
				if err != nil {
					return err
				}
				if err := d.db.ImportBrowserImage(ctx, run.state.RunID, run.state.ID, outcome.Download.DownloadID, currentOrigin.Host, task.Prompt, agent, file); err != nil {
					return errors.New("Kabin chưa lưu được ảnh vào Chat. File đã nằm trong Downloads của Chrome.")
				}
				if p := filepath.Clean(strings.TrimSpace(outcome.Download.Path)); p != "" && p != "." {
					sessionDownloads = append(sessionDownloads, p)
					availableUploads = append(availableUploads, p)
				}
				setFeedback(fmt.Sprintf("Đã tải và lưu %s (%s). Nếu còn bước tiếp theo (ví dụ mở trang khác hoặc upload file này), hãy tiếp tục; nếu đã hoàn thành toàn bộ yêu cầu, trả về done.", file.Name, outcome.Download.Path))
				continue
			}
			if outcome.Status == "download_unverified" {
				setFeedback(outcome.Message)
				continue
			}
			setFeedback(outcome.Message)
		}
		return errors.New("Đã hết số bước cho lượt này. Kiểm tra trang trước khi chạy tiếp.")
	}, "GEMINI_API_KEY", "GOOGLE_API_KEY", "OPENAI_API_KEY")
	if planner.wasRejected() {
		return "", errors.New("Agent đã yêu cầu công cụ ngoài phạm vi Chrome hoặc trả lời quá dài.")
	}
	if errors.Is(err, errQuota) || acp.AccessFailure(err) == "quota" || acp.AccessFailure(err) == "rate_limit" {
		return "", errors.New("Agent đang giới hạn số lượt sử dụng. Chọn agent khác hoặc thử lại sau.")
	}
	if errors.Is(err, errInvalidAction) {
		return "", errors.New("Agent chưa trả về thao tác Chrome hợp lệ.")
	}
	var rpc *acp.RPCError
	if errors.As(err, &rpc) {
		return "", errors.New("Agent chưa hoàn tất lượt Chrome. Kiểm tra kết nối và đăng nhập.")
	}
	return answer, err
}

func requestFromPage(prompt string, observed packet, feedback string) request {
	return request{Type: "observation", Prompt: prompt, Page: observed.Page, Feedback: feedback}
}

func wait(ctx context.Context, duration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}

func originKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k, ok := range m {
		if ok {
			keys = append(keys, k)
		}
	}
	return keys
}

func saveCapturedScreenshot(ctx context.Context, db *store.SQLiteStore, runID, sourceURL, b64 string) error {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return err
	}
	if len(raw) == 0 || len(raw) > 500_000 {
		return errors.New("ảnh chụp màn hình vượt quá giới hạn 500 KB")
	}
	dbPath, err := store.DefaultDBPath()
	if err != nil {
		return err
	}
	dir := filepath.Join(filepath.Dir(dbPath), "browser-screenshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	filePath := filepath.Join(dir, runID+"-"+strings.ToLower(rand.Text())+".jpg")
	if err := os.WriteFile(filePath, raw, 0o600); err != nil {
		return err
	}
	return db.AddBrowserChatAttachment(ctx, runID, filePath, sourceURL)
}
