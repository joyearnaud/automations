---
title: One launchd clock and a TOML registry
description: Why automation runs a single launchd minute tick over a TOML directory instead of generating one StartCalendarInterval plist per job or using an in-app timer.
sidebar:
  order: 1
---

## Decision

Run a **single macOS `launchd` agent** (`io.github.joyearnaud.automations`) with `StartInterval = 60` that executes `automation tick` once a minute. On every tick, the binary re-reads `~/.config/automations/*.toml`, evaluates each automation's schedule and per-slug `state.json`, records overdue slots past `grace_minutes` as `missed`, and spawns due runs detached.

## Alternatives considered

| Approach | What it gives | Why it was rejected |
|---|---|---|
| **One clock, one TOML registry** *(chosen)* | Adding or editing a job is a single file change; schedules, timezones, catch-up windows, locking, and history live in one place. | 1-minute scheduling granularity and a lightweight tick every 60 seconds. |
| **One `launchd` plist per automation (`StartCalendarInterval`)** | Native OS scheduling and per-job visibility in `launchctl list`. | No configurable catch-up grace window or explicit `missed` records; no standard 5-field cron support; splits truth across a registry and generated plists under `~/Library/LaunchAgents/`, requiring `launchctl` reloads on every create, edit, enable, disable, or delete. |
| **In-app timer (resident GUI/TUI app or scripting loop)** | Live in-process status without an external scheduler. | Stops running the moment the host app closes or restarts; duplicates OS supervision instead of letting `launchd` handle login start and lifecycle; still requires building calendar and sleep catch-up logic anyway. |

## Consequences

- **Zero reload friction:** adding, editing, or deleting a `.toml` file takes effect on the next minute tick (and next TUI reload) without touching `launchctl`.
- **Single source of truth for scheduling behavior:** five schedule forms (`hourly`, `daily`, `weekdays`, `weekly`, 5-field `cron`), per-file IANA timezones, post-sleep catch-up windows (`grace_minutes`), and single-run locking are implemented and unit-tested together in one binary (`internal/schedule`, `internal/runner`).
- **One-minute resolution and heartbeat monitoring:** because `StartInterval = 60` ticks on a 60-second cadence, catch-up checks include a `+1 minute` clock-interval tolerance (`late > grace + time.Minute`), and `tick.state` records `last_tick_at` on every pass so the TUI can flag a stalled clock (`horloge arrêtée ?`) after 3 minutes without a tick.

---

*Source of truth: `internal/runner/tick.go`, `internal/registry/registry.go`, `internal/schedule/schedule.go`, `examples/launchd/io.github.joyearnaud.automations.plist`.*
