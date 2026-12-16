---
title: Derived agenda and graph views
description: Why the terminal interface's weekly agenda and fourteen-day success/failure graph are derived from the existing schedules and runs, how a scheduled run is matched to its slot, and why the range read filters on instants.
sidebar:
  order: 8
---

## Context

Seeing *when* automations run and *how reliably* they ran over time meant opening each automation's own history in turn, and the documentation site's week timetable was only a static figure. No record on disk says which scheduled slot a run served or which slot went unfilled: `meta.json` holds one run's own facts (status, trigger, times, error), `state.json` holds one automation's `next_at` and catch-up window, and the schedule can be re-evaluated for any past date.

## Decision

Add two read-and-act views to the same terminal interface, over the same registry, state tree and runner: the **agenda** (`a`, one ISO week, one row per automation, one column per day) and the **graph** (`g`, the fourteen days ending today, with two stacked-bar charts for the selected automation — daily executions by outcome, bars scaled to the busiest day's due-entry count with failures at the bottom and successes on top, and daily durations over a real-duration axis with one segment per execution — a compact list of every automation with its percentage and counted days, and a detail panel for the selected day). The agenda also shows a selectable entry panel for the selected cell — the same `HH:MM <glyph> <label>` lines as the graph's detail panel — where `tab` focuses the entries and `enter` opens the selected entry's report. Both reuse the list view's actions — `r`, `e`, `m`, `d`, `h`, `enter` — and the report, history, form and delete confirmation return to the view they were opened from. Nothing is persisted: no new TOML field, no change to `meta.json` or `state.json`, and nothing is written while the views render.

`internal/tui/activity.go` derives per-day timelines from the automation's parsed schedule and the runs of the displayed range, in the viewer's timezone (`m.loc`, the machine's local zone; the demonstration and snapshot models pin `Europe/Paris` so captures never depend on the machine). Each day enumerates at most 96 slots — `maxSlotsPerDay`, so an every-minute cron cannot hang the rendering — with a `+` cap marker for the slots left out. A disabled automation, or one whose schedule does not parse, enumerates no slot at all: its past recorded runs of the range stay visible, but no pending, catch-up or missed mark is invented.

## Run-to-slot matching

A scheduled run fills the **earliest unfilled slot whose window `[slot, slot + grace_minutes + 2 min]` contains its start**; each run fills at most one slot, and the walk decides every match in one pass. The two-minute tolerance (`slotTolerance`) covers the minute clock tick — a slot can still be launched at the end of its catch-up window — and the fact that a run is recorded with its start second rather than its slot's. A slot with no run:

- still in the future (`slot > now`) is **pending** (`·`, dimmed);
- past due but not past its window is **catch-up** (`…`, blue, like a run in flight);
- past its window is **computed missed** (`⊘`, grey, the missed colour).

The computed miss exists because the slot itself is not stored: when the tick recorded no `missed` run for the slot (clock stopped, state pruned, hand-edited), the schedule alone still says the slot was due and went unfilled. Recorded `missed` runs, like every other recorded run, fill their slot by the rule above. Manual runs and scheduled runs that filled no slot stay on their own start day. None of `·`, `…`, `⊘`, `+` is stored anywhere: they are marks of the derived timeline, not run statuses.

## Range reads filter on instants

The views read only the runs of their range through `Actions.RunsBetween`, over `state.Dir.ListRunsBetween` and `schedule.Schedule.Between(from, to, max)`:

- `ListRunsBetween` filters on the stored `meta.StartedAt` instant. Run directory names are written in the automation's timezone and may carry a `-2`/`-3` collision suffix, so it parses them in the local zone with a widened ±26 h prefilter — the widest gap between two UTC offsets is 25 h (UTC−11 against UTC+14), so 26 h covers every zone pair — strips the suffix, and keeps only runs whose recorded start falls in `[from, to]`, newest first. A run written in `Europe/Paris` at 23:30 stays inside a viewer-zone window around midnight.
- The model widens the fetched range past its last day by the widest enabled `grace_minutes + 2 min`, since the run that fills a slot of the range can start after it; only the displayed span is drawn.
- `Schedule.Between` is bounded by `max` and stops if `Next` ever stops advancing, so no range read can hang.

## Consequences

- **No schema change, immediate coverage.** Every existing run already shows in both views; there is no migration and no field for a user to maintain. The per-automation history, `automation runs` and the reports stay as they are.
- **A heuristic, not a ledger.** Matching is a reconstruction from the schedule and start instants, not a record of which slot the tick launched. The implemented rule is the earliest unfilled slot whose window `[slot, slot + grace_minutes + 2 min]` holds the run; when windows do not overlap it agrees with the tick's own consumption order. When the grace window is longer than the interval between two slots — `hourly` with the default tick grace, for example — one missed slot can shift a later run's attribution to the previous slot: the run falls inside both windows and the earlier one is still unfilled. The tick's own slot mapping in that overlap is not recorded anywhere, so the views cannot tell the two apart; the rule is deterministic and favours the slot that was due first.
- **Counts.** The agenda's summary line counts the week's due slots — pending slots excluded, as are unmatched runs and cap markers — while the graph's success stats, success-rate chart and compact list count due entries: every recorded run (scheduled or manual, matched to a slot or not) plus each scheduled slot past due, a past-due slot with no run counting as missed and a catch-up slot as due but undecided; pending slots and the cap marker stay out. A `completed` run counts as a success whatever its report's verdict line says. The success-rate chart scales each day's bar to its due-entry count against the busiest day of the window and stacks each due entry as one unit, failures below successes. The duration chart stacks one segment per recorded run with a positive `DurationSeconds`, oldest at the bottom and coloured by status, and its average is over the days that recorded a positive duration.
- **Where the views live.** Only in the TUI: the documentation site embeds regenerated captures (`list`, `history`, `form`, `agenda`, `graph`) and its week timetable remains a static figure.
- **Left out and tracked as issues.** An 8-week reliability heatmap ([#3](https://github.com/joyearnaud/automations/issues/3)), an upcoming-deadlines view ([#4](https://github.com/joyearnaud/automations/issues/4)), average duration and failure rate ([#5](https://github.com/joyearnaud/automations/issues/5)) and a live journal stream ([#6](https://github.com/joyearnaud/automations/issues/6)) stay out of this change for their own worktrees.

---

*Source of truth: `internal/tui/activity.go`, `internal/tui/graph.go`, `internal/tui/model.go`, `internal/tui/keys.go`, `internal/schedule/schedule.go`, `internal/state/state.go`.*
