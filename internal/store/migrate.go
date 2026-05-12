package store

import (
	"cmp"
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type migration struct {
	version int
	name    string
	sql     string
}

func loadMigrations() ([]migration, error) {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("load migrations: %w", err)
	}
	var out []migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		prefix, _, ok := strings.Cut(e.Name(), "_")
		if !ok {
			return nil, fmt.Errorf("bad migration filename %q (expected NNN_name.sql)", e.Name())
		}
		v, err := strconv.Atoi(prefix)
		if err != nil {
			return nil, fmt.Errorf("bad migration version in %q: %w", e.Name(), err)
		}
		content, err := migrationsFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", e.Name(), err)
		}
		out = append(out, migration{version: v, name: e.Name(), sql: string(content)})
	}
	slices.SortFunc(out, func(a, b migration) int { return cmp.Compare(a.version, b.version) })
	return out, nil
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_version (version INTEGER NOT NULL)`); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	current, err := s.readOrSeedVersion(ctx)
	if err != nil {
		return err
	}

	ms, err := loadMigrations()
	if err != nil {
		return err
	}

	for _, m := range ms {
		if m.version <= current {
			continue
		}
		if err := s.applyMigration(ctx, m); err != nil {
			return err
		}
	}
	return nil
}

// applyMigration runs one migration's SQL and the matching version bump in a
// single transaction so a partial failure leaves schema_version consistent
// with the on-disk schema.
func (s *Store) applyMigration(ctx context.Context, m migration) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migrate to v%d: begin: %w", m.version, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("migrate to v%d (%s): %w", m.version, m.name, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE schema_version SET version=?`, m.version); err != nil {
		return fmt.Errorf("migrate to v%d: bump version: %w", m.version, err)
	}
	return tx.Commit()
}

func (s *Store) readOrSeedVersion(ctx context.Context) (int, error) {
	var v int
	err := s.db.QueryRowContext(ctx, `SELECT version FROM schema_version`).Scan(&v)
	switch {
	case err == nil:
		return v, nil
	case errors.Is(err, sql.ErrNoRows):
		v = s.detectLegacyVersion(ctx)
		if _, err := s.db.ExecContext(ctx, `INSERT INTO schema_version(version) VALUES(?)`, v); err != nil {
			return 0, fmt.Errorf("migrate: seed version: %w", err)
		}
		return v, nil
	default:
		return 0, fmt.Errorf("migrate: read version: %w", err)
	}
}

// detectLegacyVersion classifies a DB that pre-dates the schema_version table.
// Brand-new DB: 0. Pre-health entries table: 1. Entries table with health: 2.
func (s *Store) detectLegacyVersion(ctx context.Context) int {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name='entries'`).Scan(&count); err != nil || count == 0 {
		return 0
	}
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(entries)`)
	if err != nil {
		return 1
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, typ string
		var nn, dflt, pk any
		if err := rows.Scan(&cid, &name, &typ, &nn, &dflt, &pk); err != nil {
			continue
		}
		if name == "health" {
			return 2
		}
	}
	return 1
}
