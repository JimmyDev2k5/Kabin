package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync/atomic"

	"kabin/internal/acp"
)

// AskContentDemo runs one text handoff through the signed-in Antigravity CLI.
func (c *Coordinator) AskContentDemo(ctx context.Context, prompt string) (string, error) {
	const cliID = "agy"
	command, err := c.drivers.LaunchCommand(cliID)
	if err != nil {
		return "", err
	}
	command.Args = append(slices.Clone(command.Args), "--include-default-customizations=false")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	const maxReply = 24_576
	var rejected atomic.Bool
	var response strings.Builder // Written on the ACP read loop and read after it exits.
	onUpdate := func(update acp.SessionUpdateParams) {
		var message struct {
			Type    string           `json:"sessionUpdate"`
			Content acp.ContentBlock `json:"content"`
		}
		if json.Unmarshal(update.Update, &message) != nil {
			return
		}
		if message.Type == "tool_call" || message.Type == "tool_call_update" {
			rejected.Store(true)
			cancel()
			return
		}
		if message.Type == "agent_message_chunk" && message.Content.Type == "text" {
			if response.Len()+len(message.Content.Text) > maxReply {
				rejected.Store(true)
				cancel()
				return
			}
			response.WriteString(message.Content.Text)
		}
	}
	err = acp.RunTemporarySession(ctx, cliID, command, onUpdate, func(client *acp.Client, sessionID string) error {
		return client.Prompt(ctx, sessionID, prompt)
	}, "GEMINI_API_KEY", "GOOGLE_API_KEY")
	if rejected.Load() {
		return "", errors.New("unexpected tool call or reply size from editorial agent")
	}
	if err != nil {
		return "", err
	}
	return response.String(), nil
}
