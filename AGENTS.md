# AGENTS.md

Working notes for coding agents in this repository.

`README.md` is the project overview. `.agents/skills/xclip/SKILL.md` teaches agents how to
*operate* the xclip CLI (ingest, tag, retrieve). This file is about *changing the codebase*.

## Build / test / package

- Go 1.27+ (MyGo CLI is declared as a Go `tool` in `go.mod`; no Node/npm frontend toolchain needed).
- `go test ./...` and `go tool mygo vet` must pass before a change is done.
- `./scripts/package-app.sh --install` builds the `mygo_nowebview` release app (skipping DMG) and CLI, updates
  `/Applications/XClip.app` and `~/.local/bin/xclip`, and cleans up temporary `.build/mygo`
  and `.build/xclip` artifacts; run it after every code/feature change (not docs-only edits)
  instead of leaving debug builds or duplicate bundles behind. The app icon comes from
  `resources/icon.png`.
- `go tool mygo dev` runs the desktop app during development; `go run ./cmd/xclip ...` runs the CLI.

## Architecture

`internal/core` is the data layer: SQLite through `github.com/egoist/mygo/plugins/sqlite`, an
entry/asset/document model, content-addressed blobs, ingestion, search, and v1 migration.
`internal/service` manages the shared SQLite runtime, file watching, read-only Quick Look/Share
copies, and AVFoundation video thumbnail caching.
`internal/uiapp` is the pure-Go MyGo 1.0 Native UI (`github.com/egoist/mygo/ui`, `style`,
`ui/markdown`, `ui/editor`, `ui/video`, `ui/command`, `plugins/sfsymbols`, `plugins/preferences`).
`cmd/app` is the MyGo native app entry; `cmd/xclip` is the CLI. Both the app and the CLI open the
same library directory.

The library root contains `library.db` and `blobs/`. Originals are copied in; the source path is
provenance only. Do not make display or search depend on the original file.

## House rules

- **Language**: docs are English; code comments and all CLI/App strings are Chinese by design.
  Do not translate either direction as a drive-by change.
- **Schema**: migrations are incremental through `PRAGMA user_version`, never backward. v2 uses
  `library.db`, separate from the v1 `xclip.db`.
- **CLI output is a contract**: `--json` carries `schema_version=2`; text and summaries are never
  truncated; each asset exposes `local_path`; output stays free of author/metrics noise.
  `summary` is validated as English, 1–2 sentences, ≤400 characters. Tags are (English slug +
  Chinese name) pairs, unique both ways.
- **Search**: FTS5 trigram handles terms of three or more characters; shorter terms fall back to
  substring matching. Add cases for CJK, mixed text, and code identifiers next to the behavior
  you touch.
- **Media & Markdown safety**: Markdown renders natively through `ui/markdown` and resolves relative
  images/links strictly against assets owned by the entry (never arbitrary filesystem paths); archived
  HTML/SVG stay source text and never execute.
- **Tests**: data-layer behavior in `internal/core`, service/preview caching in `internal/service`,
  CLI flow in `cmd/xclip`, and native UI flows in `internal/uiapp` (`ui.NewTester`). Add cases next
  to the behavior you change.
