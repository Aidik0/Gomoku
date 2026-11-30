// Package store persists rooms to a SQLite database so games survive a server
// restart. It uses the pure-Go driver modernc.org/sqlite (no cgo, so it builds
// and runs anywhere the server does, including a minimal Docker image).
//
// Storage model (chosen in design): one row per room, with the whole room
// snapshot serialized as a JSON blob in a single column. This is the simplest
// durable representation — save is one UPSERT, load is one scan — and the JSON
// lives only here, never leaking into the engine.
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Aidik0/gomoku/internal/room"
	_ "modernc.org/sqlite"
)

// Store wraps the database handle. It is safe for concurrent use: database/sql
// manages an internal connection pool, and SQLite serializes writes.
type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the SQLite database at path and ensures the
// schema exists. The caller must Close it on shutdown.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite with the default settings allows one writer at a time; enabling
	// WAL mode lets reads proceed concurrently with a write, which suits a
	// server. PRAGMA is set per-connection; busy_timeout avoids "database is
	// locked" errors under brief contention.
	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("set pragmas: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

// migrate creates the rooms table if it does not already exist.
func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS rooms (
    code TEXT PRIMARY KEY,
    data TEXT NOT NULL
);`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

// Save writes a room snapshot, inserting or replacing the existing row. Called
// write-through after every state change.
func (s *Store) Save(snap room.RoomSnapshot) error {
	data, err := json.Marshal(snap)
	if err != nil {
		return fmt.Errorf("marshal room %s: %w", snap.Code, err)
	}
	_, err = s.db.Exec(
		`INSERT INTO rooms(code, data) VALUES(?, ?)
		 ON CONFLICT(code) DO UPDATE SET data = excluded.data`,
		snap.Code, string(data))
	if err != nil {
		return fmt.Errorf("save room %s: %w", snap.Code, err)
	}
	return nil
}

// Delete removes a room row (when the room is cleaned up).
func (s *Store) Delete(code string) error {
	_, err := s.db.Exec(`DELETE FROM rooms WHERE code = ?`, code)
	return err
}

// LoadAll returns every persisted room snapshot, for rehydrating the registry
// at startup. A row that fails to deserialize is skipped (logged by the caller)
// rather than failing the whole load.
func (s *Store) LoadAll() ([]room.RoomSnapshot, error) {
	rows, err := s.db.Query(`SELECT data FROM rooms`)
	if err != nil {
		return nil, fmt.Errorf("query rooms: %w", err)
	}
	defer rows.Close()

	var out []room.RoomSnapshot
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}
		var snap room.RoomSnapshot
		if err := json.Unmarshal([]byte(data), &snap); err != nil {
			continue // skip corrupt row
		}
		out = append(out, snap)
	}
	return out, rows.Err()
}
