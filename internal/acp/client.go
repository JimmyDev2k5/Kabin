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
	"strings"
	"sync"
	"sync/atomic"
)

// Client speaks newline-delimited JSON-RPC 2.0 over stdio to an ACP agent.
type Client struct {
	runID   string
	agentID string

	stdin   io.WriteCloser
	writeMu sync.Mutex

	nextID  atomic.Int64
	pending sync.Map // string(id) -> chan RPCMessage

	broker   *PermissionBroker
	onUpdate func(SessionUpdateParams)
	onDiag   func(string)

	done chan struct{}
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
	c := &Client{
		runID:    runID,
		agentID:  agentID,
		stdin:    stdin,
		broker:   broker,
		onUpdate: onUpdate,
		onDiag:   onDiag,
		done:     make(chan struct{}),
	}
	go c.readLoop(ctx, stdout)
	return c
}

// Done returns a channel closed when the stdout read loop exits.
func (c *Client) Done() <-chan struct{} {
	return c.done
}

func (c *Client) readLoop(ctx context.Context, stdout io.Reader) {
	defer close(c.done)
	reader := bufio.NewReaderSize(stdout, 64*1024)

	for {
		lineBytes, err := reader.ReadBytes('\n')
		if len(lineBytes) > 0 {
			c.handleLine(ctx, lineBytes)
		}
		if err != nil {
			if !errors.Is(err, io.EOF) && c.onDiag != nil {
				c.onDiag(fmt.Sprintf("stdout read error: %v", err))
			}
			return
		}
	}
}

func (c *Client) handleLine(ctx context.Context, raw []byte) {
	trimmed := bytes.TrimSpace(raw)
	// Strip UTF-8 BOM if emitted by Windows CLIs.
	trimmed = bytes.TrimPrefix(trimmed, []byte{0xEF, 0xBB, 0xBF})
	if len(trimmed) == 0 {
		return
	}
	if trimmed[0] != '{' {
		if c.onDiag != nil {
			c.onDiag(string(trimmed))
		}
		return
	}

	var msg RPCMessage
	if err := json.Unmarshal(trimmed, &msg); err != nil {
		if c.onDiag != nil {
			c.onDiag(fmt.Sprintf("invalid json-rpc line: %s", string(trimmed)))
		}
		return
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
		if c.onUpdate != nil {
			var params SessionUpdateParams
			if err := json.Unmarshal(msg.Params, &params); err == nil {
				c.onUpdate(params)
			}
		}
	case "session/request_permission":
		// Decouple permission wait from readLoop so stdout reading never stalls.
		go c.handlePermissionRequest(ctx, msg)
	default:
		if c.onDiag != nil && msg.Method != "" {
			c.onDiag(fmt.Sprintf("unhandled method %s", msg.Method))
		}
	}
}

func (c *Client) handlePermissionRequest(ctx context.Context, msg RPCMessage) {
	var params PermissionRequestParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		_ = c.sendErrorResponse(msg.ID, -32602, "invalid permission params")
		return
	}

	reqID := fmt.Sprintf("%s-%s-%d", c.runID, c.agentID, c.nextID.Add(1))
	if msg.ID != nil {
		reqID = strings.Trim(string(*msg.ID), `"`)
	}

	decision := DecisionDeny
	if c.broker != nil {
		var err error
		decision, err = c.broker.EvaluateOrRequest(ctx, PendingPermission{
			ID:         reqID,
			RunID:      c.runID,
			AgentID:    c.agentID,
			SessionID:  params.SessionID,
			ToolClass:  params.ToolClass,
			TargetPath: params.TargetPath,
			Command:    params.Command,
			Title:      params.Title,
		})
		if err != nil {
			_ = c.sendErrorResponse(msg.ID, -32000, err.Error())
			return
		}
	}

	_ = c.sendResultResponse(msg.ID, map[string]any{
		"outcome": map[string]any{
			"decision": string(decision),
		},
	})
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
			return fmt.Errorf("rpc error %d: %s", resp.Error.Code, resp.Error.Message)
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
	return c.Call(ctx, "initialize", InitializeParams{
		ProtocolVersion: 1,
		ClientInfo:      ClientInfo{Name: "kabin", Version: "0.1.0"},
	}, nil)
}

// NewSession starts a new ACP session in cwd and returns its session ID.
func (c *Client) NewSession(ctx context.Context, cwd string) (string, error) {
	var res SessionNewResult
	if err := c.Call(ctx, "session/new", SessionNewParams{Cwd: cwd}, &res); err != nil {
		return "", err
	}
	return res.SessionID, nil
}

// Prompt sends a prompt turn to sessionID.
func (c *Client) Prompt(ctx context.Context, sessionID, text string) error {
	return c.Call(ctx, "session/prompt", SessionPromptParams{
		SessionID: sessionID,
		Prompt:    []ContentBlock{{Type: "text", Text: text}},
	}, nil)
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
	if _, err := c.stdin.Write(append(b, '\n')); err != nil {
		return fmt.Errorf("write acp stdin: %w", err)
	}
	return nil
}
