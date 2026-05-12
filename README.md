# diary

TUI diary. Encrypted SQLite, one entry per day, edited in `$EDITOR`.

## Build deps

- Go ≥ 1.22
- A C compiler (CGO). SQLCipher and its crypto backend are bundled by
  `mutecomm/go-sqlcipher/v4` — no system SQLCipher or OpenSSL needed.

## Build & run

```sh
go build -tags sqlite_fts5 -o diary .
./diary
```

The `sqlite_fts5` tag enables FTS5 in the bundled SQLCipher (needed for search).

DB lives at `~/.config/diary/diary.db` (respects `$XDG_CONFIG_HOME`).
First run creates the passphrase; there is no recovery if you forget it.
