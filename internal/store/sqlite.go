package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/JOSHUAJEBARAJ/Labify/internal/lab"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func NewStore(path string) (*Store, error) {

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)

	query := `
        CREATE TABLE IF NOT EXISTS sessions (
            id TEXT PRIMARY KEY,
            data TEXT NOT NULL,
            updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
        );
    `

	if _, err := db.Exec(query); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	return &Store{
		db: db,
	}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) SaveSession(
	ctx context.Context,
	session *lab.Session,
) error {

	if session == nil {
		return fmt.Errorf("session is nil")
	}

	snapshot := session.Snapshot()

	data, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("marshal session: %w", err)
	}

	query := `
        INSERT INTO sessions (id, data)
        VALUES (?, ?)
        ON CONFLICT(id) DO UPDATE SET
            data = excluded.data,
            updated_at = CURRENT_TIMESTAMP;
    `

	_, err = s.db.ExecContext(
		ctx,
		query,
		snapshot.ID,
		string(data),
	)

	if err != nil {
		return fmt.Errorf("save session: %w", err)
	}

	return nil
}

func (s *Store) LoadSession(
	ctx context.Context,
	id string,
) (*lab.SessionSnapshot, error) {

	query := `
        SELECT data FROM sessions WHERE id = ?
    `

	var data string

	err := s.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(&data)

	if err != nil {
		return nil, fmt.Errorf("load session: %w", err)
	}

	var snapshot lab.SessionSnapshot

	if err := json.Unmarshal([]byte(data), &snapshot); err != nil {
		return nil, fmt.Errorf("decode session: %w", err)
	}

	return &snapshot, nil
}

func (s *Store) DeleteSession(
	ctx context.Context,
	id string,
) error {

	query := `DELETE FROM sessions WHERE id = ?`

	_, err := s.db.ExecContext(ctx, query, id)

	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// count the session

func (s *Store) CountSessions(
	ctx context.Context,
	owner string,
) (int, int, error) {

	query := `
        SELECT
            COUNT(*),
            COALESCE(SUM(
                CASE
                    WHEN json_extract(data, '$.owner') = ?
                    THEN 1
                    ELSE 0
                END
            ), 0)
        FROM sessions
    `

	var total int
	var owned int

	err := s.db.QueryRowContext(
		ctx,
		query,
		owner,
	).Scan(&total, &owned)

	if err != nil {
		return 0, 0, fmt.Errorf("count sessions: %w", err)
	}

	return total, owned, nil
}

// load the session

func (s *Store) ListSessions(
	ctx context.Context,
) ([]lab.SessionSnapshot, error) {

	rows, err := s.db.QueryContext(
		ctx,
		"SELECT data FROM sessions",
	)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []lab.SessionSnapshot

	for rows.Next() {

		var data string

		if err := rows.Scan(&data); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}

		var snapshot lab.SessionSnapshot

		if err := json.Unmarshal(
			[]byte(data),
			&snapshot,
		); err != nil {
			return nil, fmt.Errorf("decode session: %w", err)
		}

		sessions = append(sessions, snapshot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	return sessions, nil
}
