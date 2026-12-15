---
title: Statuses and triggers
description: Every run status with its glyph, French label, English translation, and ANSI 256 color, plus triggers and verdict line signs.
sidebar:
  order: 4
---

Every run stores a language-neutral `status` code and `trigger` code in `meta.json`. The terminal interface, `automation list`, `automation runs`, and macOS notifications render them with consistent glyphs, French labels, and ANSI 256 colors.

## Run statuses

`state.Glyph` and `state.StatusLabel` (`internal/state/state.go`) are the single lookup tables for status marks and French labels; `tui.StatusColor` (`internal/tui/color.go`) is the single color table of the statuses, and `tui.RunColor` the color of a run's marks — the status color, or that of the verdict of a `completed` run (see below). The terminal interface and `automation list` render them with consistent glyphs, French labels, and ANSI 256 colors.

| Code | Glyph | French label | English | ANSI 256 | When set |
|---|---|---|---|---|---|
| `completed` | `✓` | `réussie` | completed | `10` (green) | Agent or command exited `0` with a non-empty `rapport.md`. |
| `failed` | `✗` | `échec` | failed | `9` (red) | Non-zero exit code, empty `rapport.md` (`rapport vide`), missing agent binary, or I/O error. |
| `timeout` | `⏱` | `délai dépassé` | timed out | `214` (orange) | Exceeded `timeout_minutes` (`plafond de <N> min atteint`, `exit_code = -1`). |
| `interrupted` | `⚠` | `interrompue` | interrupted | `11` (yellow) | Cancelled with `ctrl+c` / `SIGTERM` (`annulée`) or reconciled after process death (`interrompue (pid mort)`). |
| `skipped_precheck` | `–` | `pré-vérification négative` | skipped by precheck | `8` (grey) | Scheduled run whose `precheck` exited non-zero, hit `precheck_timeout_seconds`, or failed to start. Posts no macOS notification. |
| `missed` | `⊘` | `manquée` | missed | `8` (grey) | Scheduled slot overdue past `grace_minutes + 1 min`. No agent launched; only `meta.json` is written; posts a missed-slot notification. |
| `running` | `…` | `en cours` | running | `12` (blue) | Run claimed in `meta.json` while its process PID is still alive. |

### Non-status and fallback glyphs

| Condition | Glyph | Display label | English | ANSI 256 | Source |
|---|---|---|---|---|---|
| Never run *(no runs yet)* | `∅` | `jamais exécutée` *(TUI detail)* | never run | `241` (dimmed) | `internal/cli/list.go`, `internal/tui/views.go`, `internal/tui/color.go` |
| Unknown status *(unrecognized code)* | `?` | *(raw status string as-is)* | unknown | `241` (dimmed) | `state.Glyph`, `state.StatusLabel`, `tui.StatusColor` |

In the TUI list pane (`internal/tui/views.go`), a row ends with the glyph of the latest run — the status's own sign (`state.Glyph`, `∅` when never run) — in `tui.RunColor`'s color (`internal/tui/color.go`): the color of the run's **verdict** when the run is `completed` and its report opens with a sign (green for `🟢`, yellow for `🟡`/`⚠️`, red for `🔴`), otherwise `StatusColor` (`241` when never run). A run that is not `completed` keeps its status color whatever its report says. The glyph of `dernière :` in the detail pane, the glyphs of the history and the `DERNIER` glyph of `automation list` follow the same rule; `automation runs` prints its glyphs uncolored. There is no bullet: a disabled automation's row is dimmed (`241`), its cursor aside. A disabled automation displays a dimmed hollow bullet `○` (`241`).

## Triggers

`triggerLabel` (`internal/tui/views.go`) translates the two `state.Trigger*` constants stored in `meta.json`:

| Code | French label | English | Behavior |
|---|---|---|---|
| `schedule` | `planifiée` | scheduled | Started by `automation tick` (`execute <slug> --trigger schedule`). Evaluates `precheck` when set and posts macOS notifications (start, end, missed). |
| `manual` | `manuelle` | manual | Started by `automation run`, `automation execute` (default or `--trigger manual`), or TUI `r`. Skips `precheck`, leaves `next_at` untouched, and posts no macOS notifications. |

## Verdict line signs

`state.Verdict` (`internal/state/state.go`) is the verdict of a report: its first non-empty trimmed line. The TUI detail pane (`verdict : ...`), the end-of-run macOS notification (its message), and the color of a `completed` run's marks all take it from there. `verdictStyle` (`internal/tui/color.go`) renders the TUI verdict line bold, colored when the line starts with one of three signs; `tui.RunColor` gives the run's glyph the color of the same sign:

| Opening sign | ANSI 256 | Color | Typical meaning |
|---|---|---|---|
| `🟢` | `10` | Bold green | Succeeded / all clear |
| `🟡` or `⚠` *(with or without variation selector `⚠️`)* | `11` | Bold yellow | Warning / partial completion |
| `🔴` | `9` | Bold red | Failed / action required |
| *(anything else)* | *(default foreground)* | Bold | Plain summary line |

---

*Source of truth: `internal/state/state.go`, `internal/tui/color.go`, `internal/tui/views.go`, `internal/cli/list.go`.*
