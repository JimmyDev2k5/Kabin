package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

type AgentProfile struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	CLIID        string `json:"cliId"`
	Instructions string `json:"instructions"`
	Color        string `json:"color"`
}

type OfficeAgentProfile struct {
	Profile  AgentProfile `json:"profile"`
	Assigned bool         `json:"assigned"`
}

func (s *SQLiteStore) ListAgentProfiles(ctx context.Context, roomID string) ([]OfficeAgentProfile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.id, p.name, p.role, p.cli_id, p.instructions, p.color,
		EXISTS(SELECT 1 FROM office_agents WHERE profile_id = p.id AND room_id = ?)
		FROM agent_profiles p ORDER BY p.name COLLATE NOCASE, p.id`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OfficeAgentProfile{}
	for rows.Next() {
		var item OfficeAgentProfile
		p := &item.Profile
		if err := rows.Scan(&p.ID, &p.Name, &p.Role, &p.CLIID, &p.Instructions, &p.Color, &item.Assigned); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetAgentProfile(ctx context.Context, id string) (AgentProfile, error) {
	p := AgentProfile{ID: id}
	err := s.db.QueryRowContext(ctx, `SELECT name, role, cli_id, instructions, color FROM agent_profiles WHERE id = ?`, id).
		Scan(&p.Name, &p.Role, &p.CLIID, &p.Instructions, &p.Color)
	return p, err
}

func (s *SQLiteStore) SaveAgentProfile(ctx context.Context, roomID string, p AgentProfile, assigned bool) (OfficeAgentProfile, error) {
	p.Name = strings.TrimSpace(RedactSecrets(p.Name))
	p.Role = strings.TrimSpace(RedactSecrets(p.Role))
	p.Instructions = strings.TrimSpace(RedactSecrets(p.Instructions))
	if p.Name == "" || p.Role == "" || utf8.RuneCountInString(p.Name) > 56 ||
		utf8.RuneCountInString(p.Role) > 80 || utf8.RuneCountInString(p.Instructions) > 4000 {
		return OfficeAgentProfile{}, fmt.Errorf("invalid agent name, role, or instructions")
	}
	switch p.Color {
	case "mint", "sky", "violet", "amber":
	default:
		return OfficeAgentProfile{}, fmt.Errorf("invalid agent color")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return OfficeAgentProfile{}, err
	}
	defer tx.Rollback()
	if p.ID == "" {
		var key [16]byte
		if _, err := rand.Read(key[:]); err != nil {
			return OfficeAgentProfile{}, err
		}
		p.ID = hex.EncodeToString(key[:])
		_, err = tx.ExecContext(ctx, `INSERT INTO agent_profiles (id, name, role, cli_id, instructions, color) VALUES (?, ?, ?, ?, ?, ?)`,
			p.ID, p.Name, p.Role, p.CLIID, p.Instructions, p.Color)
	} else {
		var result sql.Result
		result, err = tx.ExecContext(ctx, `UPDATE agent_profiles SET name = ?, role = ?, cli_id = ?, instructions = ?, color = ? WHERE id = ?`,
			p.Name, p.Role, p.CLIID, p.Instructions, p.Color, p.ID)
		if err == nil {
			if count, countErr := result.RowsAffected(); countErr != nil {
				err = countErr
			} else if count == 0 {
				err = sql.ErrNoRows
			}
		}
	}
	if err != nil {
		return OfficeAgentProfile{}, err
	}
	if err := setOfficeAgent(ctx, tx, roomID, p.ID, assigned); err != nil {
		return OfficeAgentProfile{}, err
	}
	return OfficeAgentProfile{Profile: p, Assigned: assigned}, tx.Commit()
}

func (s *SQLiteStore) SetOfficeAgent(ctx context.Context, roomID, profileID string, assigned bool) error {
	return setOfficeAgent(ctx, s.db, roomID, profileID, assigned)
}

func setOfficeAgent(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, roomID, profileID string, assigned bool) error {
	if assigned {
		_, err := db.ExecContext(ctx, `INSERT INTO office_agents (room_id, profile_id) VALUES (?, ?)
			ON CONFLICT(room_id, profile_id) DO NOTHING`, roomID, profileID)
		return err
	}
	_, err := db.ExecContext(ctx, `DELETE FROM office_agents WHERE room_id = ? AND profile_id = ?`, roomID, profileID)
	return err
}
