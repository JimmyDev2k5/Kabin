package acp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
	"sync/atomic"
)

// Client speaks newline-delimited JSON-RPC 2.0 over stdio to an ACP agent.
type Client struct {
	guard   *plannerGuard
	agentID string

	stdin   io.WriteCloser
	writeMu sync.Mutex

	nextID  atomic.Int64
	pending sync.Map // string(id) -> chan RPCMessage

	turnMu   sync.RWMutex
	turn     clientTurn
	configMu sync.RWMutex
	config   SessionNewResult
	images   bool

	done chan struct{}
}

type clientTurn struct {
	ctx      context.Context
	runID    string
	broker   *PermissionBroker
	onUpdate func(SessionUpdateParams)
	onDiag   func(string)
}

// NewClient constructs an ACP client and starts its background stdout read loop.
func NewClient(
	ctx context.Context,
	runID, agentID string,
	stdin io.WriteCloser,
	stdout io.Reader,
	broker *PermissionBroker,
	onUpdate func(SessionUpdateParams),
	onDiag func(string),
) *Client {
	return makeClient(ctx, runID, agentID, stdin, stdout, broker, onUpdate, onDiag, nil)
}
func makeClient(ctx context.Context, runID, agentID string, stdin io.WriteCloser, stdout io.Reader, broker *PermissionBroker, onUpdate func(SessionUpdateParams), onDiag func(string), guard *plannerGuard) *Client {
	c := &Client{
		agentID: agentID, guard: guard,
		stdin: stdin,
		turn:  clientTurn{ctx, runID, broker, onUpdate, onDiag},
		done:  make(chan struct{}),
	}
	go c.readLoop(stdout)
	return c
}

// BindTurn routes messages and permission requests from this persistent session to its current run.
func (c *Client) BindTurn(ctx context.Context, runID string, broker *PermissionBroker, update func(SessionUpdateParams), diag func(string)) {
	c.turnMu.Lock()
	c.turn = clientTurn{ctx, runID, broker, update, diag}
	c.turnMu.Unlock()
}

func (c *Client) currentTurn() clientTurn {
	c.turnMu.RLock()
	defer c.turnMu.RUnlock()
	return c.turn
}

// Done returns a channel closed when the stdout read loop exits.
func (c *Client) Done() <-chan struct{} {
	return c.done
}

func (c *Client) readLoop(stdout io.Reader) {
	defer close(c.done)
	if c.guard != nil {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 1<<20)
		for scanner.Scan() {
			c.handleLine(scanner.Bytes())
		}
		if scanner.Err() != nil {
			c.guard.fail()
		}
		return
	}
	reader := bufio.NewReaderSize(stdout, 64*1024)

	for {
		lineBytes, err := reader.ReadBytes('\n')
		if len(lineBytes) > 0 {
			c.handleLine(lineBytes)
		}
		if err != nil {
			if diag := c.currentTurn().onDiag; !errors.Is(err, io.EOF) && diag != nil {
				diag(fmt.Sprintf("stdout read error: %v", err))
			}
			return
		}
	}
}

func (c *Client) handleLine(raw []byte) {
	turn := c.currentTurn()
	trimmed := bytes.TrimSpace(raw)
	// Strip UTF-8 BOM if emitted by Windows CLIs.
	trimmed = bytes.TrimPrefix(trimmed, []byte{0xEF, 0xBB, 0xBF})
	if len(trimmed) == 0 {
		return
	}
	if trimmed[0] != '{' {
		if c.guard != nil {
			c.guard.fail()
			return
		}
		if turn.onDiag != nil {
			turn.onDiag(string(trimmed))
		}
		return
	}

	var msg RPCMessage
	if err := json.Unmarshal(trimmed, &msg); err != nil {
		if c.guard != nil {
			c.guard.fail()
			return
		}
		if turn.onDiag != nil {
			turn.onDiag(fmt.Sprintf("invalid json-rpc line: %s", string(trimmed)))
		}
		return
	}

	if g := c.guard; g != nil {
		if msg.JSONRPC != "2.0" || (msg.Method != "" && (msg.Error != nil || len(msg.Result) > 0)) {
			g.fail()
			return
		}
		if msg.ID != nil && msg.Method == "" {
			if _, ok := c.pending.Load(string(*msg.ID)); !ok || len(msg.Result) == 0 || msg.Error != nil || len(msg.Params) > 0 || !g.response(string(*msg.ID)) {
				g.fail()
				return
			}
		} else {
			if !g.update(msg) {
				g.fail()
			}
			return
		}
	}
	// Response to an outbound request.
	if msg.ID != nil && msg.Method == "" {
		key := string(*msg.ID)
		if chAny, ok := c.pending.LoadAndDelete(key); ok {
			ch := chAny.(chan RPCMessage)
			ch <- msg
		}
		return
	}

	// Inbound notification or server-initiated request.
	switch msg.Method {
	case "session/update":
		if turn.ctx.Err() == nil {
			var params SessionUpdateParams
			if err := json.Unmarshal(msg.Params, &params); err == nil {
				c.updateConfig(params.Update)
				if turn.onUpdate != nil {
					turn.onUpdate(params)
				}
			}
		}
	case "session/request_permission":
		// Decouple permission wait from readLoop so stdout reading never stalls.
		go c.handlePermissionRequest(turn, msg)
	default:
		if turn.onDiag != nil && msg.Method != "" {
			turn.onDiag(fmt.Sprintf("unhandled method %s", msg.Method))
		}
	}
}

func (c *Client) handlePermissionRequest(turn clientTurn, msg RPCMessage) {
	var params PermissionRequestParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = c.sendErrorResponse(msg.ID, -32602, "invalid permission params")
		return
	}

	reqID := fmt.Sprintf("%s-%s-%d", turn.runID, c.agentID, c.nextID.Add(1))
	req, standard := params.pending(reqID, turn.runID, c.agentID)
	if standard && (params.ToolCall == nil || params.ToolCall.ID == "" || len(params.Options) == 0) {
		_ = c.sendErrorResponse(msg.ID, -32602, "invalid ACP permission options")
		return
	}

	decision := DecisionDeny
	if turn.broker != nil {
		var err error
		decision, err = turn.broker.EvaluateOrRequest(turn.ctx, req)
		if err != nil {
			if !standard || turn.ctx.Err() == nil {
				_ = c.sendErrorResponse(msg.ID, -32000, err.Error())
				return
			}
		}
	}

	outcome := map[string]string{"decision": string(decision)}
	if standard {
		outcome = map[string]string{"outcome": "cancelled"}
		kind := "reject_once"
		if decision == DecisionAllowOnce {
			kind = "allow_once"
		}
		if id := params.optionID(kind); id != "" && turn.ctx.Err() == nil {
			outcome = map[string]string{"outcome": "selected", "optionId": id}
		}
	}
	_ = c.sendResultResponse(msg.ID, map[string]any{"outcome": outcome})
}

// Call sends a JSON-RPC request and waits for its response or ctx cancellation.
func (c *Client) Call(ctx context.Context, method string, params any, resultOut any) error {
	idNum := c.nextID.Add(1)
	rawID := json.RawMessage(strconv.FormatInt(idNum, 10))
	key := string(rawID)

	respCh := make(chan RPCMessage, 1)
	c.pending.Store(key, respCh)
	defer c.pending.Delete(key)

	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("marshal params: %w", err)
		}
		rawParams = b
	}

	if err := c.writeMessage(RPCMessage{
		JSONRPC: "2.0",
		ID:      &rawID,
		Method:  method,
		Params:  rawParams,
	}); err != nil {
		return err
	}

	select {
	case resp := <-respCh:
		if resp.Error != nil {
			return resp.Error
		}
		if resultOut != nil && len(resp.Result) > 0 {
			if err := json.Unmarshal(resp.Result, resultOut); err != nil {
				return fmt.Errorf("unmarshal result: %w", err)
			}
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return fmt.Errorf("acp stdout closed before response for %s", method)
	}
}

// Initialize performs the ACP initialize handshake.
func (c *Client) Initialize(ctx context.Context) error {
	var result struct {
		AgentCapabilities struct {
			PromptCapabilities struct {
				Image bool `json:"image"`
			} `json:"promptCapabilities"`
		} `json:"agentCapabilities"`
	}
	err := c.Call(ctx, "initialize", InitializeParams{
		ProtocolVersion: 1,
		ClientInfo:      ClientInfo{Name: "kabin", Version: "0.1.0"},
	}, &result)
	if err == nil {
		c.images = result.AgentCapabilities.PromptCapabilities.Image
	}
	return err
}

// NewSession starts a new ACP session in cwd and returns its session ID.
func (c *Client) NewSession(ctx context.Context, cwd string) (string, error) {
	var res SessionNewResult
	if err := c.Call(ctx, "session/new", SessionNewParams{Cwd: cwd, MCPServers: []any{}}, &res); err != nil {
		return "", err
	}
	c.configMu.Lock()
	c.config = res
	c.configMu.Unlock()
	return res.SessionID, nil
}

// Prompt sends a prompt turn to sessionID.
func (c *Client) Prompt(ctx context.Context, sessionID, text string) error {
	return c.PromptContent(ctx, sessionID, []ContentBlock{{Type: "text", Text: text}})
}

func (c *Client) PromptContent(ctx context.Context, sessionID string, content []ContentBlock) error {
	var result struct {
		StopReason string `json:"stopReason"`
	}
	err := c.Call(ctx, "session/prompt", SessionPromptParams{
		SessionID: sessionID,
		Prompt:    content,
	}, &result)
	if err == nil && result.StopReason != "" && result.StopReason != "end_turn" {
		return fmt.Errorf("agent stopped: %s", result.StopReason)
	}
	return err
}

// Cancel sends a session/cancel notification.
func (c *Client) Cancel(sessionID string) error {
	b, err := json.Marshal(SessionCancelParams{SessionID: sessionID})
	if err != nil {
		return err
	}
	return c.writeMessage(RPCMessage{
		JSONRPC: "2.0",
		Method:  "session/cancel",
		Params:  b,
	})
}

func (c *Client) sendResultResponse(id *json.RawMessage, result any) error {
	if id == nil {
		return nil
	}
	b, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return c.writeMessage(RPCMessage{
		JSONRPC: "2.0",
		ID:      id,
		Result:  b,
	})
}

func (c *Client) sendErrorResponse(id *json.RawMessage, code int, message string) error {
	if id == nil {
		return nil
	}
	return c.writeMessage(RPCMessage{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: message},
	})
}

func (c *Client) writeMessage(msg RPCMessage) error {
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.guard != nil {
		c.guard.mu.Lock()
		defer c.guard.mu.Unlock()
		if c.guard.failed || c.guard.outstanding != "" || msg.ID == nil || c.currentTurn().ctx.Err() != nil {
			return ErrPlanner
		}
		c.guard.asking = msg.Method == "session/prompt"
		if c.guard.asking && c.guard.session == "" {
			return ErrPlanner
		}
		c.guard.outstanding = string(*msg.ID)
	}
	if _, err := c.stdin.Write(append(b, '\n')); err != nil {
		return fmt.Errorf("write acp stdin: %w", err)
	}
	return nil
}
