package acp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type pendingEntry struct {
	toolClass string
	ch        chan PermissionDecision
}

// PermissionBroker mediates ACP session/request_permission calls, enforcing
// worktree path confinement and per-tool-class session approvals.
type PermissionBroker struct {
	mu           sync.Mutex
	worktreeRoot string
	preset       CapabilityPreset
	onPrompt     func(PendingPermission)
	pending      map[string]pendingEntry
	sessionAllow map[string]bool
}

// NewPermissionBroker creates a PermissionBroker scoped to worktreeRoot.
func NewPermissionBroker(worktreeRoot string, preset CapabilityPreset, onPrompt func(PendingPermission)) *PermissionBroker {
	return &PermissionBroker{
		worktreeRoot: worktreeRoot,
		preset:       preset,
		onPrompt:     onPrompt,
		pending:      make(map[string]pendingEntry),
		sessionAllow: make(map[string]bool),
	}
}

// IsPathSafeInWorktree verifies that targetPath canonicalizes inside worktreeRoot
// and does not touch .git, .gitmodules, or external symlink/junction targets.
func (b *PermissionBroker) IsPathSafeInWorktree(targetPath string) bool {
	if b.worktreeRoot == "" || targetPath == "" {
		return false
	}

	absRoot, err := filepath.Abs(b.worktreeRoot)
	if err != nil {
		return false
	}
	canonRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		canonRoot = absRoot
	}

	candidate := targetPath
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(canonRoot, candidate)
	}
	absTarget, err := filepath.Abs(candidate)
	if err != nil {
		return false
	}

	canonTarget, err := evalExistingPathOrParent(absTarget)
	if err != nil {
		return false
	}

	rel, err := filepath.Rel(canonRoot, canonTarget)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}

	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		lower := strings.ToLower(seg)
		if lower == ".git" || lower == ".gitmodules" {
			return false
		}
	}
	return true
}

func evalExistingPathOrParent(absTarget string) (string, error) {
	if _, err := os.Lstat(absTarget); err == nil {
		return filepath.EvalSymlinks(absTarget)
	}
	// Walk upward until an existing ancestor is found, then re-append remaining tail.
	cur := absTarget
	var tail []string
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return absTarget, nil
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		if _, err := os.Lstat(parent); err == nil {
			resolvedParent, err := filepath.EvalSymlinks(parent)
			if err != nil {
				return "", err
			}
			parts := append([]string{resolvedParent}, tail...)
			return filepath.Join(parts...), nil
		}
		cur = parent
	}
}

// EvaluateOrRequest checks auto-approval policies or blocks until Resolve or ctx.Done().
func (b *PermissionBroker) EvaluateOrRequest(ctx context.Context, req PendingPermission) (PermissionDecision, error) {
	if b.preset == PresetWorktreeEdits && (req.ToolClass == "file_write" || req.ToolClass == "file_edit") {
		if b.IsPathSafeInWorktree(req.TargetPath) {
			return DecisionAllowOnce, nil
		}
		return DecisionDeny, nil
	}

	b.mu.Lock()
	if b.sessionAllow[req.ToolClass] {
		b.mu.Unlock()
		return DecisionAllowSession, nil
	}
	ch := make(chan PermissionDecision, 1)
	b.pending[req.ID] = pendingEntry{toolClass: req.ToolClass, ch: ch}
	b.mu.Unlock()

	if b.onPrompt != nil {
		b.onPrompt(req)
	}

	select {
	case decision := <-ch:
		return decision, nil
	case <-ctx.Done():
		b.mu.Lock()
		delete(b.pending, req.ID)
		b.mu.Unlock()
		return DecisionDeny, ctx.Err()
	}
}

// Resolve delivers a user decision to a waiting permission request.
func (b *PermissionBroker) Resolve(reqID string, decision PermissionDecision) error {
	b.mu.Lock()
	entry, ok := b.pending[reqID]
	if !ok {
		b.mu.Unlock()
		return fmt.Errorf("permission request %q not found", reqID)
	}
	delete(b.pending, reqID)
	if decision == DecisionAllowSession && entry.toolClass != "" {
		b.sessionAllow[entry.toolClass] = true
	}
	b.mu.Unlock()

	entry.ch <- decision
	return nil
}
