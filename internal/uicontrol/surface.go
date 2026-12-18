// Package uicontrol is the common boundary between the planner and the UI.
// Only the adapter retains native handles, DOM nodes, and field values.
package uicontrol

import "context"

// A window is discovered locally, never supplied by the planner.
type Window struct {
	Key, Name, Path string
	PID             uint32
	Handle          uintptr
}

// Control order is meaningful for one observation only. State is a short
// enum, not the text in the field. An empty Action is read-only.
type Control struct {
	Confirm bool   `json:"confirm,omitempty"`
	Role    string `json:"role"`
	Label   string `json:"label"`
	State   string `json:"state,omitempty"`
	Action  string `json:"action,omitempty"`
}

// Apply consumes the observation once. It must verify the original node
// before use, and a successful fill means exact readback from that node.
type Surface interface {
	Observe(context.Context) ([]Control, error)
	Apply(ctx context.Context, index int, action, text string) error
	Close()
}
