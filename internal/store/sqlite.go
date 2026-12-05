package store

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

const maxDiffBytes = 512 * 1024

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`sk-[A-Za-z0-9_-]{16,}`),
	regexp.MustCompile(`AIza[0-9A-Za-z_-]{20,}`),
	regexp.MustCompile(`ghp_[0-9A-Za-z]{20,}`),
	regexp.MustCompile(`Bearer\s+[A-Za-z0-9._-]{16,}`),
	regexp.MustCompile(`(?i)(api_key|secret|token|password)\s*[=:]\s*[^\s"']+`),
}

// RunRecord represents a row in the runs table.
type RunRecord struct {
	ID        string `json:"id"`
	RepoDir   string `json:"repoDir"`
	BaseRef   string `json:"baseRef"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"createdAt"`
	EndedAt   *int64 `json:"endedAt,omitempty"`
}

// AgentSessionRecord represents a row in the agent_sessions table.
type AgentSessionRecord struct {
	ID           string `json:"id"`
	RunID        string `json:"runId"`
	CLIID        string `json:"cliId"`
	WorktreePath string `json:"worktreePath"`
	BranchName   string `json:"branchName"`
	Status       string `json:"status"`
	Prompt       string `json:"prompt"`
	CreatedAt    int64  `json:"createdAt"`
}

// AuditEvent represents a single persisted audit entry.
type AuditEvent struct {
	ID          int64  `json:"id"`
	RunID       string `json:"runId"`
	AgentID     string `json:"agentId"`
	Kind        string `json:"kind"`
	PayloadJSON string `json:"payloadJson"`
	CreatedAt   int64  `json:"createdAt"`
}

// AuditPage holds cursor-paginated audit events.
type AuditPage struct {
	Events     []AuditEvent `json:"events"`
	NextCursor int64        `json:"nextCursor"`
	HasMore    bool         `json:"hasMore"`
}

// FileDiffRecord represents a captured file diff inside a worker worktree.
type FileDiffRecord struct {
	ID        int64  `json:"id"`
	RunID     string `json:"runId"`
	AgentID   string `json:"agentId"`
	FilePath  string `json:"filePath"`
	Status    string `json:"status"`
	Patch     string `json:"patch"`
	UpdatedAt int64  `json:"updatedAt"`
}

// PermissionDecisionRecord represents an audited permission decision.
type PermissionDecisionRecord struct {
	ID         string `json:"id"`
	RunID      string `json:"runId"`
	AgentID    string `json:"agentId"`
	ToolClass  string `json:"toolClass"`
	TargetPath string `json:"targetPath"`
	Decision   string `json:"decision"`
	DecidedAt  int64  `json:"decidedAt"`
}

// SQLiteStore provides serialized WAL-mode SQLite persistence.
type SQLiteStore struct {
	db *sql.DB
}

// DefaultDBPath returns %LOCALAPPDATA%\Kabin\kabin.db.
func DefaultDBPath() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		cfgDir, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve local app data dir: %w", err)
		}
		base = cfgDir
	}
	return filepath.Join(base, "Kabin", "kabin.db"), nil
}

// Open opens (or creates) the SQLite database with WAL mode and a single-writer pool.
func Open(dbPath string) (*SQLiteStore, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single-writer connection prevents SQLITE_BUSY under concurrent goroutines.
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("apply pragma %q: %w", p, err)
		}
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return &SQLiteStore{db: db}, nil
}

// Close closes the underlying database handle.
func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// RedactSecrets masks common API keys, tokens, and credential assignments.
func RedactSecrets(input string) string {
	out := input
	for _, re := range secretPatterns {
		out = re.ReplaceAllString(out, "[REDACTED]")
	}
	return out
}

// CreateRun inserts a new run row.
func (s *SQLiteStore) CreateRun(ctx context.Context, run RunRecord) error {
	if run.CreatedAt == 0 {
		run.CreatedAt = time.Now().UnixMilli()
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO runs (id, repo_dir, base_ref, status, created_at, ended_at) VALUES (?, ?, ?, ?, ?, ?)`,
		run.ID, run.RepoDir, run.BaseRef, run.Status, run.CreatedAt, run.EndedAt,
	)
	return err
}

// UpdateRunStatus updates a run's status and optional ended_at timestamp.
func (s *SQLiteStore) UpdateRunStatus(ctx context.Context, runID, status string, endedAt *int64) error {
	_, err := s.db.ExecContext(
		ctx,
		`UPDATE runs SET status = ?, ended_at = ? WHERE id = ?`,
		status, endedAt, runID,
	)
	return err
}

// CreateAgentSession inserts a worker agent session row.
func (s *SQLiteStore) CreateAgentSession(ctx context.Context, sess AgentSessionRecord) error {
	if sess.CreatedAt == 0 {
		sess.CreatedAt = time.Now().UnixMilli()
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO agent_sessions (id, run_id, cli_id, worktree_path, branch_name, status, prompt, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sess.ID, sess.RunID, sess.CLIID, sess.WorktreePath, sess.BranchName, sess.Status, RedactSecrets(sess.Prompt), sess.CreatedAt,
	)
	return err
}

// UpdateAgentStatus updates an agent session's status.
func (s *SQLiteStore) UpdateAgentStatus(ctx context.Context, agentID, status string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE agent_sessions SET status = ? WHERE id = ?`, status, agentID)
	return err
}

// AppendAuditEvent persists a secret-redacted audit event and returns its row ID.
func (s *SQLiteStore) AppendAuditEvent(ctx context.Context, ev AuditEvent) (int64, error) {
	if ev.CreatedAt == 0 {
		ev.CreatedAt = time.Now().UnixMilli()
	}
	res, err := s.db.ExecContext(
		ctx,
		`INSERT INTO audit_events (run_id, agent_id, kind, payload_json, created_at) VALUES (?, ?, ?, ?, ?)`,
		ev.RunID, ev.AgentID, ev.Kind, RedactSecrets(ev.PayloadJSON), ev.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetRunAudit returns cursor-paginated audit events for a run ordered by ascending ID.
func (s *SQLiteStore) GetRunAudit(ctx context.Context, runID string, cursor int64, limit int) (AuditPage, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, run_id, agent_id, kind, payload_json, created_at
		 FROM audit_events
		 WHERE run_id = ? AND id > ?
		 ORDER BY id ASC
		 LIMIT ?`,
		runID, cursor, limit+1,
	)
	if err != nil {
		return AuditPage{}, err
	}
	defer rows.Close()

	events := make([]AuditEvent, 0, limit)
	for rows.Next() {
		var ev AuditEvent
		if err := rows.Scan(&ev.ID, &ev.RunID, &ev.AgentID, &ev.Kind, &ev.PayloadJSON, &ev.CreatedAt); err != nil {
			return AuditPage{}, err
		}
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return AuditPage{}, err
	}

	hasMore := false
	if len(events) > limit {
		hasMore = true
		events = events[:limit]
	}
	nextCursor := cursor
	if len(events) > 0 {
		nextCursor = events[len(events)-1].ID
	}
	return AuditPage{
		Events:     events,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// UpsertFileDiff stores or updates a worktree file diff, capping patches at 512KB.
func (s *SQLiteStore) UpsertFileDiff(ctx context.Context, diff FileDiffRecord) error {
	if diff.UpdatedAt == 0 {
		diff.UpdatedAt = time.Now().UnixMilli()
	}
	patch := RedactSecrets(diff.Patch)
	if len(patch) > maxDiffBytes {
		patch = patch[:maxDiffBytes] + "\n... [TRUNCATED: exceeded 512KB preview limit]"
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO file_diffs (run_id, agent_id, file_path, status, patch, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(run_id, agent_id, file_path) DO UPDATE SET
		   status = excluded.status,
		   patch = excluded.patch,
		   updated_at = excluded.updated_at`,
		diff.RunID, diff.AgentID, diff.FilePath, diff.Status, patch, diff.UpdatedAt,
	)
	return err
}

// RecordPermissionDecision logs an ACP permission decision.
func (s *SQLiteStore) RecordPermissionDecision(ctx context.Context, rec PermissionDecisionRecord) error {
	if rec.DecidedAt == 0 {
		rec.DecidedAt = time.Now().UnixMilli()
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT OR REPLACE INTO permission_decisions (id, run_id, agent_id, tool_class, target_path, decision, decided_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.RunID, rec.AgentID, rec.ToolClass, rec.TargetPath, rec.Decision, rec.DecidedAt,
	)
	return err
}
