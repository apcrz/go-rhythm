package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/apcrz/go-rhythm/internal/core/ports"
	_ "github.com/mattn/go-sqlite3"
)

type SqliteRepo struct {
	db *sql.DB
}

func NewSqliteRepo(path string) (*SqliteRepo, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	query := `
   CREATE TABLE IF NOT EXISTS keystrokes (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      key_name TEXT,
      device_name TEXT,
      count INTEGER,
      timestamp INTEGER,
      synced_at INTEGER DEFAULT NULL
   );`
	if _, err := db.Exec(query); err != nil {
		return nil, err
	}

	db.Exec(`CREATE INDEX IF NOT EXISTS idx_keystrokes_timestamp ON keystrokes(timestamp);`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_keystrokes_unsynced ON keystrokes(id) WHERE synced_at IS NULL;`)

	return &SqliteRepo{db: db}, nil
}

func (s *SqliteRepo) Close() error {
	return s.db.Close()
}

func (s *SqliteRepo) SaveBatch(ctx context.Context, batch map[ports.KeyEvent]int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO keystrokes(key_name, device_name, count, timestamp) VALUES(?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now().Unix()
	for event, count := range batch {
		if _, err := stmt.Exec(event.Key, event.Device, count, now); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}


func (s *SqliteRepo) GetUnsynced(ctx context.Context, limit int) ([]ports.KeyRecord, error) {
	query := `SELECT id, key_name, device_name, count, timestamp FROM keystrokes WHERE synced_at IS NULL LIMIT ?`
	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []ports.KeyRecord
	for rows.Next() {
		var r ports.KeyRecord
		if err := rows.Scan(&r.ID, &r.Key, &r.Device, &r.Count, &r.Timestamp); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}

func (s *SqliteRepo) MarkAsSynced(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids)+1)
	args[0] = time.Now().Unix()
	for i, id := range ids {
		placeholders[i] = "?"
		args[i+1] = id
	}

	query := fmt.Sprintf("UPDATE keystrokes SET synced_at = ? WHERE id IN (%s)", strings.Join(placeholders, ","))
	_, err := s.db.ExecContext(ctx, query, args...)
	return err
}