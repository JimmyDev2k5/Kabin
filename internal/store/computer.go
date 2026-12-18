package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

func (s *SQLiteStore) Setting(ctx context.Context, k string) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, "SELECT value_json FROM app_settings WHERE key=?", k).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}
func (s *SQLiteStore) EnableComputer(ctx context.Context, on bool) error {
	b := strconv.FormatBool(on)
	_, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO app_settings VALUES ('computer.enabled',?)", b)
	return err
}

// ComputerPreferences is separate from chat model choices and Browser Use.
type ComputerPreferences struct {
	Applications map[string]string `json:"applications,omitempty"`
	Allowed      map[string]bool   `json:"allowed"`
	DisableAI    bool              `json:"disableAI"`
	AutoCodex    bool              `json:"autoCodex"`
}

func (s *SQLiteStore) ComputerPreferences(ctx context.Context) (ComputerPreferences, error) {
	raw, err := s.Setting(ctx, "computer.preferences")
	if err != nil {
		return ComputerPreferences{}, err
	}
	p := ComputerPreferences{Allowed: map[string]bool{}}
	if raw == "" {
		return p, nil
	}
	// Older versions stored a separate flag per built-in app. Preserve
	// existing choices without implicitly granting newly discovered apps.
	var old struct {
		ComputerPreferences
		Editor, Chrome                                                bool
		DisableWord, DisableCalculator, DisablePaint, DisableExplorer *bool
	}
	if err := json.Unmarshal([]byte(raw), &old); err != nil {
		return ComputerPreferences{}, err
	}
	p = old.ComputerPreferences
	if p.Allowed == nil {
		p.Allowed = map[string]bool{"editor": old.Editor, "notepad": old.Editor, "chrome": old.Chrome}
		for key, disabled := range map[string]*bool{
			"calculator": old.DisableCalculator, "paint": old.DisablePaint,
			"word": old.DisableWord, "explorer": old.DisableExplorer,
		} {
			if disabled != nil {
				p.Allowed[key] = !*disabled
			}
		}
	}
	return p, nil
}
func (s *SQLiteStore) SaveComputerPreferences(ctx context.Context, p ComputerPreferences) error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "INSERT OR REPLACE INTO app_settings(key,value_json) VALUES('computer.preferences',?)", string(b))
	return err
}
func rotateGeneration(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, "INSERT OR REPLACE INTO app_settings(key,value_json) VALUES ('computer.generation',?)", rand.Text())
	return err
}
func (s *SQLiteStore) Generation(ctx context.Context) (string, error) {
	if _, err := s.db.ExecContext(ctx, "INSERT OR IGNORE INTO app_settings(key,value_json) VALUES('computer.generation',?)", rand.Text()); err != nil {
		return "", err
	}
	return s.Setting(ctx, "computer.generation")
}

type ComputerTurn struct{ ID, Conversation, Generation, Fingerprint, Goal, CLI, Model, Effort, Status, Result string }

func (s *SQLiteStore) ComputerTurn(ctx context.Context, id string) (ComputerTurn, error) {
	t := ComputerTurn{ID: id}
	err := s.db.QueryRowContext(ctx, `SELECT conversation_id,status,payload_json,COALESCE((SELECT json_extract(payload_json,'$.content.text') FROM audit_events WHERE run_id=r.id AND kind='acp_update' ORDER BY id DESC LIMIT 1),'') FROM runs r JOIN audit_events e ON r.id=e.run_id WHERE r.id=? AND e.kind='computer_start'`, id).Scan(&t.Conversation, &t.Status, &t.Fingerprint, &t.Result)
	return t, err
}
func (s *SQLiteStore) StartComputer(ctx context.Context, t ComputerTurn) (ComputerTurn, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return t, false, err
	}
	defer tx.Rollback()
	var existing string
	err = tx.QueryRowContext(ctx, "SELECT payload_json FROM audit_events WHERE run_id=? AND kind='computer_start'", t.ID).Scan(&existing)
	if err == nil {
		if existing != t.Fingerprint {
			return t, false, errors.New("submission changed")
		}
		tx.Rollback()
		old, e := s.ComputerTurn(ctx, t.ID)
		return old, false, e
	}
	if err != sql.ErrNoRows {
		return t, false, err
	}
	var gen string
	if err = tx.QueryRowContext(ctx, "SELECT value_json FROM app_settings WHERE key='computer.generation'").Scan(&gen); err != nil || gen != t.Generation {
		return t, false, errors.New("history changed")
	}
	var c *ConversationRecord
	if t.Conversation == "" {
		t.Conversation = "chat-" + rand.Text()
		ids, _ := json.Marshal([]string{t.CLI})
		title := []rune(RedactSecrets(t.Goal))
		if len(title) > 60 {
			title = title[:60]
		}
		c = &ConversationRecord{ID: t.Conversation, Title: string(title), Mode: "single", CLIIDsJSON: string(ids), CapabilityPreset: "ask_all", Status: "active"}
	} else {
		var ok int
		if err = tx.QueryRowContext(ctx, "SELECT 1 FROM conversations WHERE id=? AND status='active' AND COALESCE(project_id,'')=''", t.Conversation).Scan(&ok); err != nil {
			return t, false, errors.New("use active General Chat")
		}
	}
	t.Status = "WaitingWorkers"
	err = insertChatTurn(ctx, tx, c, RunRecord{ID: t.ID, ConversationID: t.Conversation, Status: t.Status}, []AgentSessionRecord{{ID: t.ID + "-computer", CLIID: t.CLI, Model: t.Model, Effort: t.Effort, Prompt: t.Goal, Status: "Thinking"}})
	if err != nil {
		return t, false, err
	}
	if err = computerEvent(ctx, tx, t.ID, "computer_start", t.Fingerprint); err != nil {
		return t, false, err
	}
	if err = tx.Commit(); err != nil {
		return t, false, err
	}
	return t, true, nil
}
func computerEvent(ctx context.Context, tx *sql.Tx, id, k, data string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO audit_events(run_id,agent_id,kind,payload_json,created_at) SELECT id,'computer',?,?,? FROM runs WHERE id=?", k, data, time.Now().UnixMilli(), id)
	return err
}
func (s *SQLiteStore) FinishComputer(ctx context.Context, id, status, msg string) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	result, e := tx.ExecContext(ctx, "UPDATE runs SET status=?,ended_at=? WHERE id=? AND status='WaitingWorkers'", status, time.Now().UnixMilli(), id)
	if e != nil {
		return e
	}
	n, e := result.RowsAffected()
	if e != nil || n == 0 {
		return e
	}
	phase := "Done"
	if status != "Done" {
		phase = "Error"
	}
	if _, e = tx.ExecContext(ctx, "UPDATE agent_sessions SET status=? WHERE id=?", phase, id+"-computer"); e != nil {
		return e
	}
	b, _ := json.Marshal(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": RedactSecrets(msg)}})
	if e = computerEvent(ctx, tx, id, "acp_update", string(b)); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *SQLiteStore) InterruptComputer(ctx context.Context) error {
	rows, e := s.db.QueryContext(ctx, "SELECT r.id FROM runs r JOIN audit_events a ON a.run_id=r.id WHERE a.kind='computer_start' AND r.status='WaitingWorkers'")
	if e != nil {
		return e
	}
	var ids []string
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return e
		}
		ids = append(ids, id)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	for _, id := range ids {
		if e = s.FinishComputer(ctx, id, "Interrupted", "Kabin đã bị gián đoạn. Hãy kiểm tra kết quả trước khi thử lại."); e != nil {
			return e
		}
	}
	return nil
}

// Effect is an exact compare-and-swap. A missing turn can never be recreated.
func (s *SQLiteStore) Effect(ctx context.Context, run, old, next string) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var res sql.Result
	kind := "computer_intent"
	if old == "" {
		res, e = tx.ExecContext(ctx, "INSERT INTO app_settings(key,value_json) VALUES('control.pending',?)", next)
	} else {
		kind = "computer_settled"
		res, e = tx.ExecContext(ctx, "DELETE FROM app_settings WHERE key='control.pending' AND value_json=?", old)
	}
	if e != nil {
		return e
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return errors.New("pending action changed")
	}
	if run != "" {
		if e = computerEvent(ctx, tx, run, kind, "{}"); e != nil {
			return e
		}
	}
	return tx.Commit()
}
