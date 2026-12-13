package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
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

var auditJSONString = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// ProjectRecord represents a pinned workspace repository.
type ProjectRecord struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	RepoDir      string `json:"repoDir"`
	Pinned       bool   `json:"pinned"`
	LastOpenedAt int64  `json:"lastOpenedAt"`
}

// ConversationRecord represents a persistent Single-Agent or Fan-Out conversation.
type ConversationRecord struct {
	ID               string        `json:"id"`
	ProjectID        string        `json:"projectId"`
	Title            string        `json:"title"`
	Mode             string        `json:"mode"`
	CLIIDsJSON       string        `json:"cliIdsJson"`
	CapabilityPreset string        `json:"capabilityPreset"`
	Status           string        `json:"status"`
	CreatedAt        int64         `json:"createdAt"`
	UpdatedAt        int64         `json:"updatedAt"`
	CanContinue      bool          `json:"canContinue"` // Populated by the app for the current process.
	AgentProfile     *AgentProfile `json:"agentProfile,omitempty"`
}

// RunRecord represents a row in the runs table.
type RunRecord struct {
	ID                 string              `json:"id"`
	ConversationID     string              `json:"conversationId,omitempty"`
	RepoDir            string              `json:"repoDir"`
	BaseRef            string              `json:"baseRef"`
	Status             string              `json:"status"`
	CreatedAt          int64               `json:"createdAt"`
	EndedAt            *int64              `json:"endedAt,omitempty"`
	AttachmentNames    []string            `json:"attachmentNames,omitempty"`
	AttachmentPreviews []AttachmentPreview `json:"-"`
	CapabilityPreset   string              `json:"capabilityPreset,omitempty"`
}

// AgentSessionRecord represents a row in the agent_sessions table.
type AgentSessionRecord struct {
	ID             string `json:"id"`
	RunID          string `json:"runId"`
	CLIID          string `json:"cliId"`
	AgentProfileID string `json:"agentProfileId,omitempty"`
	Model          string `json:"model,omitempty"`
	Effort         string `json:"effort,omitempty"`
	WorktreePath   string `json:"worktreePath"`
	BranchName     string `json:"branchName"`
	Status         string `json:"status"`
	Prompt         string `json:"prompt"`
	CreatedAt      int64  `json:"createdAt"`
}

// BrowserChatAttachment represents a captured screenshot or URL reference for a Chat turn.
type BrowserChatAttachment struct {
	ID        int64  `json:"id"`
	RunID     string `json:"runId"`
	Path      string `json:"path"`
	SourceURL string `json:"sourceUrl,omitempty"`
	CreatedAt int64  `json:"createdAt"`
}

// DefaultACPConfig stores the user's preferred default ACP CLI, model, and effort.
type DefaultACPConfig struct {
	CLIID  string `json:"cliId"`
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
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

// FileDiffEntry identifies a recorded patch without loading its contents.
type FileDiffEntry struct {
	ID       int64  `json:"id"`
	AgentID  string `json:"agentId"`
	FilePath string `json:"filePath"`
	Status   string `json:"status"`
}

type FileDiffPage struct {
	Files     []FileDiffEntry `json:"files"`
	NextAfter int64           `json:"nextAfter"`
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

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate schema: %w", err)
	}

	return &SQLiteStore{db: db}, nil
}

func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow(`PRAGMA user_version;`).Scan(&version); err != nil {
		return err
	}
	if version < 1 {
		// Ensure existing pre-migration runs table gets conversation_id if missing.
		var count int
		err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('runs') WHERE name = 'conversation_id'`).Scan(&count)
		if err == nil && count == 0 {
			if _, alterErr := db.Exec(`ALTER TABLE runs ADD COLUMN conversation_id TEXT;`); alterErr != nil {
				return alterErr
			}
		}
		if _, err := db.Exec(`PRAGMA user_version = 1;`); err != nil {
			return err
		}
	}
	if version < 2 {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.Exec(`ALTER TABLE runs ADD COLUMN chat_stream_bound INTEGER NOT NULL DEFAULT 0;
		 CREATE INDEX IF NOT EXISTS idx_runs_conversation ON runs(conversation_id);
		 CREATE INDEX IF NOT EXISTS idx_agent_sessions_run ON agent_sessions(run_id);
		 PRAGMA user_version = 2`); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	if version < 3 {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.Exec(`ALTER TABLE runs ADD COLUMN chat_attachment_names TEXT NOT NULL DEFAULT '[]';
		 PRAGMA user_version = 3`); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	if version < 4 {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.Exec(`ALTER TABLE conversations ADD COLUMN agent_profile_json TEXT NOT NULL DEFAULT 'null';
		 PRAGMA user_version = 4`); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	if version < 5 {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, col := range []string{"agent_profile_id", "model", "effort"} {
			var count int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('agent_sessions') WHERE name = ?`, col).Scan(&count); err != nil {
				return err
			}
			if count == 0 {
				if _, err := tx.Exec(fmt.Sprintf(`ALTER TABLE agent_sessions ADD COLUMN %s TEXT NOT NULL DEFAULT ''`, col)); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(`PRAGMA user_version = 5`); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	if version < 6 {
		if _, err := db.Exec(`PRAGMA foreign_keys = OFF;`); err != nil {
			return err
		}
		defer func() { _, _ = db.Exec(`PRAGMA foreign_keys = ON;`) }()
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		// Purge legacy virtual Chrome project and its conversations.
		for _, table := range []string{"audit_events", "file_diffs", "permission_decisions", "agent_sessions", "chat_attachment_previews", "chat_generated_files", "browser_image_imports", "browser_chat_attachments"} {
			if _, err := tx.Exec(fmt.Sprintf(`DELETE FROM %s WHERE run_id IN (SELECT id FROM runs WHERE conversation_id IN (SELECT id FROM conversations WHERE project_id = 'kabin-chrome' OR id LIKE 'chrome-%%'))`, table)); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`DELETE FROM runs WHERE conversation_id IN (SELECT id FROM conversations WHERE project_id = 'kabin-chrome' OR id LIKE 'chrome-%')`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM conversations WHERE project_id = 'kabin-chrome' OR id LIKE 'chrome-%'`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM projects WHERE id = 'kabin-chrome'`); err != nil {
			return err
		}

		// Rebuild conversations table if project_id is still NOT NULL.
		var notNull int
		if err := tx.QueryRow(`SELECT "notnull" FROM pragma_table_info('conversations') WHERE name = 'project_id'`).Scan(&notNull); err == nil && notNull != 0 {
			if _, err := tx.Exec(`CREATE TABLE conversations_new (
				id TEXT PRIMARY KEY,
				project_id TEXT REFERENCES projects(id),
				title TEXT NOT NULL,
				mode TEXT NOT NULL,
				cli_ids_json TEXT NOT NULL,
				capability_preset TEXT NOT NULL,
				status TEXT NOT NULL,
				created_at INTEGER NOT NULL,
				updated_at INTEGER NOT NULL,
				agent_profile_json TEXT NOT NULL DEFAULT 'null'
			);
			INSERT INTO conversations_new (id, project_id, title, mode, cli_ids_json, capability_preset, status, created_at, updated_at, agent_profile_json)
			SELECT id, project_id, title, mode, cli_ids_json, capability_preset, status, created_at, updated_at, agent_profile_json FROM conversations;
			DROP TABLE conversations;
			ALTER TABLE conversations_new RENAME TO conversations;`); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`PRAGMA user_version = 6`); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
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

// RedactAuditPayload preserves JSON escaping when an audit event contains quoted text.
func RedactAuditPayload(payload string) string {
	redacted := RedactSecrets(payload)
	if redacted == payload || json.Valid([]byte(redacted)) || !json.Valid([]byte(payload)) {
		return redacted
	}
	return auditJSONString.ReplaceAllStringFunc(payload, func(literal string) string {
		var value string
		if json.Unmarshal([]byte(literal), &value) != nil {
			return literal
		}
		clean := RedactSecrets(value)
		if clean == value {
			return literal
		}
		encoded, _ := json.Marshal(clean)
		return string(encoded)
	})
}

// CreateRun inserts a new run row.
func (s *SQLiteStore) CreateRun(ctx context.Context, run RunRecord) error {
	if run.CreatedAt == 0 {
		run.CreatedAt = time.Now().UnixMilli()
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO runs (id, conversation_id, repo_dir, base_ref, status, created_at, ended_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.ConversationID, run.RepoDir, run.BaseRef, run.Status, run.CreatedAt, run.EndedAt,
	)
	return err
}

// UpsertProject inserts or updates a pinned repository project.
func (s *SQLiteStore) UpsertProject(ctx context.Context, proj ProjectRecord) error {
	if proj.LastOpenedAt == 0 {
		proj.LastOpenedAt = time.Now().UnixMilli()
	}
	pinnedInt := 0
	if proj.Pinned {
		pinnedInt = 1
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO projects (id, name, repo_dir, pinned, last_opened_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(repo_dir) DO UPDATE SET
		   name = excluded.name,
		   pinned = excluded.pinned,
		   last_opened_at = excluded.last_opened_at`,
		proj.ID, proj.Name, proj.RepoDir, pinnedInt, proj.LastOpenedAt,
	)
	return err
}

// ListProjects returns pinned projects ordered by last_opened_at descending.
func (s *SQLiteStore) ListProjects(ctx context.Context) ([]ProjectRecord, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, name, repo_dir, pinned, last_opened_at FROM projects ORDER BY last_opened_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProjectRecord
	for rows.Next() {
		var p ProjectRecord
		var pinnedInt int
		if err := rows.Scan(&p.ID, &p.Name, &p.RepoDir, &pinnedInt, &p.LastOpenedAt); err != nil {
			return nil, err
		}
		p.Pinned = pinnedInt != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

// CreateConversation inserts a new persistent conversation.
func (s *SQLiteStore) CreateConversation(ctx context.Context, conv ConversationRecord) error {
	now := time.Now().UnixMilli()
	if conv.CreatedAt == 0 {
		conv.CreatedAt = now
	}
	if conv.UpdatedAt == 0 {
		conv.UpdatedAt = now
	}
	return insertConversation(ctx, s.db, conv)
}

const conversationColumns = `id, project_id, title, mode, cli_ids_json, capability_preset, status, created_at, updated_at, agent_profile_json`

func insertConversation(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, c ConversationRecord) error {
	profile, err := json.Marshal(c.AgentProfile)
	if err != nil {
		return err
	}
	var projectID sql.NullString
	if c.ProjectID != "" {
		projectID = sql.NullString{String: c.ProjectID, Valid: true}
	}
	_, err = db.ExecContext(ctx, `INSERT INTO conversations (`+conversationColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, projectID, RedactSecrets(c.Title), c.Mode, c.CLIIDsJSON, c.CapabilityPreset, c.Status, c.CreatedAt, c.UpdatedAt, string(profile))
	return err
}

func readConversation(row interface{ Scan(...any) error }) (ConversationRecord, error) {
	var c ConversationRecord
	var projectID sql.NullString
	var profile string
	if err := row.Scan(&c.ID, &projectID, &c.Title, &c.Mode, &c.CLIIDsJSON, &c.CapabilityPreset, &c.Status, &c.CreatedAt, &c.UpdatedAt, &profile); err != nil {
		return c, err
	}
	c.ProjectID = projectID.String
	err := json.Unmarshal([]byte(profile), &c.AgentProfile)
	return c, err
}

// GetDefaultACP returns the persisted default ACP configuration, or nil if unset.
func (s *SQLiteStore) GetDefaultACP(ctx context.Context) (*DefaultACPConfig, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT value_json FROM app_settings WHERE key = 'default_acp'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg DefaultACPConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, err
	}
	if cfg.CLIID == "" {
		return nil, nil
	}
	return &cfg, nil
}

// SetDefaultACP persists the default ACP configuration in app_settings.
func (s *SQLiteStore) SetDefaultACP(ctx context.Context, cfg DefaultACPConfig) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO app_settings (key, value_json) VALUES ('default_acp', ?)
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json`, string(raw))
	return err
}

// ListConversations returns conversations for projectID (or all if empty).
func (s *SQLiteStore) ListConversations(ctx context.Context, projectID string) ([]ConversationRecord, error) {
	query := `SELECT ` + conversationColumns + ` FROM conversations`
	var args []any
	if projectID != "" {
		query += ` WHERE project_id = ?`
		args = append(args, projectID)
	}
	query += ` ORDER BY updated_at DESC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ConversationRecord
	for rows.Next() {
		c, err := readConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateConversationTitle saves a title without changing the conversation's position in recents.
func (s *SQLiteStore) UpdateConversationTitle(ctx context.Context, convID, title string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE conversations SET title = ? WHERE id = ?`, RedactSecrets(title), convID)
	return err
}

// UpdateConversationStatus updates a conversation's status and updated_at timestamp.
func (s *SQLiteStore) UpdateConversationStatus(ctx context.Context, convID, status string) error {
	_, err := s.db.ExecContext(
		ctx,
		`UPDATE conversations SET status = ?, updated_at = ? WHERE id = ?`,
		status, time.Now().UnixMilli(), convID,
	)
	return err
}

// ListActiveWorktreePaths returns worktree paths belonging to active (unapplied) conversations
// so startup orphan pruning does not delete live conversation worktrees.
func (s *SQLiteStore) ListActiveWorktreePaths(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT DISTINCT s.worktree_path
		 FROM agent_sessions s
		 JOIN runs r ON r.id = s.run_id
		 JOIN conversations c ON c.id = r.conversation_id
		 WHERE c.status = 'active'`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keep := make(map[string]bool)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		if p != "" {
			keep[p] = true
		}
	}
	return keep, rows.Err()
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
		`INSERT INTO agent_sessions (id, run_id, cli_id, agent_profile_id, model, effort, worktree_path, branch_name, status, prompt, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sess.ID, sess.RunID, sess.CLIID, sess.AgentProfileID, sess.Model, sess.Effort, sess.WorktreePath, sess.BranchName, sess.Status, RedactSecrets(sess.Prompt), sess.CreatedAt,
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
		ev.RunID, ev.AgentID, ev.Kind, RedactAuditPayload(ev.PayloadJSON), ev.CreatedAt,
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

// ListRunDiffs lists recorded files for a run, optionally filtered by worker.
func (s *SQLiteStore) ListRunDiffs(ctx context.Context, runID, agentID string, after int64) (FileDiffPage, error) {
	const pageSize = 100
	query := `SELECT id, agent_id, file_path, status FROM file_diffs WHERE run_id = ? AND id > ?`
	args := []any{runID, after}
	if agentID != "" {
		query += ` AND agent_id = ?`
		args = append(args, agentID)
	}
	rows, err := s.db.QueryContext(ctx, query+` ORDER BY id LIMIT ?`, append(args, pageSize+1)...)
	page := FileDiffPage{Files: make([]FileDiffEntry, 0, pageSize)}
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var file FileDiffEntry
		if err := rows.Scan(&file.ID, &file.AgentID, &file.FilePath, &file.Status); err != nil {
			return page, err
		}
		if len(page.Files) == pageSize {
			page.NextAfter = page.Files[pageSize-1].ID
			break
		}
		page.Files = append(page.Files, file)
	}
	return page, rows.Err()
}

// GetRunDiff loads one saved patch using both the selected run and file identity.
func (s *SQLiteStore) GetRunDiff(ctx context.Context, runID string, diffID int64) (string, error) {
	var patch string
	err := s.db.QueryRowContext(ctx, `SELECT patch FROM file_diffs WHERE run_id = ? AND id = ?`, runID, diffID).Scan(&patch)
	return patch, err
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
