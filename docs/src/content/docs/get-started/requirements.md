---
title: Requirements
description: What you need on macOS before installing automation and running scheduled prompts or commands.
sidebar:
  order: 1
---

`automation` is built for macOS. Before installing it, make sure the platform, Go toolchain, and any optional agent binaries match what the tool expects.

> **Language note (`v0.1.0`):** The tool's interface, subcommands, notifications, and error messages speak French for `v0.1.0`. This documentation is written in English and translates every French label it quotes.

## Platform and toolchain

- **macOS** — the scheduler relies on `launchd` (`launchctl`) to tick once a minute, and scheduled-run notifications are posted through `/usr/bin/osascript`.
- **Go `1.27.1` or later** — required to install the binary with `go install` (matching the `go 1.27.1` directive in `go.mod`).

## Optional agents

Every automation chooses one of three agents in its TOML file:

- [`pi`](https://github.com/earendil-works/pi) (`agent = "pi"`) — required only if you run prompt automations with `pi`.
- [`ante`](https://github.com/AntigmaLabs/ante) (`agent = "ante"`) — required only if you run prompt automations with `ante`.
- **Shell commands** (`agent = "command"`) — executed through `sh -c`, with no external agent dependency.

You can install `automation` and run `command` automations without installing either `pi` or `ante`.

## `PATH` under `launchd`

`launchd` starts background jobs with a minimal `PATH` that does not include Homebrew or user-local tool directories. To keep `pi`, `ante`, and tools used by shell commands or prechecks reachable when ticks run unattended, `agent.PrepareEnv` prepends every directory from the list below that exists on disk, in priority order, before the inherited `PATH` entries (deduplicated):

1. `/opt/homebrew/bin`
2. `/usr/local/bin`
3. `~/.pi/agent/bin`
4. `~/.local/share/mise/shims`
5. `~/.ante/bin`
6. `~/bin`

Home-relative directories are resolved against `HOME` from the environment (falling back to the current user's home directory). If `PATH` is absent from the environment, `agent.PrepareEnv` falls back to `/usr/bin:/bin` for the inherited portion.

When running `pi` or `ante`, `automation` resolves the binary explicitly against this prepared `PATH` (`agent.Resolve`). If the executable is missing or not executable, the run fails immediately with:

```text
« <name> » introuvable ou non exécutable dans le PATH
```

*(English: "`<name>` not found or not executable in PATH".)*

You should also keep `EnvironmentVariables.PATH` in your `launchd` plist up to date so any tools invoked directly match your machine; see [Install](/automations/get-started/install/).

---

*Source of truth: `go.mod`, `internal/agent/agent.go`, `README.md`.*
