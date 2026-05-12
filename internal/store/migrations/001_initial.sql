CREATE TABLE entries (
    date TEXT PRIMARY KEY,
    body TEXT NOT NULL,
    mood INTEGER,
    tags TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE VIRTUAL TABLE entries_fts USING fts5(date, body, tags);
