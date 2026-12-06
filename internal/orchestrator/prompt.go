package orchestrator

import (
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"sync/atomic"
)

const kabinInstructions = `You are a coding assistant running inside Kabin. If asked about your identity, say which agent is connected through Kabin. Only name the underlying model if you know it. Reply in the user's language.
Your working directory is the selected project's isolated Git worktree. For questions about the project, inspect its README, manifests, and relevant source before answering. Prefer the agent's file and search tools. Keep edits inside the worktree and make them only when requested.
Respect tool and permission outcomes. If a tool fails or permission is denied, explain what happened and finish with whatever you were able to verify. Always send a short text response, even after using a tool.`

const windowsInstructions = `This workspace runs on Windows. If a shell is needed, use native PowerShell commands and Windows paths. Do not assume Bash or WSL is available.`

func setupPrompt(agentName, message string) string {
	setup := kabinInstructions + "\nConnected agent: " + agentName + "."
	if runtime.GOOS == "windows" {
		setup += "\n" + windowsInstructions
	}
	return setup + "\n\n" + message
}

var errToolWithoutReply = errors.New("a tool failed and the agent ended without a text reply")

type promptOutput struct {
	hasText    atomic.Bool
	toolFailed atomic.Bool
}

func (p *promptOutput) observe(raw json.RawMessage) {
	var update struct {
		Type    string          `json:"sessionUpdate"`
		Status  string          `json:"status"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &update) != nil {
		return
	}
	switch update.Type {
	case "agent_message_chunk":
		var content struct {
			Text string `json:"text"`
		}
		if !p.hasText.Load() && json.Unmarshal(update.Content, &content) == nil && strings.TrimSpace(content.Text) != "" {
			p.hasText.Store(true)
		}
	case "tool_call", "tool_call_update":
		if update.Status == "failed" {
			p.toolFailed.Store(true)
		}
	}
}

func (p *promptOutput) err() error {
	if p.toolFailed.Load() && !p.hasText.Load() {
		return errToolWithoutReply
	}
	return nil
}
