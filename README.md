# 🍃 LeafNode

Insane todo system in Go 1.27: terminal CLI.

- `core/` — shared library (`model`, `store`, `parser`)
- `cmd/`, `internal/` — the CLI (`leaf`)

CLI stack: `cobra` + `viper` + `bubbletea`/`bubbles`/`lipgloss`/`huh` + `bbolt` (single file, no CGO).

## Install

```bash
bash install.sh
# or
go build -o leaf . && sudo mv leaf /usr/local/bin/
```

## Quickstart

```bash
leaf add "ship v1 mon 5pm #work p1 +leaf daily"
leaf add -i                    # fancy form
leaf list
leaf tui        # j/k move, x done, d trash, tab kanban, / filter, q quit
leaf done 1     # recurring tasks auto-roll to next occurrence
leaf stats
leaf focus 25
leaf remind     # system notification for overdue + due-soon
leaf daemon --every 15 &       # background watcher
```

## Natural language

`today`, `tomorrow`, `mon..sun`, `next week`, `2026-10-20`, `5pm`/`17:30`,
`p1-p4`, `#tag`, `@ctx`, `+project`, `daily`/`weekly`/`monthly`/`every mon`/`repeat:daily`.

## Commands

add (-i), list (-a), done, edit (-i, --recur), rm (--hard), trash, restore, undo,
show, export (--md), import, stats, focus, remind, daemon, tui, completion

## Data

- DB: `~/.local/share/leafnode/data.db` (bbolt)
- Config: `~/.config/leafnode/config.yaml` (`theme: default|dracula|nord|light`)

## Release

```bash
goreleaser build --snapshot --clean
```
