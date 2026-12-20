---
title: Statuses and triggers
description: Every run status with its glyph, English and French labels, and ANSI 256 color, plus triggers and verdict line signs.
sidebar:
  order: 4
---

Every run stores a language-neutral `status` code and `trigger` code in `meta.json`. The terminal interface, `automation list`, `automation runs`, and macOS notifications render them with consistent glyphs, labels in the active language, and ANSI 256 colors.

## Run statuses

`state.Glyph` (`internal/state/state.go`) is the single lookup table for status marks; the labels are the `status.<code>` keys of the message maps (`internal/i18n/messages/en.go` and `fr.go`). `tui.StatusColor` (`internal/tui/color.go`) is the single color table of the statuses, and `tui.RunColor` the color of a run's marks — the status color, or that of the verdict of a `completed` run (see below). The terminal interface and `automation list` render them with consistent glyphs, labels, and ANSI 256 colors.

| Code | Glyph | English | French | ANSI 256 | When set |
|---|---|---|---|---|---|
| `completed` | `✓` | completed | `réussie` | `10` (green) | Agent or command exited `0` with a non-empty `report.md`. |
| `failed` | `✗` | failed | `échec` | `9` (red) | Non-zero exit code, empty `report.md` (`empty report`; French `rapport vide`), missing agent binary, or I/O error. |
| `timeout` | `⏱` | timed out | `délai dépassé` | `214` (orange) | Exceeded `timeout_minutes` (`cap of <N> min reached`; French `plafond de <N> min atteint`, `exit_code = -1`). |
| `interrupted` | `⚠` | interrupted | `interrompue` | `11` (yellow) | Cancelled with `ctrl+c` / `SIGTERM` (`cancelled`; French `annulée`) or reconciled after process death (`interrupted (dead pid)`; French `interrompue (pid mort)`). |
| `skipped_precheck` | `–` | precheck negative | `pré-vérification négative` | `8` (grey) | Scheduled run whose `precheck` exited non-zero, hit `precheck_timeout_seconds`, or failed to start. Posts no macOS notification. |
| `missed` | `⊘` | missed | `manquée` | `8` (grey) | Scheduled slot overdue past `grace_minutes + 1 min`. No agent launched; only `meta.json` is written; posts a missed-slot notification. |
| `running` | `…` | running | `en cours` | `12` (blue) | Run claimed in `meta.json` while its process PID is still alive. |

### Non-status and fallback glyphs

| Condition | Glyph | English display label | French | ANSI 256 | Source |
|---|---|---|---|---|---|
| Never run *(no runs yet)* | `∅` | `never ran` *(TUI detail)* | `jamais exécutée` | `241` (dimmed) | `internal/cli/list.go`, `internal/tui/views.go`, `internal/tui/color.go` |
| Unknown status *(unrecognized code)* | `?` | *(raw status string as-is)* | *(same)* | `241` (dimmed) | `state.Glyph`, `tui.StatusColor` |

### Derived marks of the agenda and graph views

These marks are computed at render time by `internal/tui/activity.go` from the automation's schedule and the runs of the displayed range. **They are never stored in `meta.json`** (nor in any other file): no run status code stands for them, and they carry no status label of their own.

| Meaning | Glyph | English display label | French | ANSI 256 | When shown |
|---|---|---|---|---|---|
| Pending future slot | `·` | `waiting` *(graph detail)* | `en attente` | `241` (dimmed) | A scheduled slot still in the future (`slot > now`), on an enabled automation whose schedule parses. |
| Catch-up slot within grace | `…` | `waiting` *(graph detail)* | `en attente` | `12` (blue, the `running` colour) | A scheduled slot past due but not yet past `grace_minutes + 2 min`: the tick may still launch it. |
| Computed missed slot | `⊘` | `missed` *(graph detail)* | `manquée` | `8` (grey, the `missed` colour) | A scheduled slot past its grace window (`slot + grace_minutes + 2 min`) with no recorded run filling it — the tick wrote no `missed` record for it. |
| Capped day | `+` | `slots left out` *(graph detail)* | `créneaux omis` | `241` (dimmed) | A day whose schedule has more than 96 slots: the first 96 are enumerated, the rest are left out rather than hanging the rendering. |
| Count in a cell | `+N` | `+N` | `+N` | `241` (dimmed) | The agenda shows at most four marks per cell, the graph the last entry's mark; `+N` counts the entries left out of that cell. The detail pane prints them on its last line as `… N others` (French `… N autres`; from `tui.agenda.others`). |

A scheduled run fills the earliest unfilled slot whose window `[slot, slot + grace_minutes + 2 min]` contains its start; its mark keeps the run's own glyph (`state.Glyph`) in `tui.RunColor`'s color — the verdict color for a `completed` run — and is not one of the marks above. A disabled automation enumerates no slot, so none of `·`, `…`, `⊘` or `+` appears on its row; its recorded runs of the range are still shown.

In the TUI list pane (`internal/tui/views.go`), a row ends with the glyph of the latest run — the status's own sign (`state.Glyph`, `∅` when never run) — in `tui.RunColor`'s color (`internal/tui/color.go`): the color of the run's **verdict** when the run is `completed` and its report opens with a sign (green for `🟢`, yellow for `🟡`/`⚠️`, red for `🔴`), otherwise `StatusColor` (`241` when never run). A run that is not `completed` keeps its status color whatever its report says. The glyph of `last:` (`dernière :` in French) in the detail pane, the glyphs of the history and the `LAST` (`DERNIER`) glyph of `automation list` follow the same rule; `automation runs` prints its glyphs uncolored. A disabled automation has no bullet: its name, agent and schedule cells are dimmed (`241`), its cursor aside, while the run glyph keeps its own color.

## Triggers

`triggerLabel` (`internal/tui/views.go`) translates the two `state.Trigger*` constants stored in `meta.json`:

| Code | English | French | Behavior |
|---|---|---|---|
| `schedule` | scheduled | `planifiée` | Started by `automation tick` (`execute <slug> --trigger schedule`). Evaluates `precheck` when set and posts macOS notifications (start, end, missed). |
| `manual` | manual | `manuelle` | Started by `automation run`, `automation execute` (default or `--trigger manual`), or TUI `r`. Skips `precheck`, leaves `next_at` untouched, and posts no macOS notifications. |

## Verdict line signs

`state.Verdict` (`internal/state/state.go`) is the verdict of a report: its first non-empty trimmed line. The TUI detail pane (`verdict:`; French `verdict :`), the end-of-run macOS notification (its message), and the color of a `completed` run's marks all take it from there. `verdictStyle` (`internal/tui/color.go`) renders the TUI verdict line bold, colored when the line starts with one of three signs; `tui.RunColor` gives the run's glyph the color of the same sign:

| Opening sign | ANSI 256 | Color | Typical meaning |
|---|---|---|---|
| `🟢` | `10` | Bold green | Succeeded / all clear |
| `🟡` or `⚠` *(with or without variation selector `⚠️`)* | `11` | Bold yellow | Warning / partial completion |
| `🔴` | `9` | Bold red | Failed / action required |
| *(anything else)* | *(default foreground)* | Bold | Plain summary line |

---

*Source of truth: `internal/state/state.go`, `internal/tui/color.go`, `internal/tui/views.go`, `internal/tui/activity.go`, `internal/cli/list.go`.*
