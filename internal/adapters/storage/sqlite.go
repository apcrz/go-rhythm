// internal/adapters/storage/sqlite.go

package storage

import (
	"context"
	"database/sql"
	"time"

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
		count INTEGER,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	
	if _, err := db.Exec(query); err != nil {
		return nil, err
	}

	return &SqliteRepo{db: db}, nil
}

func (s *SqliteRepo) SaveBatch(ctx context.Context, batch map[string]int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO keystrokes(key_name, count, timestamp) VALUES(?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now()
	for key, count := range batch {
		if _, err := stmt.Exec(key, count, now); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (s *SqliteRepo) Close() error {
	return s.db.Close()
}