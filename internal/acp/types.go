package acp

import (
	"encoding/json"
	"fmt"
)

// PermissionDecision represents the user's or policy's choice for an ACP permission prompt.
type PermissionDecision string

const (
	DecisionAllowOnce    PermissionDecision = "AllowOnce"
	DecisionAllowSession PermissionDecision = "AllowSession"
	DecisionDeny         PermissionDecision = "Deny"
)

// CapabilityPreset defines the auto-approval policy for a run.
type CapabilityPreset string

const (
	PresetAskAll        CapabilityPreset = "ask_all"
	PresetWorktreeEdits CapabilityPreset = "worktree_edits"
)

// RPCError represents a JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("rpc error %d: %s", e.Code, e.Message)
}

// RPCMessage represents a JSON-RPC 2.0 request, notification, or response.
type RPCMessage struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  json.RawMessage  `json:"result,omitempty"`
	Error   *RPCError        `json:"error,omitempty"`
}

// ClientInfo identifies Kabin during ACP initialize.
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitializeParams is sent on ACP initialize.
type InitializeParams struct {
	ProtocolVersion int            `json:"protocolVersion"`
	ClientInfo      ClientInfo     `json:"clientInfo"`
	Capabilities    map[string]any `json:"capabilities,omitempty"`
}

// SessionNewParams creates a new ACP session inside a working directory.
type SessionNewParams struct {
	Cwd        string `json:"cwd"`
	MCPServers []any  `json:"mcpServers"`
}

// SessionNewResult is returned by session/new.
type SessionNewResult struct {
	Modes struct {
		Current string `json:"currentModeId"`
	} `json:"modes"`
	SessionID     string                `json:"sessionId"`
	ConfigOptions []sessionConfigOption `json:"configOptions"`
	Models        sessionModels         `json:"models"`
}

// ContentBlock represents a prompt content item.
type ContentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	Data     string `json:"data,omitempty"`
}

// SessionPromptParams sends a prompt turn to an ACP session.
type SessionPromptParams struct {
	SessionID string         `json:"sessionId"`
	Prompt    []ContentBlock `json:"prompt"`
}

// SessionCancelParams cancels an active ACP turn.
type SessionCancelParams struct {
	SessionID string `json:"sessionId"`
}

// SessionUpdateParams carries streaming updates from the agent.
type SessionUpdateParams struct {
	SessionID string          `json:"sessionId"`
	Update    json.RawMessage `json:"update"`
}

// PermissionRequestParams carries an incoming session/request_permission call.
type PermissionRequestParams struct {
	SessionID  string              `json:"sessionId"`
	ToolClass  string              `json:"toolClass"`
	TargetPath string              `json:"targetPath,omitempty"`
	Command    string              `json:"command,omitempty"`
	Title      string              `json:"title,omitempty"`
	ToolCall   *permissionToolCall `json:"toolCall,omitempty"`
	Options    []permissionOption  `json:"options,omitempty"`
}

type permissionToolCall struct {
	ID        string          `json:"toolCallId"`
	Kind      string          `json:"kind"`
	Title     string          `json:"title"`
	RawInput  json.RawMessage `json:"rawInput"`
	Locations []struct {
		Path string `json:"path"`
	} `json:"locations"`
}

type permissionOption struct {
	ID   string `json:"optionId"`
	Kind string `json:"kind"`
}

type permissionMode string

const (
	permissionOnce permissionMode = "once"
	permissionDeny permissionMode = "deny"
)

// PendingPermission represents a permission prompt awaiting user resolution.
type PendingPermission struct {
	ID         string         `json:"id"`
	RunID      string         `json:"runId"`
	AgentID    string         `json:"agentId"`
	SessionID  string         `json:"sessionId"`
	ToolClass  string         `json:"toolClass"`
	TargetPath string         `json:"targetPath,omitempty"`
	Command    string         `json:"command,omitempty"`
	Title      string         `json:"title,omitempty"`
	Mode       permissionMode `json:"mode,omitempty"`
}
