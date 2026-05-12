// Package store is the persistence layer for diary entries, backed by
// an encrypted SQLite database (SQLCipher).
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	_ "github.com/mutecomm/go-sqlcipher/v4"
)

// Store owns the *sql.DB and the schema migration lifecycle.
type Store struct {
	db   *sql.DB
	path string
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
	s := &Store{db: db, path: path}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// VerifyPassphrase opens a transient parallel connection with the candidate
// key and confirms it unlocks the same database. Returns nil on a successful
// unlock, an error otherwise. Used to authorise sensitive actions (rekey)
// while the main session is already open.
func (s *Store) VerifyPassphrase(ctx context.Context, candidate string) error {
	dsn := fmt.Sprintf("%s?_pragma_key=%s&_pragma_cipher_page_size=4096",
		s.path, url.QueryEscape(candidate))
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `SELECT count(*) FROM sqlite_master`); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}

// Close releases the underlying connection pool.
func (s *Store) Close() error { return s.db.Close() }

// Rekey re-encrypts the database with a new passphrase. The current
// connection continues to work; subsequent opens must use the new value.
// SQLCipher rewrites every page atomically; on failure the original key
// remains in effect.
func (s *Store) Rekey(ctx context.Context, newPassphrase string) error {
	// PRAGMA does not support parameters, so the passphrase is interpolated.
	// Single quotes inside are doubled per SQL string-literal escaping rules.
	escaped := strings.ReplaceAll(newPassphrase, "'", "''")
	if _, err := s.db.ExecContext(ctx, "PRAGMA rekey = '"+escaped+"'"); err != nil {
		return fmt.Errorf("rekey: %w", err)
	}
	return nil
}
