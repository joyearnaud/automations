---
title: Schedules
description: The five schedule forms, strict HH:MM validation, IANA timezones, DST normalization, and clean state resets on hand-edits.
sidebar:
  order: 2
---

Each automation declares its cadence with two TOML keys: `schedule` and `timezone`. Schedules are parsed and evaluated by `internal/schedule` in the automation's own timezone, never the host's local timezone unless explicitly requested.

## The five schedule forms

Schedule strings are whitespace-separated, and **keywords are case-sensitive** (lowercase only):

| Form | Syntax | Meaning | Example |
|---|---|---|---|
| Hourly | `hourly` | Every full hour (`HH:00`); takes no time argument | `hourly` |
| Daily | `daily HH:MM` | Every day at `HH:MM` | `daily 23:00` |
| Weekdays | `weekdays HH:MM` | Monday through Friday at `HH:MM` | `weekdays 09:00` |
| Weekly | `weekly ddd HH:MM` | Once a week on weekday `ddd` at `HH:MM` | `weekly mon 11:00` |
| Cron | `cron <5 fields>` | Standard 5-field cron expression (`min hour dom month dow`) | `cron 0 9 * * 1-5` |

Details of the grammar:

- **Weekdays (`ddd`)** must be one of the seven lowercase English abbreviations: `mon`, `tue`, `wed`, `thu`, `fri`, `sat`, `sun`.
- **Strict two-digit `HH:MM`**: `parseClock` requires exactly five characters (`len == 5`, `:` at index 2) matching Go's `15:04` layout (`00:00`–`23:59`). Single-digit hours such as `9:00` are rejected (`clock "9:00": want HH:MM`).
- **Cron expressions** must contain **exactly five fields** (`minute hour day-of-month month day-of-week`), parsed by `robfig/cron/v3`'s `cron.ParseStandard`. Six-field seconds expressions and `@daily`-style descriptors are not accepted.
- **Future occurrence required**: `Validate` checks that `s.Next(time.Now())` is non-zero, rejecting unsatisfiable cron dates such as `cron 0 9 30 2 *` with `schedule "<spec>": no future occurrence` (French `planification « <spec> »: aucune occurrence future`).

`Schedule.String()` renders the canonical form used in `automation list` (for example `weekdays 09:00` or `cron 0 9 * * 1-5`). The TUI detail pane displays a translation in the active language — `hourly`, `daily 09:00`, `weekdays 09:00`, `every Mon 11:00` in English; `chaque heure`, `quotidien 09:00`, `jours ouvrés 09:00`, `chaque lun. 11:00` in French — or the `cron …` spec.

## Timezones (`timezone`)

`timezone` accepts any IANA timezone name loaded via `time.LoadLocation` (such as `Europe/Paris`, `America/New_York`, or `UTC`):

- **Omitted key**: defaults to `"Europe/Paris"` (both in `registry.Decode` and in the TUI creation form).
- **Empty string (`timezone = ""`)**: uses the machine's local timezone (`time.Local`).
- **Unknown name**: fails validation with `unknown timezone "<tz>"` (French `fuseau horaire « <tz> » inconnu`).

`Schedule.Next(after)` converts `after` into the automation's location (`after.In(s.Loc)`) and returns the first occurrence strictly after `after` in that timezone.

## Daylight Saving Time (DST)

For `daily`, `weekdays`, and `weekly`, `Schedule.Next` computes candidate slots day by day using `time.Date(year, month, day, hour, min, 0, 0, loc)`:

- **Spring-forward gap** (for example `daily 02:30` in `Europe/Paris` on the last Sunday of March, when clocks jump from `02:00` to `03:00`): Go's `time.Date` normalizes the non-existent wall-clock time so the automation still fires once that night rather than being silently skipped.
- **Fall-back overlap** (when `02:30` occurs twice on the last Sunday of October): stepping `day + 1` ensures the automation fires **once** for that calendar day, never twice.

For `hourly`, `Next` anchors to the current hour's `:00` in `s.Loc` and advances by `time.Hour` until strictly after `after`. For `cron`, `Next` delegates to `robfig/cron/v3` evaluated in `s.Loc`.

## Hand-editing schedules and `state.json`

Each automation keeps its scheduling cursor in `~/.local/state/automations/<slug>/state.json`:

```json
{
  "next_at": "2026-12-10T09:00:00+01:00",
  "schedule": "weekdays 09:00",
  "timezone": "Europe/Paris"
}
```

Storing `schedule` and `timezone` alongside `next_at` keeps hand-edits of the TOML file consistent with the clock:

- **Edited through the TUI or `enable`/`disable`**: `Runner.AfterSave` immediately recalculates `next_at = sched.Next(now)` whenever `schedule` or `timezone` changed (or when re-enabling).
- **Edited directly in `~/.config/automations/<slug>.toml`**: on the next minute tick, `tickAutomation` compares the file's `schedule` and `timezone` against the ones saved in `state.json`. If either differs (or if `state.json` is missing or `next_at` is zero), the clock treats the state as **fresh**, writes the new `next_at = sched.Next(now)` along with the updated `schedule` and `timezone`, and waits for that new slot — neither firing early nor recording a false `missed` run.

---

*Source of truth: `internal/schedule/schedule.go`, `internal/runner/tick.go`, `internal/registry/registry.go`.*
