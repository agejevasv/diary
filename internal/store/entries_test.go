package store

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(context.Background(), path, "test-passphrase")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func ptr[T any](v T) *T { return &v }

func TestUpsertAndGet(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	e := &Entry{
		Date:   "2026-05-12",
		Body:   "hello world",
		Mood:   ptr(4),
		Health: ptr(3),
		Tags:   []string{"work", "travel"},
	}
	if err := s.Upsert(ctx, e); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	got, err := s.Get(ctx, "2026-05-12")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got == nil {
		t.Fatal("Get returned nil for an existing entry")
	}
	if got.Body != e.Body {
		t.Errorf("Body: got %q want %q", got.Body, e.Body)
	}
	if got.Mood == nil || *got.Mood != *e.Mood {
		t.Errorf("Mood: got %v want %v", got.Mood, e.Mood)
	}
	if got.Health == nil || *got.Health != *e.Health {
		t.Errorf("Health: got %v want %v", got.Health, e.Health)
	}
	if !reflect.DeepEqual(got.Tags, e.Tags) {
		t.Errorf("Tags: got %v want %v", got.Tags, e.Tags)
	}
}

func TestGetMissing(t *testing.T) {
	s := newTestStore(t)
	got, err := s.Get(context.Background(), "1999-01-01")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for missing entry, got %+v", got)
	}
}

func TestUpsertOverwrites(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	if err := s.Upsert(ctx, &Entry{Date: "2026-05-12", Body: "first"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Upsert(ctx, &Entry{Date: "2026-05-12", Body: "second", Mood: ptr(5)}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, "2026-05-12")
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != "second" {
		t.Errorf("Body: got %q want %q", got.Body, "second")
	}
	if got.Mood == nil || *got.Mood != 5 {
		t.Errorf("Mood: got %v want 5", got.Mood)
	}
}

func TestDatesInMonth(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	for _, d := range []string{"2026-04-30", "2026-05-01", "2026-05-15", "2026-06-01"} {
		if err := s.Upsert(ctx, &Entry{Date: d, Body: "x"}); err != nil {
			t.Fatal(err)
		}
	}

	got, err := s.DatesInMonth(ctx, 2026, time.May)
	if err != nil {
		t.Fatalf("DatesInMonth: %v", err)
	}
	wantDates := map[string]bool{"2026-05-01": true, "2026-05-15": true}
	if len(got) != len(wantDates) {
		t.Errorf("count: got %d want %d", len(got), len(wantDates))
	}
	for d := range wantDates {
		if _, ok := got[d]; !ok {
			t.Errorf("missing %s", d)
		}
	}
	for d := range got {
		if !wantDates[d] {
			t.Errorf("unexpected %s in May query", d)
		}
	}
}

func TestSearchFindsBodyAndRespectsTags(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	if err := s.Upsert(ctx, &Entry{Date: "2026-05-12", Body: "had ramen for lunch", Tags: []string{"food"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Upsert(ctx, &Entry{Date: "2026-05-13", Body: "pasta for dinner", Tags: []string{"food"}}); err != nil {
		t.Fatal(err)
	}

	hits, err := s.Search(ctx, "ramen", 10)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("ramen: expected 1 hit, got %d (%+v)", len(hits), hits)
	}
	if hits[0].Date != "2026-05-12" {
		t.Errorf("date: got %s", hits[0].Date)
	}

	hits, err = s.Search(ctx, "food", 10)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 2 {
		t.Errorf("food tag: expected 2 hits, got %d", len(hits))
	}
}

func TestWrongPassphraseFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	ctx := context.Background()

	s, err := Open(ctx, path, "correct")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.Upsert(ctx, &Entry{Date: "2026-01-01", Body: "x"}); err != nil {
		t.Fatal(err)
	}
	s.Close()

	if _, err := Open(ctx, path, "wrong"); err == nil {
		t.Fatal("Open with wrong passphrase should fail")
	}
}
