package storage

import (
	"context"
	"database/sql"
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
		timestamp INTEGER
	);`
	if _, err := db.Exec(query); err != nil {
		return nil, err
	}

	// Cria índice para melhorar consultas por timestamp
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_keystrokes_timestamp ON keystrokes(timestamp);`); err != nil {
		return nil, err
	}

	return &SqliteRepo{db: db}, nil
}

func (s *SqliteRepo) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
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

func (s *SqliteRepo) GetRange(ctx context.Context, start, end int64) ([]ports.KeyRecord, error) {
	query := `SELECT key_name, device_name, count, timestamp 
              FROM keystrokes 
              WHERE timestamp BETWEEN ? AND ? 
              ORDER BY timestamp DESC`

	rows, err := s.db.QueryContext(ctx, query, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []ports.KeyRecord
	for rows.Next() {
		var r ports.KeyRecord
		if err := rows.Scan(&r.Key, &r.Device, &r.Count, &r.Timestamp); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}
