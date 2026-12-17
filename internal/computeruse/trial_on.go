//go:build kabin_acp_trial

package computeruse

import (
	"context"
	"kabin/internal/acp"
	"kabin/internal/drivers"
)

// SyntheticTrial has a single fixed task and no access to live observations.
// Construct the wire payload from scratch, never forward Chat or device data.
func SyntheticTrial(m *drivers.Manager) NextStep {
	if m == nil {
		return nil
	}
	return func(ctx context.Context, r Request, o Observation) (Proposal, error) {
		const text = "Hello Kabin"
		if !r.Explicit || r.Agent != "agy" || r.Prompt != "ACP demo" || o.Source != "" || o.Selection != "" || o.File != "" || o.Draft != "" && o.Draft != text {
			return Proposal{}, ErrProfile
		}
		if r.Model != "" && r.Model != "gemini-4-neon" && r.Model != "gemini-4-neon-high" || r.Effort != "" && r.Effort != "high" {
			return Proposal{}, ErrProfile
		}
		// Re-derive the state so even a future expansion of Observation cannot send
		// desktop details down the diagnostic transport.
		cap := scope{input: true, compose: true}
		state := progress{}
		for _, kind := range o.Verified {
			switch kind {
			case "compose":
				state.composed = true
				state.draft = text
			case "click":
				state.focused = true
			case "type":
				state.typed = true
			default:
				return Proposal{}, ErrProfile
			}
			state.facts = append(state.facts, kind)
		}
		synthetic := cap.observe(state)
		cmd, e := m.LaunchCommand("agy")
		if e != nil {
			return Proposal{}, ErrProfile
		}
		cmd.Args = []string{"acp", "--sandbox", "--disable-telemetry", "--include-default-customizations=false"}
		request := Request{Agent: "agy", Model: "gemini-4-neon", Effort: "high", Prompt: "Write a test draft by typing the exact text Hello Kabin"}
		a, e := decide(ctx, request, synthetic, cmd, acp.SyntheticPlanOnce)
		if e != nil {
			return Proposal{}, e
		}
		if a.Kind == "compose" && a.Text != text {
			return Proposal{}, ErrProposal
		}
		a.Revision = o.Revision
		return a, o.validate(a)
	}
}
