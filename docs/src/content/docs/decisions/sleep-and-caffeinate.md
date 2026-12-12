---
title: Sleep prevention with caffeinate and battery deferral
description: Why automation holds /usr/bin/caffeinate -i -s -w <pid> as a sibling guardian during runs and defers closed-lid battery ticks via pmset and ioreg.
sidebar:
  order: 6
---

## Decision

Control macOS sleep handling through one per-automation boolean field (`caffeinate`, default `true`) backed by a dedicated pure-Go `internal/power` package with two complementary mechanisms:

1. **During execution (`Runner.run`):** when `caffeinate = true`, acquire a sibling `/usr/bin/caffeinate -i -s -w <os.Getpid()>` process before `precheck` and release it in `defer` when `run()` exits (`SIGTERM` to its process group, escalating to `SIGKILL` after 1 second).
2. **During scheduled ticks (`Runner.Tick`):** when a due `caffeinate = true` automation is within `grace_minutes` and not already running, probe `/usr/bin/pmset -g ps` and `/usr/sbin/ioreg -r -c IOPMrootDomain -d 1` lazily at most once per tick; if the host is on `'Battery Power'` with `"AppleClamshellState" = Yes`, leave `next_at` untouched and defer until a real wake or AC power.

## Why `caffeinate -i` alone is not enough

Real `pmset -g log` traces on macOS laptops show that `launchd` invokes `automation tick` during short battery maintenance wakes (`DarkWake`, lasting 6–45 seconds). Even when a `PreventUserIdleSystemSleep` (`PrevIdle`, identical to `caffeinate -i`) assertion is already active, `powerd` still transitions back to `Maintenance Sleep` seconds later, freezing the agent mid-request for hours until the HTTP stream fails (`ECONNRESET` or `Request timed out`) with an empty `rapport.md`.

macOS distinguishes three non-root power states:

- **Awake (AC or battery):** `caffeinate -i` (`PreventUserIdleSystemSleep`) prevents idle sleep until the run finishes.
- **`DarkWake` on AC power:** `caffeinate -s` (`PreventSystemSleep`) keeps the system awake across a maintenance wake, but macOS restricts `-s` strictly to AC power (`man caffeinate`).
- **`DarkWake` on battery with the lid closed:** no non-root `caffeinate` flag stops `Maintenance Sleep` (preventing clamshell sleep requires `sudo pmset disablesleep 1`, and `caffeinate -u` would attempt to wake the display). Deferring the launch in `tick` lets the existing `grace_minutes` catch-up window run the job cleanly once the user opens the lid or connects AC power.

## Why an injected sibling `-w <pid>` guardian

Three implementation options were compared for `Runner`:

- **Injected sibling guardian (`internal/power.Caffeinate`, chosen):** mirrors `internal/notify.OsaScript` + `Runner.SetNotifier`. Covers `precheck`, agent execution, and `ante` report extraction in one `defer release()`, keeps `agent.Build` and `systemExecutor.Run` (exit codes, `rapport.md`, `journal.log`, `Setpgid`) untouched, lets tests stay 100% isolated without host macOS binaries, and pairs explicit `defer release()` with `-w <pid>` as a kernel-level safety net if `automation execute` receives `SIGKILL`.
- **Wrapping the child command (`caffeinate -i -s <agent...>`):** leaves `precheck` uncovered, couples `agent` / `systemExecutor` to a macOS binary, and mixes `caffeinate` errors into the agent's stderr and exit code.
- **Native IOKit via `cgo` (`IOPMAssertionCreateWithName`):** breaks the repository's pure-Go build and complicates testing without adding capability beyond `/usr/bin/caffeinate`.

## Why `pmset -g ps` + `ioreg` over `pmset -g log`

`pmset -g ps` short-circuits in ~5 ms on AC power and desktop Macs without ever spawning `ioreg`. Only when running on `'Battery Power'` does `MacOSChecker` query `ioreg -r -c IOPMrootDomain -d 1` (~5 ms) and check for an exact `"AppleClamshellState" = Yes` property line (desktop Macs omit `AppleClamshellState` and return `false`).

Parsing `pmset -g log` could also detect a lid-open MacBook waking into battery `DarkWake`, but costs ~0.7 s per check and relies on undocumented log formatting across macOS versions. That trade-off is accepted and documented as a known limit in [Requirements](/automations/get-started/requirements/).

## Graceful degradation and fail-open rules

- If `/usr/bin/caffeinate` fails to start, `Runner.run` writes `avertissement : caffeinate impossible (...)` to `journal.log`, logs the warning, and still runs the automation (matching `notify`, where an auxiliary failure never aborts a run).
- If `pmset` or `ioreg` fails or exceeds its 5-second guard timeout, `Runner.Tick` logs `vérification alimentation impossible (...)` once for that tick and treats the state as `false` (fail-open), so a broken probe can never stall scheduled runs.
- Setting `caffeinate = false` disables both inhibition and closed-lid battery deferral for automations that intentionally run as instant commands even inside a brief maintenance wake.

---

*Source of truth: `internal/power/power.go`, `internal/runner/runner.go`, `internal/runner/tick.go`, `internal/cli/cli.go`, `internal/tui/tui.go`.*
