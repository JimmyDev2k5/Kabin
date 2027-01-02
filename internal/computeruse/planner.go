package computeruse

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"kabin/internal/acp"
	"kabin/internal/drivers"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

var ErrProfile = errors.New("Không xác minh được phiên ACP giới hạn công cụ. Kabin đã dừng lượt tự động.")
var ErrSelection = errors.New("Chọn Codex, model gpt-6.2-sol và mức medium cho Computer Use trên máy đã kiểm định.")

// Only admit exact CLI builds after sandbox, provider and protocol trials.
func supportedCodexDigest(digest string) bool {
	switch digest {
	case "f1216cc853fff4bb8a82febef6aa2b6f5569741df1d35fd69c778127b9e1e268": // 0.180.0-alpha.5.1
		return true
	case "3b5d27fa797887349bf144e55dfcd1529edb0aee72f073d0f0ec1afacc7a8b56": // 0.178.0-alpha.5
		return true
	case "226621cc5defa64283db7e38f9dca4ce3a83fc0502101b30a6f17a95eef19991": // 0.179.0-alpha.5.1
		return true
	default:
		return false
	}
}

func verifiedCLI(m *drivers.Manager) (drivers.AgentCommand, error) {
	var empty drivers.AgentCommand
	if m == nil || runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || !acp.PlannerPlatform() {
		return empty, ErrProfile
	}
	// Only the bundled planner is eligible. A separate coding CLI on PATH
	// must neither shadow it nor become a fallback for desktop control.
	const bundled = "/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex"
	path, e := filepath.EvalSymlinks(bundled)
	if e != nil || path != bundled {
		return empty, ErrProfile
	}
	f, e := os.Open(path)
	if e != nil {
		return empty, ErrProfile
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		return empty, ErrProfile
	}
	hash := sha256.New()
	if _, e = io.Copy(hash, f); e != nil || !supportedCodexDigest(fmt.Sprintf("%x", hash.Sum(nil))) {
		return empty, ErrProfile
	}
	return drivers.AgentCommand{Program: path}, nil
}
func Planner(m *drivers.Manager) NextStep {
	if _, e := verifiedCLI(m); e != nil {
		return nil
	}
	return func(ctx context.Context, r Request, o Observation) (Proposal, error) {
		if !r.Explicit || r.Agent != "codex" || r.Model != "gpt-6.2-sol" || r.Effort != "medium" {
			return Proposal{}, ErrSelection
		}
		cmd, e := verifiedCLI(m)
		if e != nil {
			return Proposal{}, e
		}
		if ctx.Err() != nil {
			return Proposal{}, ctx.Err()
		}
		return decide(ctx, r, o, cmd, acp.CodexPlanOnce)
	}
}

type sendPrompt func(context.Context, string, drivers.AgentCommand, acp.PromptSelection, string) (string, error)

func decide(ctx context.Context, r Request, o Observation, cmd drivers.AgentCommand, send sendPrompt) (Proposal, error) {
	if len(o.Apps) == 0 && len(o.UI) == 0 {
		return Proposal{}, ErrProposal
	}
	data, e := json.Marshal(struct {
		Goal  string      `json:"goal"`
		State Observation `json:"state"`
	}{r.Prompt, o})
	if e != nil || len(data) > 65536 {
		return Proposal{}, ErrProposal
	}
	prompt := uiInstruction + "\n" + string(data)
	raw, e := send(ctx, r.Agent, cmd, acp.PromptSelection{Model: r.Model, Effort: r.Effort}, prompt)
	if ctx.Err() != nil {
		return Proposal{}, ctx.Err()
	}
	if e != nil {
		return Proposal{}, ErrProfile
	}
	return decodeProposal(raw, o)
}

func decodeProposal(raw string, o Observation) (Proposal, error) {
	if len(raw) > 16384 || !utf8.ValidString(raw) {
		return Proposal{}, ErrProposal
	}
	d := json.NewDecoder(strings.NewReader(raw))
	if tok, e := d.Token(); e != nil || tok != json.Delim('{') {
		return Proposal{}, ErrProposal
	}
	fields := map[string]string{}
	for d.More() {
		token, e := d.Token()
		key, ok := token.(string)
		if e != nil || !ok || key != "revision" && key != "kind" && key != "text" {
			return Proposal{}, ErrProposal
		}
		if _, ok = fields[key]; ok {
			return Proposal{}, ErrProposal
		}
		v, e := d.Token()
		value, ok := v.(string)
		if e != nil || !ok {
			return Proposal{}, ErrProposal
		}
		fields[key] = value
	}
	if tok, e := d.Token(); e != nil || tok != json.Delim('}') {
		return Proposal{}, ErrProposal
	}
	if _, e := d.Token(); e != io.EOF {
		return Proposal{}, ErrProposal
	}
	a := Proposal{Revision: fields["revision"], Kind: fields["kind"], Text: fields["text"]}
	if _, has := fields["text"]; has != needsText(a.Kind) {
		return Proposal{}, ErrProposal
	}
	return a, o.validate(a)
}
