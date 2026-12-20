---
title: Catch-up and grace windows
description: How automation handles slots missed while a Mac was asleep or powered off, grace_minutes, the +1 minute tolerance, and missed records.
sidebar:
  order: 3
---

Unlike traditional `cron`, which silently forgets jobs that fall due while a laptop is asleep, `automation` tracks each automation's next expected slot (`next_at` in `state.json`) and decides on wake whether to catch up or record the slot as missed.

## How a tick evaluates a due slot

Once a minute, `launchd` runs `automation tick`, which updates `tick.state` first and then calls `tickAutomation` for every valid automation in the registry:

1. **Reconcile dead PIDs**: any prior `running` run whose process died is rewritten to `interrupted` (`interrupted (dead pid)`; French `interrompue (pid mort)`).
2. **Initialize fresh state**: if `state.json` does not exist, `next_at` is zero, or `schedule`/`timezone` changed since `state.json` was written, the tick computes `next_at = sched.Next(now)`, saves `state.json`, and stops for this tick — a brand-new or freshly rescheduled automation never fires immediately or records a missed run.
3. **Skip if disabled or not yet due**: if `enabled = false` or `now < next_at`, the tick does nothing.
4. **Consume the slot first**: once `now >= next_at`, `slot := st.NextAt` is saved locally and `st.NextAt` is immediately advanced to `sched.Next(now)` and written to `state.json` **before** anything is recorded or spawned. Even if spawning or logging fails later, the same slot will never be replayed on the next minute.
5. **Compare lateness against `grace_minutes`**: the tick computes `late := now.Sub(slot)` and checks:

   ```go
   if late > grace + time.Minute
   ```

## `grace_minutes` and the `+1 minute` tolerance

- **Default**: `grace_minutes = 720` (12 hours).
- **Allowed range**: any integer `>= 0`.
- **`+1 minute` clock-interval tolerance**: `launchd` ticks once every 60 seconds (`StartInterval = 60`), so a `09:00` slot may be inspected at `09:00:45`. Adding one minute (`grace + 1m`) ensures that the tick inside the scheduled minute is always considered on time.
- **`grace_minutes = 0`**: only a tick arriving within the slot's own minute (`late <= 1m`) runs the automation; arriving even two minutes late records the slot as missed.

### Within the grace window (`late <= grace + 1m`)

If no run for that slug is already alive (`HasRunningRun`), the tick spawns `automation execute <slug> --trigger schedule` detached in its own session (`Setsid: true`) and logs:

```text
<slug>: launched (scheduled HH:MM, <delay> late)
```

*(French: `<slug>: lancée (planifiée HH:MM, <delay> de retard)`.)*

If a run for that slug is already in progress, the tick refuses to overlap it and logs `<slug>: run already in progress` (French `<slug>: exécution déjà en cours`).

### Past the grace window (`late > grace + 1m`)

The automation is **not** launched. Instead:

1. `recordMissed` creates a run entry under `<slug>/runs/<RunID(slot)>` with `trigger = "schedule"`, `started_at = finished_at = slot` (in the automation's timezone), `status = "missed"`, `pid = 0`, and:
   ```text
   missed: <late> late, window <grace>
   ```
   *(French: `manquée : <late> de retard, délai <grace>`.)* No `report.md` is written because no agent ran.
2. The tick posts a macOS **missed** notification (`⊘ missed slot`; French `⊘ créneau manqué`; see [Notifications](/automations/concepts/notifications/)).
3. The tick logs `<slug>: missed (<late> late, window <grace>)` (French `<slug>: manquée (<late> de retard, délai <grace>)`) to `launchd.log`.

## First overdue slot and at most one launch per tick

Suppose an `hourly` automation with `grace_minutes = 720` was due at `08:00`, and the Mac slept until `11:30` (missing `08:00`, `09:00`, `10:00`, and `11:00`):

- `st.NextAt` still holds the **first overdue slot** (`08:00`), so `late` is `3 h 30 min` — measured from `08:00`, not `11:00`.
- `st.NextAt` advances straight to `sched.Next(11:30)` = `12:00`.
- Because `3 h 30 min <= 12 h + 1 m`, the tick spawns **one** catch-up run covering all missed occurrences. There is never a burst of back-to-back catch-up launches.

Conversely, if the Mac slept for 20 hours (so `late = 20 h > 12 h + 1 m`), that first overdue slot is recorded as a single `missed` entry and `next_at` advances to the next future occurrence.

## How `AfterSave` resets `next_at`

When an automation is saved through the TUI or toggled with `automation enable` / `automation disable`, `Runner.AfterSave(old, new)` resets `next_at` to `sched.Next(now)` whenever any of these changed:

- `schedule` changed (`old.Schedule != new.Schedule`),
- `timezone` changed (`old.Timezone != new.Timezone`), or
- the automation was **re-enabled** (`!old.Enabled && new.Enabled`).

Re-enabling an automation that was turned off for a week therefore starts fresh from the next upcoming slot instead of immediately catching up or logging a spurious `missed` run. Changes that do not affect the cadence — disabling, renaming, editing `prompt`, `model`, `grace_minutes`, or `timeout_minutes` — leave `next_at` untouched.

---

*Source of truth: `internal/runner/tick.go`.*
