package ui

import (
	"context"
	"time"

	"diary/internal/store"
)

// entryStore is the minimum surface the UI layer needs from the persistence
// layer. Sub-models accept this interface so they can be wired against a fake
// in tests without taking a dependency on *store.Store.
type entryStore interface {
	Get(ctx context.Context, date string) (*store.Entry, error)
	Upsert(ctx context.Context, e *store.Entry) error
	DatesInMonth(ctx context.Context, year int, month time.Month) (map[string]store.EntrySummary, error)
	PrevDate(ctx context.Context, date string) (string, error)
	NextDate(ctx context.Context, date string) (string, error)
	Search(ctx context.Context, query string, limit int) ([]store.SearchHit, error)
}
