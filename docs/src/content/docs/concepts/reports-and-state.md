---
title: Reports and state
description: The ~/.local/state/automations/ directory tree, run ID collision suffixes, the verdict line convention, and light Markdown rendering in the TUI.
sidebar:
  order: 5
---

All runtime state — clock heartbeat, per-automation next slot, and every run's report, metadata, prompt, and logs — lives outside the registry under `~/.local/state/automations/` (overridable via `AUTOMATIONS_STATE_DIR`).

## State directory tree

```text
~/.local/state/automations/
├── tick.state                          # daemon heartbeat: {"last_tick_at": "..."}
├── launchd.log                         # tick logs, spawned runs' stdout/stderr, notification errors
└── <slug>/
    ├── state.json                      # {"next_at": "...", "schedule": "...", "timezone": "..."}
    └── runs/
        └── <YYYYMMDDTHHMMSS>/          # one folder per run (e.g. 20261209T230004)
            ├── meta.json               # status, trigger, times, duration, exit_code, pid, error
            ├── prompt.txt              # exact prompt text (and AUTOMATION_PROMPT_FILE for command)
            ├── report.md               # human-readable report (absent for missed runs)
            ├── journal.log             # precheck stdout/stderr + agent/command stderr
            └── output.json             # ante only: raw JSON event stream before extraction
```

Every JSON file (`tick.state`, `state.json`, and `meta.json`) is written atomically via `<file>.tmp-<pid>` and `os.Rename` (2-space indented with a trailing newline), so a crash midway never leaves a torn state file behind.

### Run IDs and collision suffixes

`state.RunID(startedAt)` formats the run's start timestamp (in the automation's timezone) at one-second resolution: `YYYYMMDDTHHMMSS` (Go layout `20060102T150405`, for example `20261209T230004`).

`Dir.StartRun` claims the directory atomically with `os.Mkdir` (never `os.MkdirAll`). If two runs for the same slug start within the same second, the second caller receives `fs.ErrExist` and takes the next numeric suffix: `-2`, `-3`, and so on (for example `20261209T230004-2`).

`Dir.ListRuns` sorts runs newest `started_at` first, breaking ties by ID ascending. Unreadable run directories are skipped so a single corrupted run cannot hide the rest of the history.

### Retention

Run directories are never deleted automatically: a new run leaves the old ones in place, and only `automation prune <slug> --keep N` or `--older-than DAYS` (or deleting the automation, which removes its whole state directory) removes them. `prune` always keeps the latest run.

### Runs without a report

- A `missed` run writes only `meta.json` — no agent started, so `prompt.txt`, `report.md`, and `journal.log` are not created.
- In the CLI, `automation report <slug> <id>` exits `1` when `report.md` does not exist.
- In the TUI (detail pane and full report view), missing or empty reports show why the run ended without one:
  - `missed`: `Missed run: the agent was not launched, there is no report.` (French `Exécution manquée : l'agent n'a pas été lancé, il n'y a pas de rapport.`)
  - `running`: `Run in progress: the report is not written yet.` (French `Exécution en cours : le rapport n'est pas encore écrit.`)
  - Every other status (`failed`, `timeout`, `interrupted`, `skipped_precheck`): the status glyph and label, then `meta.json`'s `error` when set — for example `✗ failed: exit code 1` or `⏱ timed out: cap of 5 min reached` (French `✗ échec : code de sortie 1`, `⏱ délai dépassé : plafond de 5 min atteint`) — followed, when `journal.log` is not blank, by a `journal:` (French `journal :`) block holding its last ten lines (the agent's stderr, the precheck's output), led by `…` when earlier lines were dropped. A missing or unreadable journal leaves the status line alone.
  - This explanation is not a verdict: the detail pane shows no `verdict:` line above it.

## The verdict line convention

`state.Verdict` (`internal/state/state.go`) is the verdict of a report: the **first non-empty trimmed line** of `report.md`. The TUI detail pane (`verdict:`; French `verdict :`), the end-of-run macOS notification (its message) and the TUI list all take it from there.

If that line begins with one of the recognized verdict signs, the TUI styles the entire `verdict:` (`verdict :`) line bold in the corresponding color (`verdictStyle` in `internal/tui/color.go`), and the glyph of the run — at the end of its row in the list, in `last:` (`dernière :`) in the detail pane, in the history, in the `LAST` (`DERNIER`) cell of `automation list` — takes the same color when the run is `completed` (`tui.RunColor`): a yellow report is a yellow `✓` everywhere. The glyph stays the status's sign. A run that failed, timed out or was interrupted keeps its status color whatever its partial report says.

| Opening sign | TUI verdict color (ANSI 256) | Typical meaning |
|---|---|---|
| `🟢` | Bold green (`10`) | Succeeded / all clear |
| `🟡` or `⚠` / `⚠️` | Bold yellow (`11`) | Partially done / warning / attention needed |
| `🔴` | Bold red (`9`) | Failed / action required |
| *(anything else)* | Bold default foreground | Plain summary line |

Asking prompt agents to open their answer with a single verdict line — as in `examples/inventory.toml` (`Start your answer with one line: 🟢 done, 🟡 partly done, or 🔴 failed.`) — makes both the TUI and macOS notification banners readable at a glance.

## Light Markdown rendering in the TUI

`report.md` is stored on disk as plain Markdown and printed verbatim by `automation report <slug>`. When displayed inside the terminal interface (the detail pane's report preview, the verdict line, and the full-screen report view), `renderMarkdown` in `internal/tui/markdown.go` renders a lightweight Markdown subset:

- **Headings** (`#` through `######` at the start of a line) — leading `#` markers are stripped and the heading text is rendered **bold** (with inline spans resolved).
- **Bold** (`**text**`) — markers are stripped and the enclosed text is rendered **bold** (including nested inline spans such as `` **a `b` c** ``).
- **Emphasis** (`*text*` and `_text_`) — markers are stripped. Underscore emphasis matches only at word boundaries so identifiers like `snake_case` stay untouched.
- **Inline code** (`` `code` ``) — backticks are stripped.
- **Bordered tables** — pipe-delimited Markdown tables (header row, `:?-+:?` separator row with matching column count, and body rows; `\|` escapes a literal pipe inside a cell) are rendered as aligned bordered tables with bold headers, 1-space horizontal cell padding, and dimmed borders. Tables wider than the viewport are automatically wrapped to the pane width.

List bullets, unmatched markers (such as `a ** b`), and plain text are preserved verbatim.

---

*Source of truth: `internal/state/state.go`, `internal/runner/runner.go`, `internal/tui/markdown.go`, `internal/tui/views.go`, `internal/tui/color.go`.*
