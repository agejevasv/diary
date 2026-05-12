package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRekey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rk.db")
	ctx := context.Background()

	// Open with original passphrase, write an entry.
	s, err := Open(ctx, path, "old-pass")
	if err != nil {
		t.Fatalf("initial Open: %v", err)
	}
	if err := s.Upsert(ctx, &Entry{Date: "2026-05-12", Body: "secret note"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// Rekey to a new passphrase.
	if err := s.Rekey(ctx, "new-pass"); err != nil {
		t.Fatalf("Rekey: %v", err)
	}
	s.Close()

	// Old passphrase must no longer unlock.
	if _, err := Open(ctx, path, "old-pass"); err == nil {
		t.Error("Open with old passphrase should fail after rekey")
	}

	// New passphrase unlocks, entry intact.
	s2, err := Open(ctx, path, "new-pass")
	if err != nil {
		t.Fatalf("Open with new passphrase: %v", err)
	}
	defer s2.Close()
	e, err := s2.Get(ctx, "2026-05-12")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if e == nil || e.Body != "secret note" {
		t.Errorf("entry lost or altered: %+v", e)
	}
}

func TestVerifyPassphrase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.db")
	ctx := context.Background()
	s, err := Open(ctx, path, "correct")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if err := s.VerifyPassphrase(ctx, "correct"); err != nil {
		t.Errorf("correct passphrase should verify, got: %v", err)
	}
	if err := s.VerifyPassphrase(ctx, "wrong"); err == nil {
		t.Error("wrong passphrase should fail to verify")
	}
}

func TestRekeyEscapesQuotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rk.db")
	ctx := context.Background()
	s, err := Open(ctx, path, "x")
	if err != nil {
		t.Fatal(err)
	}
	tricky := "it's a 'tricky' pass"
	if err := s.Rekey(ctx, tricky); err != nil {
		t.Fatalf("Rekey with quote-containing passphrase: %v", err)
	}
	s.Close()

	if _, err := Open(ctx, path, tricky); err != nil {
		t.Fatalf("Open with new tricky passphrase: %v", err)
	}
}
