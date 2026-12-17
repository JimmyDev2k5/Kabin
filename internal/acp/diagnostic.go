//go:build kabin_probe || kabin_acp_trial

package acp

import (
	"context"
	"kabin/internal/drivers"
)

// SyntheticPlanOnce is linked only for synthetic ACP interoperability tests.
func SyntheticPlanOnce(ctx context.Context, cli string, cmd drivers.AgentCommand, want PromptSelection, prompt string) (string, error) {
	return guardedPrompt(ctx, cli, cmd, want, prompt, true)
}
