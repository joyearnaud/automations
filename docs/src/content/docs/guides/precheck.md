---
title: Using prechecks
description: Gating scheduled runs with a shell precheck command, precheck_timeout_seconds, skipped_precheck status, journal logging, and notification behavior.
sidebar:
  order: 4
---

A `precheck` is an optional shell command that gates a scheduled automation before the agent starts — for example, checking that an external backup drive is mounted or a remote host is reachable.

## How a precheck runs

When `precheck` is non-empty and the run is **scheduled**, `Runner` runs it inside `precheck()` before resolving or launching the agent:

```text
sh -c <precheck>
```

- **Working directory**: `cwd` (already created via `os.MkdirAll(cwd, 0o755)` beforehand).
- **Environment**: `agent.PrepareEnv(os.Environ())` — the same launchd-safe `PATH` used by agents (Homebrew, `/usr/local/bin`, `~/.pi/agent/bin`, `~/.local/share/mise/shims`, `~/.ante/bin`, `~/bin`, plus inherited entries).
- **Output**: both **stdout and stderr** are written to `<runDir>/journal.log`. Nothing from the precheck goes into `report.md`.
- **Timeout**: bounded by `precheck_timeout_seconds` in **real seconds** (default `60`). The shell runs in its own process group (`Setpgid: true`) and receives `SIGKILL` on `-pid` if the timeout expires or the run is cancelled.

## Scheduled runs only

Prechecks run **only** when `trigger == "schedule"` (runs launched by `automation tick` via `automation execute <slug> --trigger schedule`).

Manual runs **always skip the precheck**:

- `automation run <slug>`
- pressing `r` in the TUI
- `automation execute <slug>` (defaulting to `--trigger manual`)

This lets you run and test an automation on demand even when its scheduled guard condition is false.

## Outcomes and notifications

| Precheck result | Run status | `exit_code` | `meta.json` `error` | Agent launched? | macOS notification? |
|---|---|---|---|---|---|
| Exit `0` | Proceeds to agent | *(from agent)* | *(from agent)* | Yes | Yes (Start + End) |
| Non-zero exit (`code`) | `skipped_precheck` | `code` | `precheck: exit code <code>` (French `pré-vérification: code de sortie <code>`) | No | **No** |
| Timed out (`precheck_timeout_seconds`) | `skipped_precheck` | `-1` | `precheck: cap of <N> s reached` (French `pré-vérification: plafond de <N> s atteint`) | No | **No** |
| Exec error | `skipped_precheck` | `-1` | `precheck: <err>` (French `pré-vérification: <err>`) | No | **No** |

When a run ends as `skipped_precheck` (`precheck negative`; French `pré-vérification négative`, grey glyph in the TUI and `automation list`):

- Neither a Start nor an End macOS notification is sent (`notifiable(StatusSkippedPrecheck)` is `false`).
- `report.md` stays empty. In the TUI, the detail pane and the report view show `– precheck negative: precheck: exit code <code>` (French `– pré-vérification négative : pré-vérification: code de sortie <code>`; or the cap/exec error), then the tail of `journal.log` under `journal:` (French `journal :`).
- Any diagnostic output printed by the precheck is preserved in `<runDir>/journal.log`.

## Setting `precheck_timeout_seconds` (TOML only)

`precheck_timeout_seconds` defaults to `60` when omitted and must be at least `1` (`registry.Validate`).

**It is not exposed in the TUI form.** Creating an automation in the TUI sets `precheck_timeout_seconds = 60`; editing an existing automation in the TUI preserves whatever value is already in the file. To change the precheck timeout (for instance, `10` seconds for a quick network check or `120` seconds for a slow mount check), edit `~/.config/automations/<slug>.toml` directly:

```toml
precheck = "test -d /Volumes/Backup"
precheck_timeout_seconds = 15
```

## Example (`examples/backup.toml`)

```toml
# A shell command every night, skipped while the backup drive is not plugged in.
name = "Nightly backup"
enabled = true
agent = "command"
model = ""
command = "rsync -a --delete ~/Documents/ /Volumes/Backup/Documents/"
cwd = "~"
schedule = "daily 23:00"
timezone = "Europe/Paris"          # an IANA name: put your own zone
grace_minutes = 720                # a missed slot is still run within 12 h
timeout_minutes = 60
precheck = "test -d /Volumes/Backup"   # a non-zero exit skips the run
precheck_timeout_seconds = 60

prompt = '''
Copies Documents to the backup drive with rsync. The report lists the
transferred files.
'''
```

Other common precheck patterns:

- **External volume mounted**: `test -d /Volumes/Backup`
- **Reachable host (fast timeout)**: `ping -c 1 -W 2000 example.internal`
- **On AC power (macOS)**: `pmset -g ps | grep -q 'AC Power'`
- **Clean git working tree**: `test -z "$(git status --porcelain)"`

Keep prechecks side-effect-free and fast: a precheck answers a yes/no readiness question, and its output is logged to `journal.log` for later inspection if a scheduled run is skipped.

---

*Source of truth: `internal/runner/runner.go`, `internal/runner/notify.go`, `internal/registry/registry.go`, `internal/registry/toml.go`, `internal/tui/form.go`, `internal/tui/form_help.go`, `examples/backup.toml`.*
