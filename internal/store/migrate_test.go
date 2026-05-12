package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"testing"
)

// seedLegacyV1DB writes a database with the v1 schema (no schema_version
// table, no health column) so we can verify the migration framework correctly
// classifies and upgrades it.
func seedLegacyV1DB(t *testing.T, path, passphrase string) {
	t.Helper()
	dsn := fmt.Sprintf("%s?_pragma_key=%s&_pragma_cipher_page_size=4096",
		path, url.QueryEscape(passphrase))
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	ctx := context.Background()
	stmts := []string{
		`CREATE TABLE entries (
			date TEXT PRIMARY KEY,
			body TEXT NOT NULL,
			mood INTEGER,
			tags TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE VIRTUAL TABLE entries_fts USING fts5(date, body, tags)`,
		`INSERT INTO entries(date, body, mood, tags, created_at, updated_at)
			VALUES ('2025-01-01', 'legacy entry', 3, 'old', '2025-01-01T00:00:00Z', '2025-01-01T00:00:00Z')`,
	}
	for _, q := range stmts {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatalf("seed: %v (%s)", err, q)
		}
	}
}

func TestMigrateFromV1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	const pass = "secret"
	seedLegacyV1DB(t, path, pass)

	// Open via the real entry point — migration runs.
	s, err := Open(context.Background(), path, pass)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	// schema_version should now exist and be at the latest version.
	var v int
	if err := s.db.QueryRow(`SELECT version FROM schema_version`).Scan(&v); err != nil {
		t.Fatalf("read schema_version: %v", err)
	}
	ms, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	want := ms[len(ms)-1].version
	if v != want {
		t.Errorf("version: got %d want %d", v, want)
	}

	// The pre-existing entry must survive intact, with health=nil (newly added).
	e, err := s.Get(context.Background(), "2025-01-01")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if e == nil {
		t.Fatal("legacy entry missing after migration")
	}
	if e.Body != "legacy entry" {
		t.Errorf("body: got %q want %q", e.Body, "legacy entry")
	}
	if e.Health != nil {
		t.Errorf("health: got %d want nil", *e.Health)
	}
}

func TestMigrateFreshDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.db")
	s, err := Open(context.Background(), path, "p")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	var v int
	if err := s.db.QueryRow(`SELECT version FROM schema_version`).Scan(&v); err != nil {
		t.Fatalf("read schema_version: %v", err)
	}
	ms, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if want := ms[len(ms)-1].version; v != want {
		t.Errorf("version: got %d want %d", v, want)
	}
}
