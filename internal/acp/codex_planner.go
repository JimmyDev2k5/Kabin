package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"kabin/internal/drivers"
	"kabin/internal/winproc"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The private ACP adapter implements only initialize, session/new and one
// text prompt. The regular coding adapter and approval broker are never used.
var disabled = []string{"apps", "shell_tool", "unified_exec", "shell_snapshot", "multi_agent", "js_repl", "plugins", "hooks", "code_mode"}
var extensionSection = regexp.MustCompile(`(?m)^\s*\[(plugins|mcp_servers)\."?([A-Za-z0-9_@-]{1,120})"?\]`)
var safeSelector = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,95}$`)

func codexArgs(home, dir string, want PromptSelection) ([]string, error) {
	if !safeSelector.MatchString(want.Model) || !safeSelector.MatchString(want.Effort) {
		return nil, ErrPlanner
	}
	args := []string{"app-server", "--stdio"}
	option := func(key, value string) { args = append(args, "-c", key+"="+strconv.Quote(value)) }
	option("sandbox_mode", "read-only")
	option("approval_policy", "never")
	option("web_search", "disabled")
	option("history.persistence", "none")
	option("sqlite_home", dir)
	option("log_dir", dir)
	option("model_provider", "openai")
	option("model_reasoning_effort", want.Effort)
	args = append(args, "-c", "notify=[]")
	for _, flag := range disabled {
		args = append(args, "--disable", flag)
	}
	// Disable named extensions before startup. Independently check the complete
	// effective configuration, including entries not recognized by this parser.
	path := filepath.Join(home, ".codex", "config.toml")
	if st, e := os.Lstat(path); e == nil {
		if !st.Mode().IsRegular() || st.Size() > 1<<20 {
			return nil, ErrPlanner
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			return nil, ErrPlanner
		}
		for _, m := range extensionSection.FindAllSubmatch(raw, -1) {
			args = append(args, "-c", string(m[1])+"."+string(m[2])+".enabled=false")
		}
	} else if !os.IsNotExist(e) {
		return nil, ErrPlanner
	}
	return args, nil
}

func CodexPlanOnce(ctx context.Context, cli string, cmd drivers.AgentCommand, want PromptSelection, prompt string) (string, error) {
	if cli != "codex" || len(cmd.Args) != 0 || len(cmd.Env) != 0 || len(prompt) > 70000 {
		return "", ErrPlanner
	}
	return planWith(ctx, cli, want, prompt, false, func(ctx context.Context, g *plannerGuard, use func(*Client, string) error) error {
		return isolatedCodex(ctx, cmd.Program, want, g, use)
	})
}

func isolatedCodex(ctx context.Context, exe string, want PromptSelection, g *plannerGuard, use func(*Client, string) error) (err error) {
	tmp, e := os.MkdirTemp("", "kabin-plan-")
	if e != nil {
		return ErrPlanner
	}
	defer func() {
		if os.RemoveAll(tmp) != nil {
			err = ErrPlanner
		}
	}()
	dir, e := filepath.EvalSymlinks(tmp)
	if e != nil {
		return ErrPlanner
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return ErrPlanner
	}
	args, e := codexArgs(home, dir, want)
	if e != nil {
		return e
	}
	group, e := winproc.NewPlannerGroup()
	if e != nil {
		return ErrPlanner
	}
	defer group.Close()
	sp, e := winproc.SpawnPlanner(ctx, exe, args, dir, home, group)
	if e != nil {
		return ErrPlanner
	}
	left, right := net.Pipe()
	shutdown := func() { right.Close(); group.Close() }
	stop := context.AfterFunc(ctx, shutdown)
	defer stop()
	drained := make(chan struct{})
	go func() { defer close(drained); _, _ = io.Copy(io.Discard, sp.Stderr) }()
	backend := newPlanServer(sp.Stdout, sp.Stdin)
	client := makeClient(ctx, "plan", "codex", left, left, nil, nil, nil, g)
	finished := make(chan error, 1)
	go func() { defer right.Close(); finished <- backend.serve(right, dir, want) }()
	defer func() {
		shutdown()
		if _, waitErr := sp.Wait(); waitErr != nil {
			err = ErrPlanner
		}
		sp.Stdin.Close()
		sp.Stdout.Close()
		sp.Stderr.Close()
		<-drained
		<-client.Done()
		left.Close()
		if <-finished != nil {
			err = ErrPlanner
		}
	}()
	if client.Initialize(ctx) != nil {
		return ErrPlanner
	}
	id, e := client.NewSession(ctx, dir)
	if e != nil {
		return ErrPlanner
	}
	return use(client, id)
}

type object = map[string]any
type planServer struct {
	in           *bufio.Scanner
	out          *json.Encoder
	seq          int
	thread, turn string
}

func newPlanServer(r io.Reader, w io.Writer) *planServer {
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 65536), 1<<20)
	return &planServer{in: scan, out: json.NewEncoder(w)}
}
func (s *planServer) serve(conn net.Conn, dir string, want PromptSelection) error {
	enc := json.NewEncoder(conn)
	dec := json.NewDecoder(conn)
	for _, name := range []string{"initialize", "session/new", "session/prompt"} {
		var m RPCMessage
		if dec.Decode(&m) != nil || m.ID == nil || m.Method != name {
			return ErrPlanner
		}
		var result any
		switch name {
		case "initialize":
			if _, e := s.request("initialize", object{"clientInfo": object{"name": "kabin", "version": "1"}, "capabilities": object{"experimentalApi": true}}); e != nil {
				return e
			}
			if e := s.out.Encode(object{"jsonrpc": "2.0", "method": "initialized"}); e != nil {
				return e
			}
			result = object{"protocolVersion": 1}
		case "session/new":
			var e error
			result, e = s.begin(dir, want)
			if e != nil {
				return e
			}
		case "session/prompt":
			var p SessionPromptParams
			if json.Unmarshal(m.Params, &p) != nil || p.SessionID != s.thread || len(p.Prompt) != 1 || p.Prompt[0].Type != "text" {
				return ErrPlanner
			}
			text, e := s.prompt(p.Prompt[0].Text)
			if e != nil {
				return e
			}
			update := object{"sessionUpdate": "agent_message_chunk", "content": ContentBlock{Type: "text", Text: text}}
			if enc.Encode(object{"jsonrpc": "2.0", "method": "session/update", "params": object{"sessionId": s.thread, "update": update}}) != nil {
				return ErrPlanner
			}
			result = object{"stopReason": "end_turn"}
		}
		if enc.Encode(object{"jsonrpc": "2.0", "id": m.ID, "result": result}) != nil {
			return ErrPlanner
		}
	}
	return nil
}

type serverFrame struct {
	ID            *int
	Method        string
	Result, Error json.RawMessage
	Params        struct {
		ThreadID, TurnID, ItemID string
		Thread                   struct{ ID string }
		Turn                     struct{ ID, Status string }
		Item                     struct{ ID, Type, Text string }
	}
}

func (s *planServer) read() (serverFrame, error) {
	var m serverFrame
	if !s.in.Scan() || json.Unmarshal(s.in.Bytes(), &m) != nil || len(m.Error) != 0 {
		return m, ErrPlanner
	}
	return m, nil
}
func (s *planServer) request(method string, params object) (json.RawMessage, error) {
	s.seq++
	if s.out.Encode(object{"jsonrpc": "2.0", "id": s.seq, "method": method, "params": params}) != nil {
		return nil, ErrPlanner
	}
	for i := 0; i < 40; i++ {
		m, e := s.read()
		if e != nil {
			return nil, e
		}
		if m.ID != nil {
			if *m.ID != s.seq || m.Method != "" || len(m.Result) == 0 {
				return nil, ErrPlanner
			}
			return m.Result, nil
		}
		switch m.Method {
		case "remoteControl/status/changed", "account/updated", "account/rateLimits/updated":
		case "thread/started":
			if s.thread == "" || m.Params.Thread.ID != s.thread {
				return nil, ErrPlanner
			}
		case "thread/status/changed":
			if s.thread == "" || m.Params.ThreadID != s.thread {
				return nil, ErrPlanner
			}
		default:
			return nil, ErrPlanner
		}
	}
	return nil, ErrPlanner
}
func (s *planServer) begin(dir string, want PromptSelection) (object, error) {
	raw, e := s.request("config/read", object{"cwd": dir})
	if e != nil || !validPlanConfig(raw, dir) {
		return nil, errors.New("configuration denied")
	}
	raw, e = s.request("thread/start", object{"cwd": dir, "ephemeral": true, "approvalPolicy": "never", "sandbox": "read-only", "model": want.Model, "environments": []string{}, "dynamicTools": []string{}, "selectedCapabilityRoots": []string{}})
	var t struct {
		Thread struct {
			ID        string
			Ephemeral bool
		}
		Model, ModelProvider, ReasoningEffort, Cwd, ApprovalPolicy string
		Sandbox                                                    struct {
			Type          string
			NetworkAccess *bool
		}
		InstructionSources []string
	}
	if e != nil || json.Unmarshal(raw, &t) != nil || t.Thread.ID == "" || !t.Thread.Ephemeral || t.ModelProvider != "openai" || t.Model != want.Model || t.ReasoningEffort != want.Effort || t.Cwd != dir || t.ApprovalPolicy != "never" || t.Sandbox.Type != "readOnly" || t.Sandbox.NetworkAccess == nil || *t.Sandbox.NetworkAccess || len(t.InstructionSources) > 0 {
		return nil, ErrPlanner
	}
	s.thread = t.Thread.ID
	raw, e = s.request("mcpServerStatus/list", object{})
	var servers struct {
		Data []struct {
			Tools                        map[string]json.RawMessage
			Resources, ResourceTemplates []json.RawMessage
		}
		NextCursor *string
	}
	if e != nil || json.Unmarshal(raw, &servers) != nil || servers.Data == nil || servers.NextCursor != nil {
		return nil, ErrPlanner
	}
	for _, d := range servers.Data {
		if len(d.Tools)+len(d.Resources)+len(d.ResourceTemplates) > 0 {
			return nil, ErrPlanner
		}
	}
	return object{"sessionId": s.thread, "modes": object{"currentModeId": "read-only"}, "models": object{"currentModelId": t.Model}, "configOptions": []object{
		{"id": "model", "type": "select", "category": "model", "currentValue": t.Model},
		{"id": "effort", "type": "select", "category": "thought_level", "currentValue": t.ReasoningEffort},
	}}, nil
}
func validPlanConfig(raw json.RawMessage, dir string) bool {
	var response struct{ Config map[string]json.RawMessage }
	if json.Unmarshal(raw, &response) != nil {
		return false
	}
	cfg := response.Config
	for _, k := range []string{"openai_base_url", "model_instructions_file", "instructions", "developer_instructions", "experimental_thread_store_endpoint", "profile", "hooks", "browser_use", "computer_use"} {
		if v := cfg[k]; len(v) > 0 && string(v) != "null" {
			return false
		}
	}
	for k, want := range map[string]string{"sandbox_mode": "read-only", "web_search": "disabled", "approval_policy": "never", "model_provider": "openai", "sqlite_home": dir, "log_dir": dir} {
		var got string
		if json.Unmarshal(cfg[k], &got) != nil || got != want {
			return false
		}
	}
	var flags map[string]json.RawMessage
	if json.Unmarshal(cfg["features"], &flags) != nil {
		return false
	}
	for _, key := range disabled {
		if string(flags[key]) != "false" {
			return false
		}
	}
	for _, k := range []string{"plugins", "mcp_servers"} {
		var extensions map[string]struct{ Enabled *bool }
		if json.Unmarshal(cfg[k], &extensions) != nil {
			return false
		}
		for _, v := range extensions {
			if v.Enabled == nil || *v.Enabled {
				return false
			}
		}
	}
	return string(cfg["notify"]) == "[]" && string(cfg["model_providers"]) == "{}"
}

func (s *planServer) prompt(text string) (string, error) {
	raw, e := s.request("turn/start", object{"threadId": s.thread, "environments": []string{}, "input": []object{{"type": "text", "text": text}}})
	var ack struct{ Turn struct{ ID string } }
	if e != nil || json.Unmarshal(raw, &ack) != nil || ack.Turn.ID == "" {
		return "", ErrPlanner
	}
	s.turn = ack.Turn.ID
	var answer, active, kind string
	started := false
	for i := 0; i < 4096; i++ {
		m, e := s.read()
		if e != nil || m.ID != nil {
			return "", ErrPlanner
		}
		p := m.Params
		if p.ThreadID != "" && p.ThreadID != s.thread || p.TurnID != "" && p.TurnID != s.turn {
			return "", ErrPlanner
		}
		switch m.Method {
		case "account/updated", "account/rateLimits/updated", "thread/status/changed", "turn/moderationMetadata", "thread/tokenUsage/updated":
		case "turn/started":
			if started || p.Turn.ID != s.turn || p.ThreadID != s.thread {
				return "", ErrPlanner
			}
			started = true
		case "item/started", "item/completed":
			if !started || p.Item.ID == "" || p.ThreadID != s.thread || p.TurnID != s.turn {
				return "", ErrPlanner
			}
			switch p.Item.Type {
			case "userMessage", "agentMessage", "reasoning":
			default:
				return "", ErrPlanner
			}
			if m.Method == "item/started" {
				if active != "" {
					return "", ErrPlanner
				}
				active = p.Item.ID
				kind = p.Item.Type
			} else {
				if active != p.Item.ID || kind != p.Item.Type {
					return "", ErrPlanner
				}
				active = ""
				if kind == "agentMessage" {
					if answer != "" || len(p.Item.Text) > 16384 {
						return "", ErrPlanner
					}
					answer = p.Item.Text
				}
			}
		case "item/agentMessage/delta", "item/reasoning/summaryTextDelta", "item/reasoning/summaryPartAdded", "item/reasoning/textDelta":
			if p.ItemID != active || active == "" || p.TurnID != s.turn || p.ThreadID != s.thread {
				return "", ErrPlanner
			}
		case "turn/completed":
			if !started || p.ThreadID != s.thread || p.Turn.ID != s.turn || p.Turn.Status != "completed" || active != "" || strings.TrimSpace(answer) == "" {
				return "", ErrPlanner
			}
			return answer, nil
		default:
			return "", ErrPlanner
		}
	}
	return "", ErrPlanner
}
