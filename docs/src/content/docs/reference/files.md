---
title: Files on disk
description: Registry files, launchd plist, state directory layout, and exact JSON schemas for tick.state, state.json, and meta.json.
sidebar:
  order: 5
---

`automation` stores configuration, `launchd` scheduling metadata, and run artifacts in three locations on disk.

## Top-level locations

| Path | Override | Purpose |
|---|---|---|
| `~/.config/automations/<slug>.toml` | `AUTOMATIONS_CONFIG_DIR` | One TOML file per automation. Written atomically via `.<slug>.toml.tmp-<pid>` (`0o644`) + rename. |
| `~/Library/LaunchAgents/fr.arnaudjoye.automations.plist` | — | `launchd` agent plist copied from `examples/launchd/fr.arnaudjoye.automations.plist` and adapted with absolute paths (`launchd` expands neither `~` nor `$HOME`). |
| `~/.local/state/automations/` | `AUTOMATIONS_STATE_DIR` | State tree containing the daemon heartbeat, `launchd` log, per-automation scheduling state, and all run artifacts. |

## State directory tree

```text
~/.local/state/automations/
├── tick.state                          # daemon heartbeat (TickState JSON)
├── launchd.log                         # tick logs, spawned runs' stdout/stderr, notification errors
└── <slug>/
    ├── state.json                      # per-automation scheduling state (AutomationState JSON)
    └── runs/
        └── <YYYYMMDDTHHMMSS>/          # one folder per run (-2, -3... on same-second collisions)
            ├── meta.json               # run metadata (RunMeta JSON)
            ├── prompt.txt              # exact prompt text written before precheck/agent launch
            ├── rapport.md              # human-readable report
            ├── journal.log             # precheck stdout/stderr and agent/command stderr
            └── sortie.json             # ante only: raw NDJSON event stream
```

Every JSON file (`tick.state`, `state.json`, `meta.json`) is persisted atomically by `writeJSON` (`internal/state/state.go`): 2-space indented with a trailing newline, written to `<file>.tmp-<pid>` (`0o644`), then renamed into place.

## Run directory files

Run IDs use Go layout `20060102T150405` (`YYYYMMDDTHHMMSS`) in the automation's timezone. `Dir.StartRun` claims `<slug>/runs/<id>/` atomically with `os.Mkdir`, appending `-2`, `-3`, … when another run started in the same second.

| File | Created for | Content |
|---|---|---|
| `meta.json` | Every run (including `missed`) | Written with `status = "running"` when claimed, then atomically rewritten on completion or PID reconciliation (`Reconcile`). |
| `prompt.txt` | Claimed non-`missed` runs | Exact `prompt` text (`0o644`) written before `precheck` and agent launch. Passed as `AUTOMATION_PROMPT_FILE` for `agent = "command"`. |
| `rapport.md` | Claimed non-`missed` runs | Created empty at run start; receives stdout for `pi` and `command`, or the last `AgentMessage` extracted from `sortie.json` for `ante` (falling back to raw `sortie.json` bytes if none is found). A 0-byte `rapport.md` after exit `0` fails as `rapport vide`. Absent for `missed` runs. |
| `journal.log` | Claimed non-`missed` runs | Append-only log (`0o644`) receiving `precheck` stdout + stderr and the agent/command's stderr. Absent for `missed` runs. |
| `sortie.json` | `agent = "ante"` runs only | Raw NDJSON stdout stream from `ante --output-format json`, kept alongside `rapport.md` for debugging. |

## JSON schemas

### `tick.state` (`TickState`)

Written at the beginning of every `automation tick` pass so the TUI can distinguish a live clock from a stopped one (`horloge arrêtée ?` if missing or older than 3 minutes when the plist exists).

| JSON key | Go type | Content |
|---|---|---|
| `last_tick_at` | `time.Time` (RFC 3339) | Timestamp of the most recent `automation tick` pass. |

### `<slug>/state.json` (`AutomationState`)

Tracks the next due slot for `<slug>`. If `schedule` or `timezone` no longer matches `<slug>.toml` (for example after a manual TOML edit), the next tick treats the state as fresh and recomputes `next_at` from now.

| JSON key | Go type | Content |
|---|---|---|
| `next_at` | `time.Time` (RFC 3339) | Next scheduled slot due for this automation. |
| `schedule` | `string` | Schedule specification `next_at` was computed for. |
| `timezone` | `string` | Timezone `next_at` was computed for. |

### `<slug>/runs/<id>/meta.json` (`RunMeta`)

`RunMeta.ID` is tagged `json:"-"` and populated from the run directory name on read.

| JSON key | Go type | Content |
|---|---|---|
| `slug` | `string` | Automation slug. |
| `name` | `string` | Automation display name at run time. |
| `agent` | `string` | Agent kind (`pi`, `ante`, or `command`). |
| `model` | `string` | Model identifier (`""` when unset or `command`). |
| `trigger` | `string` | `schedule` or `manual`. |
| `started_at` | `time.Time` (RFC 3339) | Run start timestamp in the automation's timezone (or the overdue slot time for `missed`). |
| `finished_at` | `time.Time` (RFC 3339) | Run end timestamp (equals `started_at` for `missed` and PID-reconciled `interrupted` runs). |
| `duration_seconds` | `int` | Elapsed wall-clock seconds (`int(finished.Sub(started).Seconds())`; `0` for `missed`). |
| `status` | `string` | One of the status codes in [Statuses and triggers](/automations/reference/statuses/). |
| `error` | `string` | French error, skip, or miss detail (`""` on `completed`). |
| `exit_code` | `int` | Child process exit code (`0` on `completed`, `rapport vide`, or `missed`; `-1` on timeout, interruption, missing agent, or I/O failure). |
| `pid` | `int` | PID of the `automation` runner process (probed via `kill(pid, 0)` by `HasRunningRun` and `Reconcile`; `0` for `missed`). |

---

*Source of truth: `internal/state/state.go`, `internal/registry/registry.go`, `internal/runner/runner.go`, `internal/runner/tick.go`, `examples/launchd/fr.arnaudjoye.automations.plist`.*
