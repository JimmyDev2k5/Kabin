package acp

import (
	"context"
	"encoding/json"
	"errors"
	"kabin/internal/drivers"
	"reflect"
	"strings"
	"sync"
)

var ErrPlanner = errors.New("ACP planner configuration or message rejected")

type plannerGuard struct {
	mu                   sync.Mutex
	session, outstanding string
	pinned               []sessionConfigOption
	failed, asking       bool
	diagnostic           bool
	cancel               context.CancelFunc
	text                 strings.Builder
}

// A response closes its input window on the reader thread, before waking
// the caller. A trailing text chunk can never extend a completed proposal.
func (g *plannerGuard) response(id string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if id == "" || id != g.outstanding || g.failed {
		return false
	}
	g.outstanding = ""
	g.asking = false
	return true
}
func (g *plannerGuard) fail() {
	g.mu.Lock()
	g.failed = true
	g.text.Reset()
	g.mu.Unlock()
	g.cancel()
}
func (g *plannerGuard) update(m RPCMessage) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	var p SessionUpdateParams
	if g.failed || m.ID != nil || m.Method != "session/update" || json.Unmarshal(m.Params, &p) != nil || p.SessionID == "" || g.session != "" && p.SessionID != g.session {
		return false
	}
	var u struct {
		Type    string                `json:"sessionUpdate"`
		Config  []sessionConfigOption `json:"configOptions"`
		Content ContentBlock          `json:"content"`
	}
	if json.Unmarshal(p.Update, &u) != nil {
		return false
	}
	// These notifications are observed only by the synthetic diagnostic.
	// Production sessions keep the strict two-message policy.
	if g.diagnostic && (u.Type == "session_info_update" || u.Type == "agent_thought_chunk" || u.Type == "usage_update" || u.Type == "available_commands_update") {
		return true
	}
	if g.session == "" {
		return false
	}
	switch u.Type {
	case "config_option_update":
		return len(g.pinned) > 0 && reflect.DeepEqual(u.Config, g.pinned)
	case "agent_message_chunk":
		if !g.asking || u.Content.Type != "text" || u.Content.MimeType != "" || u.Content.Data != "" || g.text.Len()+len(u.Content.Text) > 16384 {
			return false
		}
		g.text.WriteString(u.Content.Text)
		return true
	}
	return false
}
func effective(s SessionNewResult, want PromptSelection) bool {
	return matchesEffective(s, want, "")
}
func matchesEffective(s SessionNewResult, want PromptSelection, cli string) bool {
	if s.Modes.Current != "" && s.Modes.Current != "default" && s.Modes.Current != "read-only" {
		return false
	}

	model, effort := "", ""
	seen := map[string]bool{}
	for _, o := range s.ConfigOptions {
		if seen[o.ID] || o.ID == "" || len(o.Current) == 0 {
			return false
		}
		seen[o.ID] = true
		if o.ID == "mode" && o.Category == "mode" && s.Modes.Current != "" {
			var mode string
			if o.Type != "select" || json.Unmarshal(o.Current, &mode) != nil || mode != s.Modes.Current {
				return false
			}
			continue
		}
		if !matchesPromptOption(o, "model") && !matchesPromptOption(o, "effort") {
			return false
		}
		var v string
		if o.Type != "select" || json.Unmarshal(o.Current, &v) != nil || v == "" {
			return false
		}
		if matchesPromptOption(o, "model") {
			if model != "" || matchesPromptOption(o, "effort") {
				return false
			}
			model = v
		} else {
			if effort != "" {
				return false
			}
			effort = v
		}
	}
	if model == "" {
		model = s.Models.Current
	}
	if id := s.Models.Current; id != "" && id != model {
		// AGY reports the compound model-effort ID alongside two independent selectors.
		if cli != "agy" || effort == "" || id != model+"-"+effort {
			return false
		}
	}
	return model != "" && want.Model == model && want.Effort == effort
}

// PlanOnce never treats a successful setter or a UI cache entry as a model report.
// The caller must qualify the executable and confinement before passing live data.
func PlanOnce(parent context.Context, cli string, cmd drivers.AgentCommand, want PromptSelection, prompt string) (string, error) {
	return guardedPrompt(parent, cli, cmd, want, prompt, false)
}
func guardedPrompt(parent context.Context, cli string, cmd drivers.AgentCommand, want PromptSelection, prompt string, diagnostic bool) (string, error) {
	return planWith(parent, cli, want, prompt, diagnostic, func(ctx context.Context, g *plannerGuard, use func(*Client, string) error) error {
		return runTemporary(ctx, cli, cmd, nil, use, g, "GEMINI_API_KEY", "GOOGLE_API_KEY", "OPENAI_API_KEY", "ANTHROPIC_API_KEY")
	})
}

type planSession func(context.Context, *plannerGuard, func(*Client, string) error) error

func planWith(parent context.Context, cli string, want PromptSelection, prompt string, diagnostic bool, run planSession) (string, error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	g := &plannerGuard{cancel: cancel, diagnostic: diagnostic}
	err := run(ctx, g, func(c *Client, id string) error {
		c.configMu.RLock()
		s := c.config
		c.configMu.RUnlock()
		if id == "" {
			return ErrPlanner
		}
		if !matchesEffective(s, want, cli) {
			var err error
			s, err = configureEvidence(ctx, c, id, s, want, cli)
			if err != nil {
				return err
			}
		}
		if !matchesEffective(s, want, cli) {
			return ErrPlanner
		}
		g.mu.Lock()
		if g.failed {
			g.mu.Unlock()
			return ErrPlanner
		}
		g.session = id
		g.pinned = s.ConfigOptions
		g.asking = false
		g.mu.Unlock()
		if e := ctx.Err(); e != nil {
			return e
		}
		var result struct {
			Stop string `json:"stopReason"`
		}
		e := c.Call(ctx, "session/prompt", SessionPromptParams{SessionID: id, Prompt: []ContentBlock{{Type: "text", Text: prompt}}}, &result)
		g.mu.Lock()
		g.asking = false
		g.mu.Unlock()
		if e != nil {
			return e
		}
		if result.Stop != "end_turn" {
			return ErrPlanner
		}
		return nil
	})
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.failed || g.text.Len() == 0 || parent.Err() != nil {
		return "", ErrPlanner
	}
	if err != nil {
		return "", err
	}
	return g.text.String(), nil
}

// Require a fresh snapshot returned by the agent for each requested change.
// The unguarded prompt selector's local cache is deliberately not consulted.
func configureEvidence(ctx context.Context, c *Client, id string, s SessionNewResult, want PromptSelection, cli string) (SessionNewResult, error) {
	for _, change := range []struct{ kind, value string }{{"model", want.Model}, {"effort", want.Effort}} {
		if change.value == "" {
			continue
		}
		for i, o := range s.ConfigOptions {
			if !matchesPromptOption(o, change.kind) {
				continue
			}
			var current string
			if json.Unmarshal(o.Current, &current) != nil || o.Type != "select" {
				return s, ErrPlanner
			}
			if current == change.value {
				break
			}
			available := false
			for _, item := range o.Options {
				if item.Value == change.value {
					available = true
				}
				for _, v := range item.Group {
					if v.Value == change.value {
						available = true
					}
				}
			}
			if !available {
				return s, ErrPlanner
			}
			var result SessionNewResult
			if e := c.Call(ctx, "session/set_config_option", map[string]string{"sessionId": id, "configId": o.ID, "value": change.value}, &result); e != nil {
				return s, e
			}
			if len(result.ConfigOptions) != len(s.ConfigOptions) || result.SessionID != "" && result.SessionID != id {
				return s, ErrPlanner
			}
			for j, a := range result.ConfigOptions {
				b := s.ConfigOptions[j]
				if a.ID != b.ID || a.Type != b.Type || a.Category != b.Category || j != i && !reflect.DeepEqual(a.Current, b.Current) {
					return s, ErrPlanner
				}
			}
			var applied string
			if json.Unmarshal(result.ConfigOptions[i].Current, &applied) != nil || applied != change.value {
				return s, ErrPlanner
			}
			if result.Modes.Current != "" && result.Modes.Current != s.Modes.Current {
				return s, ErrPlanner
			}
			s.ConfigOptions = result.ConfigOptions
			s.Models = result.Models
			break
		}
	}
	if !matchesEffective(s, want, cli) {
		return s, ErrPlanner
	}
	return s, nil
}
