---
title: Requirements
description: What you need on macOS before installing automation and running scheduled prompts or commands.
sidebar:
  order: 1
---

`automation` is built for macOS. Before installing it, make sure the platform, Go toolchain, and any optional agent binaries match what the tool expects.

> **Language note:** The interface, subcommands, notifications, and error messages follow the Mac's language, English or French; force one with `lang` in `preferences.toml` or with `AUTOMATION_LANG` (see [Environment variables](/automations/reference/environment/)). This documentation is written in English.

## Platform and toolchain

- **macOS** — the scheduler relies on `launchd` (`launchctl`) to tick once a minute, scheduled-run notifications use a small Swift helper app built by `automation install` when `swiftc` (Xcode Command Line Tools) is available, with `/usr/bin/osascript` as fallback, sleep prevention uses `/usr/bin/caffeinate`, and closed-lid battery detection uses `/usr/bin/pmset` and `/usr/sbin/ioreg` (all built into macOS, no extra installation required).
- **Go `1.27.1` or later** — only for the `go install` route: required to install the binary (matching the `go 1.27.1` directive in `go.mod`) and to update it, by running `go install` again at `@latest`. A Homebrew install ships a prebuilt binary and updates with the usual `brew upgrade`; see [Install](/automations/get-started/install/).

## Power and sleep obligations on macOS

Every automation defaults to `caffeinate = true`, which combines two macOS mechanisms (`internal/power/power.go`). Because macOS enforces strict non-root power policies on laptops, unattended schedules come with concrete operating obligations:

| Mac state | What `automation` does (`caffeinate = true`) | What you must ensure |
|---|---|---|
| **AC power** (desktop Mac, or MacBook plugged in, lid open or closed) | Holds `/usr/bin/caffeinate -i -s -w <pid>` for the entire run, preventing both idle sleep and `DarkWake` maintenance sleep. | Keep AC power connected if runs must execute on time while the MacBook lid is closed. |
| **Battery, lid open and awake** | Holds `caffeinate -i` (`PreventUserIdleSystemSleep`), preventing idle sleep until the run finishes. | Nothing extra while the Mac is awake. |
| **Battery, lid closed (`DarkWake`)** | macOS ignores `PrevIdle` (`-i`) and disables `-s` on battery, so no non-root process can stop `Maintenance Sleep`. `automation tick` detects `'Battery Power'` (`pmset -g ps`) + `"AppleClamshellState" = Yes` (`ioreg`) and **defers** launching the due slot without consuming `next_at`. | Keep `grace_minutes` large enough to cover the time your MacBook stays closed on battery (default `720` = 12 h) so the job catches up cleanly when you open the lid or plug in AC — or keep the laptop plugged into AC power. |

> **Known limit:** If a MacBook is left on **battery with the lid open**, enters idle sleep, and later wakes briefly for a maintenance `DarkWake`, `AppleClamshellState` is `No`, so `tick` does not defer the launch. If `caffeinate = false` is set on an automation, both sleep inhibition and closed-lid battery deferral are disabled (intended for instant local scripts that can finish inside a brief maintenance wake). See [Sleep prevention with caffeinate and battery deferral](/automations/decisions/sleep-and-caffeinate/).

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

*Source of truth: `go.mod`, `internal/agent/agent.go`, `internal/power/power.go`, `internal/runner/tick.go`, `README.md`.*
