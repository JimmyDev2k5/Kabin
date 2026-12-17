package computeruse

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"kabin/internal/computeruse/native"
	"kabin/internal/control"
	"kabin/internal/store"
	"strings"
	"sync"
	"time"
)

type Snapshot struct {
	ID           string `json:"runId"`
	Conversation string `json:"conversationId"`
	Phase        string `json:"phase"`
	Message      string `json:"message"`
	Revision     int    `json:"revision"`
	Running      bool   `json:"running"`
	Approval     string `json:"approval,omitempty"`
	Preview      string `json:"preview,omitempty"`
	Step         int    `json:"step"`
}
type Browser interface {
	Connected() bool
	ReadSelection(context.Context, string, string) (string, error)
}
type Service struct {
	LocalAI             localPlanner
	Trial               NextStep
	PreferLocalCommands bool
	DB                  *store.SQLiteStore
	Gate                *control.Gate
	Device              native.Device
	Web                 Browser
	Directory           string
	Key                 []byte
	Emit                func(Snapshot)
	Compact             func(bool)
	Next                NextStep
	Recipient           func() (native.Recipient, error)
	start               sync.Mutex
	mu                  sync.Mutex
	task                *task
}
type task struct {
	progress    string
	targets     targets
	lastGesture int
	planner     NextStep
	panel       native.Panel
	Snapshot
	ctx        context.Context
	cancel     context.CancelFunc
	stepCancel context.CancelFunc
	done       chan struct{}
	wake       chan struct{}
	allowed    bool
	epoch      int
}

func (s *Service) Enabled() bool {
	v, e := s.DB.Setting(context.Background(), "computer.enabled")
	return e == nil && v == "true"
}
func (s *Service) Enable(v bool) error {
	s.start.Lock()
	defer s.start.Unlock()
	if !v {
		s.stop("")
	}
	return s.DB.EnableComputer(context.Background(), v)
}
func (s *Service) Snapshot(id string) *Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.task == nil || id != "" && s.task.ID != id {
		return nil
	}
	copy := s.task.Snapshot
	return &copy
}
func (s *Service) update(t *task, phase, msg string) {
	t.Phase = phase
	t.Message = t.progress + msg
	t.Revision++
	if phase != "approval" {
		t.Approval = ""
		t.Preview = ""
	}
	if s.Emit != nil {
		v := t.Snapshot
		v.Preview = ""
		go s.Emit(v)
	}
	select {
	case t.wake <- struct{}{}:
	default:
	}
}
func (s *Service) Start(req Request) (Snapshot, error) {
	s.start.Lock()
	defer s.start.Unlock()
	if len(req.Prompt) > 8000 || len(req.Conversation) > 512 || len(req.Agent) > 64 || len(req.Model) > 256 || len(req.Effort) > 64 || len(req.Locale) > 8 {
		return Snapshot{}, ErrHelp
	}
	if !submission.MatchString(req.ID) || !submission.MatchString(req.Generation) || len(s.Key) != 32 {
		return Snapshot{}, ErrHelp
	}
	id := "computer-" + req.Generation + "-" + req.ID
	raw, _ := json.Marshal(req)
	mac := hmac.New(sha256.New, s.Key)
	mac.Write(raw)
	fp := fmt.Sprintf(`"v1:%x"`, mac.Sum(nil))
	ctx := context.Background()
	if old, e := s.DB.ComputerTurn(ctx, id); e == nil {
		if old.Fingerprint != fp {
			return Snapshot{}, ErrHelp
		}
		if v := s.Snapshot(id); v != nil {
			return *v, nil
		}
		return Snapshot{ID: id, Conversation: old.Conversation, Message: old.Result, Phase: old.Status}, nil
	} else if e != sql.ErrNoRows {
		return Snapshot{}, e
	}
	if !s.Enabled() {
		return Snapshot{}, errors.New("Computer Use chưa bật.")
	}
	p, e := parse(req)
	planner := s.Next
	if req.Explicit && req.Prompt == "ACP demo" && s.Trial != nil {
		if s.Recipient == nil || req.Agent != "agy" {
			return Snapshot{}, ErrProfile
		}
		planner = s.Trial
		p = plan{agent: &scope{input: true, compose: true}}
	} else if prompt := strings.TrimSpace(req.Prompt); req.Explicit && (batchHeader.MatchString(prompt) || typeInput.MatchString(prompt) || editorInput.MatchString(prompt)) {
		if e != nil {
			return Snapshot{}, e
		}
		needsDraft := p.editor
		for _, child := range p.batch {
			needsDraft = needsDraft || child.editor
			if _, ok := s.Device.(native.DocumentReader); child.document && !ok {
				return Snapshot{}, native.ErrUnavailable
			}
			if _, ok := s.Web.(searchBrowser); child.search && !ok {
				return Snapshot{}, native.ErrUnavailable
			}
		}
		if _, ok := s.Device.(native.DraftDevice); needsDraft && !ok {
			return Snapshot{}, native.ErrUnavailable
		}
	} else if p.trial {
		if s.Recipient == nil {
			return Snapshot{}, native.ErrUnavailable
		}
	} else if !p.search && !p.report && !(s.LocalAI != nil && e == ErrHelp && wordRequest.MatchString(req.Prompt)) && s.Next != nil && req.Explicit && (p.summarize || e != nil || !s.PreferLocalCommands) {
		cap, err := scopeFor(req, p)
		if err != nil {
			return Snapshot{}, err
		}
		if _, ok := s.Device.(native.DraftDevice); cap.editor && !ok {
			return Snapshot{}, native.ErrUnavailable
		}
		if cap.input && s.Recipient == nil {
			return Snapshot{}, native.ErrUnavailable
		}
		p.agent = &cap
	} else if e == ErrHelp && s.LocalAI != nil && req.Explicit && strings.TrimSpace(req.Prompt) != "" &&
		len(req.Prompt) <= 2048 && !protected.MatchString(req.Prompt) && !privateText.MatchString(req.Prompt) && !negation.MatchString(req.Prompt) {
		p = plan{localAI: true}
	} else if e != nil {
		return Snapshot{}, e
	}
	prefs, err := s.DB.ComputerPreferences(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	used := p.targets()
	if used.localAI && prefs.DisableAI {
		return Snapshot{}, ErrHelp
	}
	if used.editor && !prefs.Editor {
		return Snapshot{}, errors.New("Bật " + native.Editor + " trong cài đặt Computer Use để tiếp tục.")
	}
	if used.chrome && !prefs.Chrome {
		return Snapshot{}, errors.New("Bật Google Chrome trong cài đặt Computer Use để tiếp tục.")
	}
	if p.agent != nil && req.Explicit && planner != nil && req.Prompt != "ACP demo" && prefs.AutoCodex {
		req.Agent, req.Model, req.Effort = "codex", "gpt-6.2-sol", "medium"
		used.autoCodex = true
	}
	if used.chrome && (s.Web == nil || !s.Web.Connected()) {
		return Snapshot{}, errors.New("Mở Chrome và kết nối Kabin Browser Use 0.10.0.")
	}
	if p.summarize && !req.Explicit {
		return Snapshot{}, errors.New("Chọn Computer Use cho lượt này trước khi chuyển văn bản tới ACP.")
	}
	if p.summarize && p.agent == nil {
		return Snapshot{}, ErrProfile
	}
	if e = s.Gate.Reserve(id); e != nil {
		return Snapshot{}, e
	}
	cli := req.Agent
	if cli == "" {
		cli = "computer"
	}
	turn, won, e := s.DB.StartComputer(ctx, store.ComputerTurn{ID: id, Generation: req.Generation, Goal: req.Prompt, Conversation: req.Conversation, Fingerprint: fp, CLI: cli, Model: req.Model, Effort: req.Effort})
	if e != nil || !won {
		s.Gate.Release(id)
		if e == nil {
			e = control.ErrBusy
		}
		return Snapshot{}, e
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	t := &task{targets: used, planner: planner, Snapshot: Snapshot{ID: id, Conversation: turn.Conversation, Running: true}, ctx: ctx, cancel: cancel, done: make(chan struct{}), wake: make(chan struct{}, 1)}
	s.mu.Lock()
	s.task = t
	s.update(t, "starting", "Computer Use")
	initial := t.Snapshot
	s.mu.Unlock()
	go s.run(t, req, p)
	return initial, nil
}
func (s *Service) Control(id, action string, revision int, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.task
	if t == nil || t.ID != id || !t.Running {
		return nil
	}
	switch action {
	case "pause":
		if revision != 0 && revision <= t.lastGesture {
			return nil
		}
		if t.Phase == "approval" || t.allowed {
			t.cancel()
			s.update(t, "stopping", "Đã hủy xác nhận")
			return nil
		}
		if t.Phase == "paused" || t.Phase == "stopping" {
			return nil
		}
		t.epoch++
		if t.stepCancel != nil {
			t.stepCancel()
		}
		t.allowed = false
		s.update(t, "paused", "Bạn đang điều khiển")
	case "resume":
		if t.Phase != "paused" || revision != t.Revision || !s.Gate.Ready() {
			return control.ErrBusy
		}
		if p, ok := t.panel.(interface{ Rearm() bool }); ok && !p.Rearm() {
			return control.ErrBusy
		}
		t.lastGesture = t.Revision
		s.update(t, "running", "Đang kiểm tra lại…")
	case "allow", "deny":
		if t.Phase != "approval" || revision != t.Revision || token == "" || token != t.Approval {
			return control.ErrBusy
		}
		if action == "allow" {
			if p, ok := t.panel.(interface{ Rearm() bool }); ok && !p.Rearm() {
				return control.ErrBusy
			}
		}
		t.lastGesture = t.Revision
		t.allowed = action == "allow"
		s.update(t, "running", "Đã nhận lựa chọn")
	case "stop":
		t.cancel()
		s.update(t, "stopping", "Đang dừng…")
	default:
		return ErrHelp
	}
	return nil
}
func (s *Service) stop(conv string) {
	s.mu.Lock()
	t := s.task
	if t == nil || !t.Running || conv != "" && t.Conversation != conv {
		s.mu.Unlock()
		return
	}
	t.cancel()
	s.mu.Unlock()
	select {
	case <-t.done:
	case <-time.After(3 * time.Second):
	}
}
func (s *Service) StopFor(conv string) { s.start.Lock(); defer s.start.Unlock(); s.stop(conv) }
func (s *Service) run(t *task, r Request, p plan) {
	defer close(t.done)
	defer t.cancel()
	var e error
	if p.localAI {
		p, e = s.planWindows(t, r.Prompt)
	}
	var panel native.Panel
	if e == nil {
		panel, e = s.Device.Open("Kabin  ·  Computer Use")
	}
	msg := ""
	if e == nil {
		s.mu.Lock()
		t.panel = panel
		s.mu.Unlock()
		if s.Compact != nil {
			s.Compact(true)
		}
		done := make(chan struct{})
		go func() { defer close(done); s.monitor(t, panel) }()
		msg, e = s.execute(t, r, p)
		t.cancel()
		<-done
		s.mu.Lock()
		t.panel = nil
		s.mu.Unlock()
		panel.Close()
		if s.Compact != nil {
			s.Compact(false)
		}
	}
	phase := "Done"
	if e != nil {
		phase = "Failed"
		if errors.Is(e, context.Canceled) {
			phase = "Cancelled"
			e = errors.New("Đã dừng. Kiểm tra bước cuối trước khi thử lại.")
		}
		msg = strings.TrimSpace(msg + " " + e.Error())
	}
	if !s.Gate.Ready() {
		phase = "Interrupted"
		msg += " Chưa xác nhận thao tác đã dừng. Điều khiển tự động đang bị khóa."
	}
	if err := s.DB.FinishComputer(context.Background(), t.ID, phase, msg); err != nil {
		phase = "Interrupted"
		msg += " Không lưu được kết quả."
	}
	s.mu.Lock()
	t.Running = false
	s.update(t, phase, msg)
	s.mu.Unlock()
	s.Gate.Release(t.ID)
}
func (s *Service) monitor(t *task, p native.Panel) {
	tick := time.NewTicker(16 * time.Millisecond)
	defer tick.Stop()
	last := -1
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-tick.C:
		}
		v := s.Snapshot(t.ID)
		if v == nil {
			return
		}
		if last != v.Revision {
			p.Update(fmt.Sprintf("%d · %s", v.Step, v.Message), v.Phase == "paused")
			last = v.Revision
		}
		event := p.Event()
		switch event {
		case native.Lost, native.Stop:
			_ = s.Control(t.ID, "stop", 0, "")
			return
		case native.Pause:
			_ = s.Control(t.ID, "pause", 0, "")
		case native.Takeover:
			if v.Phase != "approval" {
				_ = s.Control(t.ID, "pause", v.Revision, "")
			}
		case native.Resume:
			_ = s.Control(t.ID, "resume", v.Revision, "")
		}
	}
}

// Steps cannot resume an interrupted mutation. Wait for explicit resume before
// starting a new step, and let an already issued call settle independently.
func (s *Service) step(t *task, label string, fn func(context.Context) error) error {
	for {
		if t.ctx.Err() != nil {
			return t.ctx.Err()
		}
		s.mu.Lock()
		if t.Phase == "paused" {
			s.mu.Unlock()
			select {
			case <-t.ctx.Done():
				return t.ctx.Err()
			case <-t.wake:
			case <-time.After(5 * time.Minute):
				return context.DeadlineExceeded
			}
			continue
		}
		t.Step++
		ctx, cancel := context.WithCancel(t.ctx)
		t.stepCancel = cancel
		s.update(t, "running", label)
		s.mu.Unlock()
		select {
		case <-time.After(280 * time.Millisecond):
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			cancel()
			s.mu.Lock()
			t.Step--
			s.mu.Unlock()
			continue
		}
		err := fn(ctx)
		cancel()
		s.mu.Lock()
		t.stepCancel = nil
		s.mu.Unlock()
		return err
	}
}
func (s *Service) effect(t *task, ctx context.Context, kind string, fn func() error) error {
	receipt, e := s.Gate.Begin(ctx, control.Ticket{Owner: t.ID, Actor: kind, Worker: rand.Text()})
	if e != nil {
		return e
	}
	if ctx.Err() != nil {
		_ = s.Gate.Complete(receipt)
		return ctx.Err()
	}
	e = fn()
	if errors.Is(e, native.ErrUnconfirmed) || e != nil && kind == "launch" && !errors.Is(e, native.ErrRevoked) {
		return e
	}
	if err := s.Gate.Complete(receipt); err != nil {
		return err
	}
	return e
}
func (s *Service) approve(t *task, preview string) error {
	s.mu.Lock()
	if t.Phase == "paused" || t.ctx.Err() != nil {
		s.mu.Unlock()
		return context.Canceled
	}
	t.Approval = rand.Text()
	t.Preview = preview
	t.allowed = false
	hasPanel := t.panel != nil
	s.update(t, "approval", "Xác nhận trong Chat")
	s.mu.Unlock()
	if hasPanel && s.Compact != nil {
		s.Compact(false)
	}
	for {
		select {
		case <-t.ctx.Done():
			return t.ctx.Err()
		case <-t.wake:
		}
		s.mu.Lock()
		pending := t.Phase == "approval"
		allow := t.allowed

		s.mu.Unlock()
		if pending {
			continue
		}
		if !allow {
			return errors.New("Bạn đã từ chối thao tác.")
		}
		if hasPanel && s.Compact != nil {
			s.Compact(true)
		}
		return nil
	}
}
func (s *Service) execute(t *task, r Request, p plan) (string, error) {
	if p.windowsAction != "" {
		device, ok := s.Device.(windowsDevice)
		if !ok {
			return "", native.ErrUnavailable
		}
		var result string
		err := s.step(t, p.label, func(ctx context.Context) error {
			return s.effect(t, ctx, "windows_app", func() error {
				var err error
				result, err = device.WindowsAction(ctx, p.windowsAction, p.text)
				return err
			})
		})
		return result, err
	}
	if len(p.batch) > 0 {
		var results strings.Builder
		for i, child := range p.batch {
			s.mu.Lock()
			t.progress = fmt.Sprintf("[%d/%d] ", i+1, len(p.batch))
			s.mu.Unlock()
			msg, err := s.execute(t, r, child)
			s.mu.Lock()
			t.progress = ""
			s.mu.Unlock()
			fmt.Fprintf(&results, "%d. %s", i+1, msg)
			if err != nil {
				return results.String(), err
			}
			results.WriteByte('\n')
		}
		return strings.TrimSpace(results.String()), nil
	}
	if p.search {
		s.mu.Lock()
		epoch := t.epoch
		s.mu.Unlock()
		if e := s.fillSearch(t, p.site, p.text, epoch); e != nil {
			return "", e
		}
		return "Đã điền và kiểm tra ô tìm kiếm. Kabin không nhấn Enter.", nil
	}
	if p.report {
		return s.qaReport(t, p)
	}
	if p.editor {
		return s.editorInput(t, p.text)
	}
	if p.trial {
		return s.trialInput(t, p.text)
	}
	if p.agent != nil {
		return s.autonomous(t, r, p, *p.agent)
	}
	var msg string
	if p.selection {
		label := "Đọc vùng chọn"
		if p.document {
			label = "Đọc tài liệu đang mở"
		}
		var e error
		for attempt := 0; attempt < 3; attempt++ {
			e = s.step(t, label, func(ctx context.Context) error {
				var err error
				if p.document {
					reader, ok := s.Device.(native.DocumentReader)
					if !ok {
						return native.ErrUnavailable
					}
					p.text, err = reader.InspectDocument()
				} else if p.site != "" {
					p.text, err = s.Web.ReadSelection(ctx, t.ID, p.site)
				} else {
					p.text, err = s.Device.Inspect()
				}
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return err
			})
			if e == nil || attempt == 2 || t.ctx.Err() != nil || !s.Gate.Ready() {
				break
			}
			p.text = ""
			target := native.Editor
			if p.site != "" {
				target = "Chrome"
			}
			s.mu.Lock()
			if t.ctx.Err() == nil {
				s.update(t, "paused", "Chọn văn bản trong "+target)
			}
			s.mu.Unlock()
		}
		if e != nil {
			return "", e
		}
		if p.text == "" || privateText.MatchString(p.text) || len(p.text) > 16384 || store.RedactSecrets(p.text) != p.text {
			return "", errors.New("Vùng chọn không hợp lệ hoặc có dữ liệu nhạy cảm.")
		}
		if p.count {
			subject := "Vùng chọn"
			if p.document {
				subject = "Tài liệu"
			}
			return fmt.Sprintf("%s có %d từ và %d ký tự.", subject, len(strings.Fields(p.text)), len([]rune(p.text))), nil
		}
	}
	var file *output
	path := ""
	if p.name != "" {
		e := s.step(t, "Kiểm tra tên tệp", func(ctx context.Context) error {
			var err error
			file, err = prepare(s.Directory, p.name, p.replace)
			return err
		})
		if e != nil {
			return "", e
		}
		defer file.root.Close()
		if p.replace {
			if e = s.approve(t, "Ghi đè "+file.path+"\n\n"+p.text); e != nil {
				return "", e
			}
		}
		e = s.step(t, "Lưu và kiểm tra văn bản", func(ctx context.Context) error {
			return s.effect(t, ctx, "save", func() error {
				if p.replace {
					s.mu.Lock()
					allowed := t.allowed
					t.allowed = false
					s.mu.Unlock()
					if !allowed {
						return context.Canceled
					}
				}
				return file.write(ctx, p.text)
			})
		})
		if e != nil {
			return "", e
		}
		path = file.path
		msg = "Đã lưu và kiểm tra " + path + ". "
	}
	if p.open {
		e := s.step(t, "Mở "+native.Editor, func(ctx context.Context) error {
			if file != nil {
				if e := file.verify(p.text); e != nil {
					return e
				}
			}
			return s.effect(t, ctx, "launch", func() error { return s.Device.Launch(path) })
		})
		if e != nil {
			return msg, e
		}
		msg += "Đã mở " + native.Editor + "."
	}
	return msg, nil
}
