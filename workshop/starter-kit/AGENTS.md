# Agent Instructions

This repository contains Go learning examples and a small QR webserver.

## Stack

- **Language:** Go 1.21+
- **Modules:** Single module at repo root
- **Packages:** `hello.go` (main), `webserver/`, `pointers/`

## Commands

```bash
# Build all packages
go build ./...

# Run tests
go test ./... -v

# Run webserver locally
go run ./webserver/...
# → http://localhost:1718

# Run hello example
go run hello.go
```

## Development conventions

- Match existing formatting in each file (tabs in webserver, spaces in hello.go — follow the file you're editing)
- Prefer small, focused changes over drive-by refactors
- Run `go test` for packages you modify before declaring work complete
- Use table-driven tests for HTTP handlers and pure functions

## Git workflow

- Branch naming: `feature/<ticket>-<short-description>` or `fix/<ticket>-<short-description>`
- PRs should include: summary, test plan checklist, linked issue
- Do not commit secrets or API keys

## When using Agent

1. Use **Ask** mode to explore unfamiliar code before editing
2. Use **Plan** mode for multi-file changes — save plans to `docs/plans/`
3. State verification commands explicitly (e.g. `go test ./webserver/...`)
4. Only modify files relevant to the task

## Project layout

```
hello.go           # Go tour-style examples
webserver/         # HTTP QR code generator
pointers/          # Pointers, structs, slices examples
workshop/          # Cursor team workshop materials (do not modify unless asked)
```
