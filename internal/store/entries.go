package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// Entry is one diary entry.
type Entry struct {
	Date    string
	Body    string
	Mood    *int
	Health  *int
	Tags    []string
	Created time.Time
	Updated time.Time
}

// Get returns the entry for the given YYYY-MM-DD date, or (nil, nil) if absent.
func (s *Store) Get(ctx context.Context, date string) (*Entry, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT date, body, mood, health, tags, created_at, updated_at FROM entries WHERE date=?`, date)
	var e Entry
	var mood, health sql.NullInt64
	var tags, created, updated string
	if err := row.Scan(&e.Date, &e.Body, &mood, &health, &tags, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if mood.Valid {
		m := int(mood.Int64)
		e.Mood = &m
	}
	if health.Valid {
		h := int(health.Int64)
		e.Health = &h
	}
	e.Tags = splitTags(tags)
	e.Created, _ = time.Parse(time.RFC3339, created)
	e.Updated, _ = time.Parse(time.RFC3339, updated)
	return &e, nil
}

// Upsert inserts a new entry or updates an existing one keyed by date.
func (s *Store) Upsert(ctx context.Context, e *Entry) error {
	now := time.Now().UTC().Format(time.RFC3339)
	var mood, health sql.NullInt64
	if e.Mood != nil {
		mood = sql.NullInt64{Int64: int64(*e.Mood), Valid: true}
	}
	if e.Health != nil {
		health = sql.NullInt64{Int64: int64(*e.Health), Valid: true}
	}
	tags := joinTags(e.Tags)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO entries(date, body, mood, health, tags, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(date) DO UPDATE SET
			body=excluded.body, mood=excluded.mood, health=excluded.health, tags=excluded.tags, updated_at=excluded.updated_at`,
		e.Date, e.Body, mood, health, tags, now, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM entries_fts WHERE date=?`, e.Date); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO entries_fts(date, body, tags) VALUES(?, ?, ?)`, e.Date, e.Body, tags); err != nil {
		return err
	}
	return tx.Commit()
}

// EntrySummary is the calendar-level view of an entry: enough to render the
// month grid and selected-day footer without loading the body.
type EntrySummary struct {
	Mood   *int
	Health *int
	Tags   []string
}

// DatesInMonth returns metadata for every entry whose date falls in the month.
func (s *Store) DatesInMonth(ctx context.Context, year int, month time.Month) (map[string]EntrySummary, error) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	end := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	rows, err := s.db.QueryContext(ctx,
		`SELECT date, mood, health, tags FROM entries WHERE date >= ? AND date < ?`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]EntrySummary{}
	for rows.Next() {
		var d, tags string
		var m, h sql.NullInt64
		if err := rows.Scan(&d, &m, &h, &tags); err != nil {
			return nil, err
		}
		meta := EntrySummary{Tags: splitTags(tags)}
		if m.Valid {
			v := int(m.Int64)
			meta.Mood = &v
		}
		if h.Valid {
			v := int(h.Int64)
			meta.Health = &v
		}
		out[d] = meta
	}
	return out, rows.Err()
}

// PrevDate returns the date of the nearest entry strictly before `date`, or "" if none.
func (s *Store) PrevDate(ctx context.Context, date string) (string, error) {
	return s.adjacentDate(ctx, `SELECT date FROM entries WHERE date < ? ORDER BY date DESC LIMIT 1`, date)
}

// NextDate returns the date of the nearest entry strictly after `date`, or "" if none.
func (s *Store) NextDate(ctx context.Context, date string) (string, error) {
	return s.adjacentDate(ctx, `SELECT date FROM entries WHERE date > ? ORDER BY date ASC LIMIT 1`, date)
}

func (s *Store) adjacentDate(ctx context.Context, query, date string) (string, error) {
	var d string
	if err := s.db.QueryRowContext(ctx, query, date).Scan(&d); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return d, nil
}

// SearchHit is one FTS5 search result with a date and rendered snippet.
type SearchHit struct {
	Date    string
	Snippet string
}

// Search runs an FTS5 MATCH against body and tags, returning up to `limit` hits ordered newest-first.
func (s *Store) Search(ctx context.Context, query string, limit int) ([]SearchHit, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT date, snippet(entries_fts, 1, '[', ']', '…', 8)
		FROM entries_fts WHERE entries_fts MATCH ?
		ORDER BY date DESC LIMIT ?`, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SearchHit
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.Date, &h.Snippet); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func splitTags(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func joinTags(ts []string) string { return strings.Join(ts, ",") }
