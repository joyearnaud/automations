---
title: Go as the implementation language
description: Why automation is written in Go as a single compiled binary rather than Python or Rust.
sidebar:
  order: 2
---

## Decision

Implement `automation` in **Go** (`go 1.27.1` in `go.mod`) as a single compiled executable (`cmd/automation`) built on a small set of direct dependencies:

- `github.com/BurntSushi/toml` — TOML decoding with unknown-key detection (`md.Undecoded()`).
- `github.com/robfig/cron/v3` — standard 5-field cron parsing and evaluation.
- `github.com/charmbracelet/bubbletea`, `bubbles`, `lipgloss`, and `github.com/muesli/termenv` — the full-screen two-pane terminal UI, viewports, key bindings, and ANSI 256 styling.
- `golang.org/x/text` — Unicode NFKD normalization in `registry.Slugify`.

## Alternatives considered

| Language | Trade-offs | Why it was rejected |
|---|---|---|
| **Go** *(chosen)* | Single compiled binary with no runtime interpreter; fast compilation and test cycles; direct POSIX process-group APIs; mature terminal UI ecosystem (`bubbletea`/`bubbles`/`lipgloss`). | Requires a Go toolchain to build from source via `go install`. |
| **Python** | Familiar scripting ecosystem; `Textual` offers rich TUI widgets. | Fragile under `launchd`'s minimal environment: virtualenvs, interpreter shims, and Homebrew Python upgrades easily break a minute clock that runs unattended. Avoiding a virtualenv by using stdlib `curses` means building multi-field forms, viewports, and responsive panes by hand. |
| **Rust** | Single native binary with strong compile-time guarantees. | Adds slower compile iterations and substantially more boilerplate for interactive TUI forms without solving any bottleneck in an I/O-bound minute scheduler. |

## Consequences

- **Reliable unattended execution under `launchd`:** `ProgramArguments` points straight to one binary (`/Users/your-name/go/bin/automation`). There is no virtualenv activation step, no interpreter version drift, and no external runtime package lookup on every minute tick.
- **Simple distribution:** users on macOS install the binary in one command with `go install github.com/joyearnaud/automations/cmd/automation@latest`.
- **Standard-library primitives where they matter:** IANA timezones (`time.LoadLocation`), atomic file writes via temp-file rename, context deadlines, and POSIX session/process-group control (`syscall.SysProcAttr`, `syscall.Kill`) are built in, keeping the dependency tree small and auditable.

---

*Source of truth: `go.mod`, `cmd/automation/main.go`, `internal/tui/tui.go`.*
