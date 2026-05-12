// Package store is the persistence layer for diary entries, backed by
// an encrypted SQLite database (SQLCipher).
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	_ "github.com/mutecomm/go-sqlcipher/v4"
)

// Store owns the *sql.DB and the schema migration lifecycle.
type Store struct {
	db *sql.DB
}

// Open unlocks an existing encrypted DB or creates a new one. A wrong
// passphrase surfaces as an error on the first query against sqlite_master.
// The given context bounds the unlock, pragma setup, and initial migration.
func Open(ctx context.Context, path, passphrase string) (*Store, error) {
	dsn := fmt.Sprintf("%s?_pragma_key=%s&_pragma_cipher_page_size=4096",
		path, url.QueryEscape(passphrase))
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	// One serialized connection avoids "database is locked" surprises across
	// the tea.Cmd goroutines that drive every query. WAL plus busy_timeout
	// are the canonical SQLite hygiene knobs and are applied below.
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `SELECT count(*) FROM sqlite_master`); err != nil {
		db.Close()
		return nil, fmt.Errorf("unlock failed (wrong passphrase?): %w", err)
	}
	for _, pragma := range []string{
		`PRAGMA journal_mode=WAL`,
		`PRAGMA busy_timeout=5000`,
		`PRAGMA foreign_keys=ON`,
	} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the underlying connection pool.
func (s *Store) Close() error { return s.db.Close() }
