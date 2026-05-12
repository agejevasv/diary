.PHONY: build test

# Silence warnings from the bundled SQLCipher C amalgamation.
export CGO_CFLAGS = -Wno-discarded-qualifiers -Wno-stringop-overflow

build:
	go build -tags sqlite_fts5 -o diary .

test:
	go test -tags sqlite_fts5 ./...
