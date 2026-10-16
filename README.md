# 🍃 LeafNode

Fast, keyboard-first todo system for the terminal — a single Go binary with natural-language input, a full-screen TUI, reminders, pomodoro focus timer, stats, and local-first storage. No server, no CGO, no lock-in: your tasks live in one local file.

- `core/` — shared library: `model` (task type + recurrence), `store` (bbolt persistence + undo), `parser` (natural-language parsing)
- `cmd/` — CLI commands (`leaf …`, cobra + viper)
- `internal/` — `tui` (bubbletea dashboard), `forms` (huh interactive forms), `ui` (lipgloss themes), `notify` (desktop notifications)

---

## Table of contents

1. [Features](#features)
2. [Install](#install)
3. [Quickstart](#quickstart)
4. [Commands reference](#commands-reference)
5. [Natural-language syntax](#natural-language-syntax)
6. [Priorities, tags, projects](#priorities-tags-projects)
7. [Recurring tasks](#recurring-tasks)
8. [Interactive TUI](#interactive-tui)
9. [Interactive forms](#interactive-forms)
10. [Stats, focus, reminders, daemon](#stats-focus-reminders-daemon)
11. [Backup: export / import](#backup-export--import)
12. [Themes & configuration](#themes--configuration)
13. [Data & storage](#data--storage)
14. [Shell completion](#shell-completion)
15. [Build & release](#build--release)
16. [Project structure & tech stack](#project-structure--tech-stack)
17. [Troubleshooting / FAQ](#troubleshooting--faq)

---

## Features

- One-shot adds with natural language: dates, times, priorities, tags, projects, recurrence — all in one line.
- `add -i` / `edit -i` fancy interactive forms (arrow-key selects, no flags to memorize).
- Full-screen TUI: list + kanban (grouped by priority), live filter, one-key done/trash.
- Safe deletes: `rm` trashes, `restore` brings back, `undo` reverts the last done/edit/delete, `rm --hard` only when you mean it.
- Recurring tasks roll forward automatically on `done` (daily / weekly / monthly / every Monday …).
- Stats with 14-day creation heatmap, pomodoro `focus` timer, `remind` + background `daemon` desktop notifications.
- JSON + Markdown export, JSON import. Single-file bbolt database, plain JSON task schema.
- 4 themes (`default`, `dracula`, `nord`, `light`), YAML config, per-invocation `--theme` / `--data-path` overrides, shell completion for bash/zsh/fish/powershell.

---

## Install

**Prerequisites:** Go 1.27+ on `PATH`.

```bash
# 1) easiest — builds from source, installs to ~/.local/bin/leaf
bash install.sh

# 2) manual
go build -o leaf .
sudo mv leaf /usr/local/bin/   # or: mkdir -p ~/.local/bin && mv leaf ~/.local/bin/

# 3) verify
leaf --help
leaf --version   # 1.0.0
```

Make sure the install directory is on your `PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"   # add to ~/.bashrc / ~/.zshrc
```

`install.sh` does exactly this: checks for `go`, runs `go build -o /tmp/leaf .`, moves it to `$HOME/.local/bin/leaf`, and prints the first lines of `leaf --help`.

---

## Quickstart

```bash
# natural-language add (date + time + tag + priority + project + recurrence in one line)
leaf add "ship v1 mon 5pm #work p1 +leaf daily"

# interactive form instead of remembering syntax
leaf add -i

# see what's pending
leaf list

# full-screen dashboard: j/k move, x done, d trash, tab kanban, / filter, q quit
leaf tui

# complete something (recurring tasks auto-create their next occurrence)
leaf done 1

# everything pending, including done tasks
leaf list -a

# detail, edit, trash/restore/undo
leaf show 1
leaf edit 2 --priority p1
leaf rm 3            # trash (safe)
leaf trash          # what is trashed?
leaf restore 3
leaf undo           # revert last done/edit/delete

# insight + focus + reminders
leaf stats
leaf focus 25
leaf remind --within 48
leaf daemon --every 15 &   # background watcher; Ctrl+C to stop
```

---

## Commands reference

Global flags (work on every command): `--data-path <path>`, `--theme <default|dracula|nord|light>`, `-h/--help`, `-v/--version`.

| Command | Usage | What it does |
|---|---|---|
| `add` | `leaf add [words…] [-p p1..p4] [-i]` | Parse natural language and save a task. With `-i` (or no words) opens the interactive form. `-p` overrides parsed priority. |
| `list` | `leaf list [-a]` | List pending tasks (hides `done` by default). `-a/--all` includes done tasks. Never shows trashed tasks. |
| `show` | `leaf show <id>` | Full detail: rendered task + `created`/`updated` timestamps + project + notes + `done`/`trashed` status. |
| `edit` | `leaf edit <id> [new title…] [-p p1..p4] [--project NAME] [--recur RULE\|none] [-i]` | Edit title positionally; `--priority/-p`, `--project`, `--recur` change fields; `--recur none|off` clears recurrence; `-i` opens the prefilled form. Saves undo snapshot first. |
| `done` | `leaf done <id>` | Mark done (sets `Done=true`, updates timestamp, saves undo snapshot). If the task recurs, immediately creates the next occurrence and prints `↻ next #<id> due <date> (<rule>)`. |
| `rm` | `leaf rm <id> [--hard]` | Safe default: move to trash (`undo` works). `--hard` deletes the row forever (still leaves one undo snapshot). |
| `trash` | `leaf trash` | List trashed tasks. Prints `Trash empty.` when clean. |
| `restore` | `leaf restore <id>` | Un-trash a task. |
| `undo` | `leaf undo` | Revert the **last** mutating op (`done`, `edit`, `rm`/`trash`, hard `rm`). Single level — a second `undo` reports `nothing to undo`. Prints `reverted #<id> <title>` (or `restored …` for hard deletes). |
| `export` | `leaf export [file] [--md]` | Export **all** tasks (including done) as pretty JSON (default) or Markdown (`--md`). With a file arg writes the file; without, prints to stdout. |
| `import` | `leaf import <file.json>` | Import tasks from a JSON export. IDs are reassigned (`ID=0` before insert). Prints `imported N tasks`. |
| `stats` | `leaf stats` | Totals (`total/done/pending/overdue`), counts per `P1..P4`, 14-day creation heatmap (`■` per task, `·` for empty days), overall completion %. |
| `focus` | `leaf focus [minutes]` | Pomodoro timer, default 25. Ticks every second (`MMm SSs left`), on finish prints `done! take a break.`, fires a desktop notification + beep. Stop early with Ctrl+C. |
| `remind` | `leaf remind [--within HOURS]` | Print overdue + due-within-`HOURS` (default 24) tasks, fire one desktop notification (`"<o> overdue, <s> due in <H>h"`) + beep. Prints `All clear…` when nothing is due. |
| `daemon` | `leaf daemon [--every MIN] [--within HOURS]` | Foreground watcher loop: re-opens the DB each tick (so other `leaf` commands never block on the file lock), prints `[HH:MM] overdue=X soon=Y` every tick, notifies at most once per hour per (overdue, soon) state. Defaults `--every 15`, `--within 24`. |
| `tui` | `leaf tui` | Interactive bubbletea dashboard (alt-screen). See [TUI](#interactive-tui). |
| `completion` | `leaf completion [bash\|zsh\|fish\|powershell]` | Cobra-generated shell completion. See [Shell completion](#shell-completion). |
| `help` | `leaf help [command]` | Standard cobra help. |

### Examples per command

```bash
leaf add "fix auth tomorrow 5pm #backend p1 +api"   # everything inline
leaf add "water plants every day"                   # recurrence without explicit due → due today 23:59
leaf add -i                                         # form: title, priority, project, tags, due, repeat
leaf add "read inbox" -p p2                         # flag overrides parsed priority

leaf list
leaf list -a

leaf show 4

leaf edit 4 "pay rent + new amount" --priority p1
leaf edit 4 --project life --recur weekly
leaf edit 4 --recur none                            # stop recurring
leaf edit 4 -i                                      # prefilled form

leaf done 1                                         # prints next occurrence for recurring tasks
leaf rm 3
leaf rm 9 --hard
leaf trash
leaf restore 3
leaf undo

leaf export backup.json
leaf export --md notes.md
leaf export --md            # to stdout
leaf import backup.json

leaf stats
leaf focus                  # 25 min default
leaf focus 50
leaf focus 1                # quick test
leaf remind
leaf remind --within 72
leaf daemon --every 5 --within 48
leaf tui
```

---

## Natural-language syntax

`leaf add` tokenizes the input. Recognized tokens are consumed as metadata; everything else becomes the title. Default priority is `p4`; date-only dues resolve to **23:59 local**; a bare time with no date means **today at that time**.

### Dates

| Token | Meaning |
|---|---|
| `today` | due today 23:59 (or with a time, today at that time) |
| `tomorrow`, `tmr`, `tmrw` | due next day 23:59 |
| `mon`…`sun` (+ full names `monday`…, `tues`, `thurs`) | next occurrence of that weekday (today excluded — same weekday means +7 days), 23:59 |
| `next week` | +7 days, 23:59 |
| `YYYY-MM-DD` (e.g. `2026-10-20`) | that date, 23:59 |

### Times

`5pm`, `5:30pm`, `17:30`, `9am`, `12pm` … Pattern: `H[:MM][am|pm]`. Combines with a date token (`mon 5pm`, `2026-10-20 17:30`); alone it means today at that time.

### Priority / tags / project

| Token | Meaning |
|---|---|
| `p1` `p2` `p3` `p4` | priority (default `p4`; `add -p` / `edit -p` override) |
| `#tag` | tag (repeatable: `#work #urgent`) |
| `@ctx` | also stored as a **tag** (so `@home` ≡ `#home`) |
| `+project` | project (`+leaf`, `+fitness`). Only one project per task — last `+…` wins. |

### Recurrence keywords

| Token | Stored `recur` | Initial due if none given |
|---|---|---|
| `daily`, `everyday`, `every-day`, `every day`, `repeat:daily`, `recur=daily`, `+recur=daily` | `daily` | today 23:59 |
| `weekly`, `every-week`, `every week`, `repeat:weekly` … | `weekly` | +7 days 23:59 |
| `monthly`, `every-month`, `every month` … | `monthly` | today 23:59 |
| `every mon` (any weekday), `repeat:mon` … | `mon`…`sun` | that weekday 23:59 |
| bare weekday recurrence is implied | e.g. `every fri` sets both recur + due | |

Full example:

```bash
leaf add "fix auth tomorrow 5pm #backend p1 +api weekly"
# title="fix auth"  due=tomorrow 17:00  tags=[backend]  priority=p1  project=api  recur=weekly
```

---

## Priorities, tags, projects

- **Priority** `p1` (highest) → `p4` (lowest, default). Rendered color-coded per theme (`P1` red/bold … `P4` dim). Kanban columns are exactly these four.
- **Tags** come from `#x` and `@x` tokens, shown as `#x #y`. Searchable in the TUI filter (matches title + tags + project).
- **Project** is a single string from `+name`, shown as `+name` and in `show` output. Change with `edit --project NAME`.

Rendered line format (`list`, `show`, `remind`):

```
<ID> <○|●> <P1..P4> <title> [#tags] [+project] [↻recur] [due …|overdue …]
```

`●` = done (title struck through), `○` = pending; dues within 24h highlighted; past dues show `overdue …`.

---

## Recurring tasks

Stored as `recur` on the task: `daily`, `weekly`, `monthly`, or a weekday (`mon`…`sun`).

- **Creating:** any recurrence token above, the form's Repeat select (`none|daily|weekly|monthly|mon|fri`), or `edit --recur RULE`.
- **Completing:** `leaf done <id>` marks the old row done and inserts a **new pending row** with `Due = NextDue()` computed from the *old due date* (not from now): `daily` +1 day, `weekly` +7 days, `monthly` +1 month, weekday → next such weekday (same-day rolls +7).
- **Stopping:** `leaf edit <id> --recur none` (or `off`).
- Quirk worth knowing: completing a task whose old due is far in the past rolls forward from that old due, which may itself already be overdue — just `done` it again or `edit` the date.

---

## Interactive TUI

```bash
leaf tui
```

Starts in `pending` mode. Two views: **list** and **kanban** (columns P1–P4, up to 10 rows, cursor moves across all cards; `tab` toggles).

| Key | Action |
|---|---|
| `j` / `↓`, `k` / `↑` | move cursor |
| `x` / `space` | toggle done on current task |
| `d` | trash current task |
| `1` / `2` / `3` | filter: all / pending / done |
| `tab` | switch list ↔ kanban |
| `/` then typing | live filter (title + tags + project); `enter`/`esc` confirm, `backspace` edits |
| `q` / `ctrl+c` | quit |

Header shows mode + visible count; overdue rows are flagged `!overdue`; the footer always shows the key hints. List view truncates after ~30 rows (`… +N more` — refine with `/`).

---

## Interactive forms

Powered by `huh`; both abort cleanly (`aborted`) on empty title / cancel.

- `leaf add -i` — fields: Title · Priority (`p1`–`p4`, default `p4`) · Project · Tags (comma-separated) · Due (natural text: `today`, `tomorrow`, `mon`, `2026-10-20`, `5pm`) · Repeat (`none|daily|weekly|monthly|mon|fri`). Due/tags text is re-parsed, so `tomorrow 5pm #a, #b` works in one box.
- `leaf edit -i` — same fields prefilled from the task; Due accepts `YYYY-MM-DD HH:MM` or natural text; Repeat `none` clears recurrence; empty Due box clears the due date.

---

## Stats, focus, reminders, daemon

**`leaf stats`** — one screen: `total/done/pending/overdue`, `P1:P2:P3:P4` counts, per-day created counts for the last 14 days (`■` blocks, `·` for zero), `completion N%`. (Trashed tasks excluded from done/overdue math; totals include them via `List(true)`.)

**`leaf focus [minutes]`** — Pomodoro countdown (default 25). Prints `focus Nm — Ctrl+C to stop`, redraws `MMm SSs left` each second, then `done! take a break.` + desktop notification + beep. `focus 1` is handy for testing notifications.

**`leaf remind [--within 24]`** — one-shot check over pending, un-trashed tasks with dues: prints each overdue / due-within-window task, then one summary line + desktop notification + beep (`"<o> overdue, <s> due in <H>h"`). Zero dues → `All clear. No due tasks.`

**`leaf daemon [--every 15] [--within 24]`** — same check in a loop for the background. Each tick it closes the startup DB handle and re-opens per tick (concurrent `leaf` commands never block), prints `[HH:MM] overdue=X soon=Y`, and notifies at most once per hour per distinct `(overdue, soon)` state. Run with `&`, stop with Ctrl+C / `kill`.

Notifications use `beeep`: native popup where supported, stdout fallback (`🔔 title: msg`), plus a best-effort beep.

---

## Backup: export / import

```bash
leaf export backup.json      # pretty-printed JSON array of tasks (all, incl. done)
leaf export --md notes.md    # Markdown checklist
leaf export --md             # same to stdout
leaf import backup.json      # re-insert all; IDs reassigned → "imported N tasks"
```

Markdown shape:

```md
# LeafNode export

- [x] #1 ship v1 #work (due 2026-10-19)
- [ ] #2 gym #health (due 2026-10-17)
```

Task JSON schema (this is also the on-disk bbolt record format):

```json
{
  "id": 5,
  "title": "ship v1",
  "priority": "p1",
  "tags": ["work"],
  "project": "leaf",
  "due": "2026-10-20T17:00:00+05:30",
  "recur": "daily",
  "done": false,
  "created_at": "2026-10-16T19:18:00+05:30",
  "updated_at": "2026-10-16T19:18:00+05:30"
}
```

`notes` / `trashed` are omitted when empty/false. Tip: keep `backup.json` in git or a dotfiles repo; restore anywhere with `import`.

---

## Themes & configuration

Themes: `default` (dark), `dracula`, `nord`, `light`. They recolor priorities, done strike-through, IDs, dues, overdue, tags. Precedence: `--theme` flag > config file > `default`.

```bash
leaf --theme dracula list
leaf --theme nord tui
```

Config file (viper, YAML — first found wins):

- `~/.config/leafnode/config.yaml`
- `./config.yaml` (project-local override, handy for demos)

```yaml
# ~/.config/leafnode/config.yaml
theme: dracula
data-path: /home/you/.local/share/leafnode/data.db
```

| Key | Default | Meaning |
|---|---|---|
| `theme` | `default` | `default\|dracula\|nord\|light` |
| `data-path` | `~/.local/share/leafnode/data.db` | bbolt database path |

Any command accepts `--data-path` for one-off DBs (demos, tests, second workspace):

```bash
leaf --data-path /tmp/demo.db add "try me today"
```

---

## Data & storage

- **Database:** single bbolt file, default `~/.local/share/leafnode/data.db` (created with `0600`, parent dirs auto-created). Buckets: `tasks` (JSON records keyed by auto-increment ID) and `meta` (holds the single `last_undo` snapshot).
- **Undo model:** single-level. `done`, `edit`, `rm`/`trash` snapshot the pre-change task; hard `rm` snapshots the deleted task; `undo` restores/reverts it, then clears the slot. There is deliberately no multi-level history.
- **Listing semantics:** `list` hides done + trashed; `list -a` adds done back; `trash` shows only trashed; `export` includes everything non-trashed (done included); `remind`/`daemon` only consider pending, un-trashed tasks with a due date.
- **Portability:** copy `data.db` to a new machine (same `leaf` binary arch) and it just works. For cross-checking, prefer `export` JSON.

---

## Shell completion

```bash
# bash (system-wide)
leaf completion bash | sudo tee /etc/bash_completion.d/leaf > /dev/null

# bash (current user)
leaf completion bash > ~/.local/share/bash-completion/completions/leaf

# zsh (with oh-my-zsh / fpath)
leaf completion zsh > "${fpath[1]}/_leaf"

# fish / powershell
leaf completion fish > ~/.config/fish/completions/leaf.fish
leaf completion powershell | Out-String | Invoke-Expression
```

Then restart the shell (or `exec $SHELL`) and `leaf <TAB>` completes commands + flags.

---

## Build & release

```bash
go build -o leaf .        # local binary, needs Go 1.27+
go vet ./...              # static checks
goreleaser build --snapshot --clean   # snapshot build (no publish)
```

Release config (`goreleaser.yaml`, v2 schema): builds `leaf` from `.` for linux/darwin/windows × amd64/arm64 with `-s -w`, archives named `leafnode_<OS>_<Arch>` containing `README.md`, plus `checksums.txt`.

---

## Project structure & tech stack

```
LeafNode/
├── main.go                  # entrypoint → cmd.Execute()
├── cmd/                     # cobra commands: root, add, list, done_rm, edit_trash,
│                            #   show_io, stats_focus, remind, daemon, tui
├── core/
│   ├── model/task.go        # Task struct, IsOverdue(), NextDue()
│   ├── parser/parser.go     # natural-language tokenizer
│   └── store/store.go       # bbolt open/add/list/get/update/trash/restore/undo
├── internal/
│   ├── tui/model.go         # bubbletea dashboard (list + kanban + filter)
│   ├── forms/forms.go       # huh add/edit forms
│   ├── ui/styles.go         # lipgloss task rendering
│   ├── ui/theme.go          # 4 palettes
│   └── notify/notify.go     # beeep notifications + beep
├── install.sh               # Go-based installer → ~/.local/bin/leaf
└── README.md
```

| Concern | Library |
|---|---|
| CLI framework | `cobra` + `viper` (flags, config, `completion`) |
| TUI / styling / forms | `bubbletea` + `bubbles`, `lipgloss`, `huh` |
| Storage | `bbolt` (pure Go, single file, no CGO) |
| Notifications | `beeep` (native popup + beep, stdout fallback) |

---

## Troubleshooting / FAQ

- **`go not found` from `install.sh`** — install Go 1.27+ first, then re-run.
- **`leaf: command not found`** — `~/.local/bin` isn't on `PATH`; add the export line above and restart the shell.
- **`task N not found`** — the ID doesn't exist (maybe in trash or a different `--data-path` DB). Check `leaf list -a` / `leaf trash`.
- **`nothing to undo`** — only one undo level exists, and it's consumed after use; hard deletes older than the last op can't be recovered (keep `export` backups).
- **Notifications don't pop** — headless/SSH sessions often lack a notifier; `leaf` falls back to printing `🔔 …` on stdout, which is expected.
- **`daemon` seems silent** — it prints one `[HH:MM] …` line per `--every` interval and dedupes popups per hour; test faster with `--every 1`.
- **Weird due time** — date-only input = 23:59 local; if you typed `5` meaning 5am, add `am` explicitly; check the echoed `due …` line after `add`.
- **TUI looks broken** — needs a true-color, UTF-8 terminal; try `--theme light` on bright backgrounds and a font with `○●■↻` glyphs.
- **Start clean** — `rm ~/.local/share/leafnode/data.db` (or point `--data-path` at a fresh file). Back up first with `leaf export`.
