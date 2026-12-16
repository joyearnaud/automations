# Design: Agenda and Success/Failure Graph Views in the TUI

Date: 2026-12-16
Worktree: `.worktrees/automation-view`
Branch: to be named by the plan (e.g. `feat/activity-views`)

## 1. Intent and Why

The terminal interface (`internal/tui`) currently offers five views: the
two-pane list/detail, a per-automation run history, a full-width report, the
create/edit form, and the delete confirmation. Seeing *when* automations run
and *how reliably* they ran over time means opening each automation's history
in turn, and the documentation site's week timetable exists only as a static
HTML figure.

This change adds two read-and-act views to the same TUI, over the same
registry, state tree and runner:

1. **Agenda** — one week at a time, one row per automation, one column per
   day, each scheduled slot carrying the glyph of the run that filled it (or
   of its pending / missed state), with a week summary line.
2. **Graph** — a grid of the last 14 days (one row per automation, one column
   per day) with a success-rate sparkline and a detail panel for the selected
   cell; every cell is navigable and `enter` opens the selected run's report.

Both views keep the same actions as the list view (`r` run now, `e`
enable/disable, `m` edit, `d` delete, `h` history, `enter` report), so the
user can inspect execution logs and launch the same actions without leaving
the new views. Four further ideas (8-week reliability map, upcoming view,
average duration/failure rate, live journal streaming) are deliberately out
of scope and tracked as separate GitHub issues for their own worktrees.

## 2. Goals, Non-Goals, and Anti-Goals

### Goals

- Add `modeAgenda` and `modeGraph` views to the Bubble Tea model, opened
  from the list view with `a` and `g` respectively, returning to the list on
  `esc` (or `a`/`g` again as the back key of their view, consistent with
  `h` in the history view).
- **Agenda view**:
  - Show one ISO week (Monday→Sunday, week number and date in the header),
    defaulting to the week containing `m.now()`.
  - One row per automation, sorted like the list (registry order), labelled
    with its compact schedule and slug/name; disabled automations are shown
    dimmed and without slots, consistent with the list.
  - One column per weekday with the day number; today's column is
    highlighted (accent colour, as the site timetable).
  - Each cell is derived from the automation's schedule and its runs:
    - no slot that day: blank;
    - slot not yet due (in the future): `·` dimmed;
    - slot within its grace window with no run yet: `…` (pending catch-up);
    - slot matched to a run: `state.Glyph(run.Status)` coloured by the
      existing run/verdict colours (`tui.RunColor` rule); several slots in a
      day show several glyphs, capped (e.g. 4 glyphs then `+N`);
    - slot past grace with no run record: `⊘` dimmed (computed missed).
  - Summary line under the grid: slots due, completed, failed (failed /
    timeout / interrupted), missed, skipped-by-precheck, in-flight — only
    categories with a non-zero count, in French (e.g.
    `9 slots dus · 7 réussis · 1 manqué · 1 échec`).
  - Navigation: `↑`/`↓` select an automation row; `←`/`→` select a day in the
    displayed week; `pgup`/`pgdown` move one week back/forward; `t` returns
    to the current week. Selection is (automation, day cell), highlighted.
  - `enter` opens the report of the latest run of the selected automation
    on the selected day (full-width report view, `esc` returns to the
    agenda). A cell with no run shows a French status line stating so.
- **Graph view**:
  - Show a window of 14 days ending today (rightmost column = today), with
    the date of each column in the header (day number, weekday initial or
    two letters).
  - One row per automation (same order and dimming as the agenda); for a
    day, the cell timeline is the day's runs plus the computed missed slots
    of enabled automations, all sorted by instant. The cell shows the glyph
    of the latest entry (so a recorded miss and a computed miss at the same
    time render the same), and appends `+N` for the other entries (compact).
    Blank when the timeline is empty. Glyphs use the same colour rules as the
    list.
  - Navigation: `↑`/`↓` select an automation row; `←`/`→` select a day;
    `pgup`/`pgdown` shift the window by 14 days back/forward; `t` returns
    to the window ending today.
  - Below the grid:
    - a success-rate sparkline for the selected automation over the window
      (block characters `▁▂▃▄▅▆▇█`, one per day, blank days skipped) with the
      overall percentage and number of days counted;
    - a detail panel for the selected cell: every run of that automation on
      that day, each with time, glyph, French status label, duration and
      verdict (when a report exists); computed missed slots are named
      `manquée`; nothing shows `aucune exécution ce jour`.
  - `enter` opens the report of the latest real run of the day (the latest
    run entry in the timeline; if the latest entry is a computed miss with
    no recorded run, the selection falls back to the latest real run, and a
    French status line says there is none). When several runs exist the
    panel lists them and history `h` gives all.
- **Shared actions in both views**: `r` launch now, `e` toggle enabled,
  `m` edit, `d` delete (confirmation), `h` history, `enter` report, `q` quit
  with the same in-flight guard, `esc` back to the list. Actions operate on
  the selected automation; after a write the views reload and keep their
  selection when the automation still exists. Delete confirmation returns to
  the view it was opened from (`confirmFrom`), not always to the list.
- **Data access**: add a range-filtered run listing so the views do not read
  every historical run on each reload:
  - `state.Dir.ListRunsBetween(slug, from, to)` (or equivalent) filters over
    *instants*: run directory names (`YYYYMMDDTHHMMSS`, optionally with a
    `-2`/`-3` collision suffix) are written in the automation's timezone, not
    the viewer's, so the name pre-filter is widened by a day on each side,
    the suffix stripped, and the result filtered on `meta.StartedAt` in
    `[from, to]`;
  - expose it through `Actions` (`RunsBetween`) with the production
    implementation and the fake/demo implementations.
  - Slot enumeration uses `schedule.Schedule`: add a bounded `Between(from,
    to)` (or iterate `Next`) with a safety cap on the number of slots per day
    (e.g. 96) so an every-minute cron cannot hang the rendering; a capped day
    shows a cap marker (`+`) rather than silently dropping the rest.
- **Run-to-slot matching**: a scheduled run fills the latest slot of its
  slug in `[slot, slot + grace + 1 min]` at or before `run.StartedAt`
  (recorded missed runs already carry `StartedAt = slot`); each run is
  consumed by one slot. A slot with no matching run and `now > slot +
  grace + 1 min` is computed missed. This heuristic is documented, with its
  limit (overlapping slots under long grace windows).
- **Snapshots and docs**: add `agenda` and `graph` to `tui.SnapshotView`
  (`cmd/tui-snapshot -view agenda|graph`), the `docs/scripts/generate-snapshots.mjs`
  `VIEWS` list, `docs/src/assets/captures/{agenda,graph}.html`, and
  `TuiFrame.astro`. Update `docs/src/content/docs/reference/keybindings.md`
  (new list keys `a`/`g`, new view sections), `reference/statuses.md` if new
  pending glyphs are documented, `concepts/terminal-ui.mdx` (new sections
  with captures), and add an ADR in
  `docs/src/content/docs/decisions/activity-views.md` for the derived-slot
  model and run-to-slot matching.

### Non-Goals

- The four extra ideas tracked as separate issues: 8-week reliability map,
  "upcoming" deadlines view, average duration / failure rate, live journal
  streaming.
- Persisting any new state or changing `meta.json`, `state.json`, or files on
  disk. Both views are derived from the registry, schedules, and existing
  runs.
- A web/HTML interface: the views live in the TUI; the docs site only embeds
  regenerated captures.
- Editing or adding new automation fields; the form stays unchanged.
- Changing the list, history, report, or form behaviours beyond the shared
  `confirmFrom` return target and the new `a`/`g` keys.

### Anti-Goals

- Never write, delete, or execute anything while merely rendering the agenda
  or the graph.
- Never block the UI on reading old runs or enumerating unbounded cron slots.
- Never show a run as filling two slots, or invent a slot for a disabled
  automation.
- Never break the existing tests, snapshots, or the French/English language
  split (UI labels in French, code/docs/commits in English).

## 3. Constraints

- Pure Go, no new dependencies, no cgo, no host macOS tools invoked by tests.
- Tests must pass with no `pi`, `ante`, `caffeinate`, `pmset`, or `ioreg` on
  `PATH`; use `fakeActions`, `demoActions` and injected clock (`m.now`).
- UI copy in French; code, comments, commits, `README.md`, and `docs/` in
  English.
- Documentation obligations from `AGENTS.md`: reference updates, TUI capture
  regeneration (`pnpm snapshots`), `pnpm test && pnpm verify:reference &&
  pnpm snapshots:check && pnpm build && pnpm check:dist`, plus the Go gate
  `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`.
- No new TOML option or CLI flag, so `toml-fields.md` is untouched.

## 4. Approaches Considered

1. **Two separate view modes in the existing model (`modeAgenda`,
   `modeGraph`) — CHOSEN.** Reuses `Actions`, `reload`, key bindings, shared
   action handlers (`runNow`, `toggle`, `openForm`, `openHistory`,
   `openReport`), the colour helpers, and the snapshot/demo harness. Matches
   the existing five-mode structure and the user's choice; tests stay
   table-driven across modes.
2. **One "activity" view with tabs (agenda / graph) — rejected.** Fewer keys
   but a new nested tab state and shared header/detail compromises for two
   different navigations (week vs 14-day window, sparkline vs summary).
3. **Separate CLI subcommands (`automation agenda`, `automation graph`) —
   rejected.** Read-only and outside the interactive actions the user wants
   to keep ("les mêmes actions que maintenant").

## 5. The Design

### 5.1 Model additions

- `viewMode` values `modeAgenda`, `modeGraph`; `reportFrom` already stores
  the opening view, so `esc` from a report returns to the agenda/graph.
- View state: selected automation uses the existing `cursor` (rows are
  `m.items`); selected day `dayCursor` (0..6 for agenda, 0..13 for graph);
  agenda week anchor `weekStart` (Monday 00:00 in the viewer's local
  timezone, default the week of `m.now()`); graph window end `graphEnd`
  (day of `m.now()`, default today). Both reset on entry to "now" unless the
  user is returning from a report opened from that view (preserve cursor and
  window).
- Range data: on view entry and on every reload while in `modeAgenda` /
  `modeGraph`, load `runsBetween` for each automation over the displayed
  range extended by the automation's max grace, keeping the `[]state.RunMeta`
  and per-run verdict map (same `reportVerdict` call as history). Other views
  keep loading only the latest run, unchanged.
- `confirmFrom viewMode` so delete returns to the opening view; `openForm`
  keeps `formFrom` so `esc` in the form returns to the opening view too.
- `Actions.RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error)`,
  production implementation over `state.Dir`, plus fake/demo implementations.
- `schedule.Schedule.Between(from, to time.Time, max int) []time.Time` (or
  model-side iteration over `Next` with the cap) returning occurrences in
  `(from, to]` in the schedule's own location, capped.

### 5.2 Slot placement and timezones

- Slots are enumerated in the automation's own timezone (its
  `ParsedSchedule` location) and converted to the viewer's local timezone for
  day column and day boundary; a slot keeps its own schedule time in cell
  tooltips/report context. The agenda header displays the viewer's local
  timezone abbreviation (e.g. `Europe/Paris` when the machine is in Paris),
  matching the site timetable's header.
- Week boundaries: Monday 00:00 through Sunday 23:59:59 in the viewer's
  local time. A slot belongs to the column of the local date of its instant.
- Grace: `time.Duration(a.GraceMinutes) * time.Minute`; the tick tolerance
  adds one minute (`late > grace + 1 min`), mirrored by the views.
- Disabled automations: their row is dimmed and no slot is enumerated for
  them (no future, pending or computed-missed cell), but recorded runs of the
  range are still shown on their days, as the list view still shows their
  latest run glyph; they still accept `e` (to re-enable), `m`, `d`, `h`.
  Summary counts ignore disabled rows' non-enumerated slots.
- Viewer timezone: the model holds `m.loc` (default `time.Local`) used for
  week boundaries, day columns and the header timezone label; the demo and
  snapshot models pin `demoParis()` so captures are identical on every
  machine. Slot instants are converted from the automation's own timezone
  into `m.loc` for day placement.

### 5.3 Rendering

- New file `internal/tui/activity.go` for slot enumeration, run-to-slot
  matching, day bucketing, and the two view renderers (`viewAgenda`,
  `viewGraph`), keeping `views.go` for the existing views; styles reuse
  `okStyle`, `alertStyle`, `warningStyle`, `subtleStyle`, `selectedStyle`
  and the run colour function.
- Layout budgets: the footer (help lines) and the status line are rendered
  like the other views; the agenda grid takes the height left once the
  header, summary line and footer are laid out; the graph takes the height
  left once the header, sparkline, detail panel and footer are laid out.
  Grid columns are equal width (`max((width - labelColumn) / 7, 3)` for the
  agenda, `/ 14` for the graph); labels are truncated with `…` to the label
  column. Below 80 columns the views still render without panics and clip the
  label column first.
- Today's column is marked by an accent (selected colour/underline in the
  header and a tinted cell background where the terminal supports it — plain
  foreground accents otherwise, like `color.go` does today).
- Summary and sparkline strings are built by pure functions so unit tests
  assert them directly.
- Missing data: unreadable runs are skipped for the grid and surface as the
  existing warning lines; a broken registry file still appears as `⚠` above
  the views, same as `viewList`.

### 5.4 Keys and help

- `keyMap` gains: `Agenda` (`a`/`A`, hint `a agenda`), `Graph` (`g`/`G`,
  hint `g graphe`), `Today` (`t`/`T`, hint `t aujourd'hui`), `PrevWeek`/
  `NextWeek` and `PrevWindow`/`NextWindow` reusing `pgup`/`pgdown` with
  per-view help bindings, and `Left`/`Right` (`←`/`→`) for day selection.
- `helpLines` entries for `modeAgenda` and `modeGraph` (two lines: consult
  keys `↑↓ ←→ pgup pgdown t entrée h` then action keys `r e m d échap q`).
  List view's two help lines gain `a`/`g` in the consult line; the 80-column
  wrapping rule stays.
- List key handler: `a` opens the agenda, `g` opens the graph.
- Agenda/graph key handler: `esc` back to list; `↑↓` rows; `←→` day cursor;
  `pgup`/`pgdown` week/window shift; `t` today; `enter` report; `r`, `e`,
  `m`, `d`, `h` reuse the same handlers as list (selected automation). In
  `modeAgenda`/`modeGraph`, `q` quits (refused while a run is in flight, same
  message).
- `reportFrom` returns to the agenda or graph; the report's `esc` key already
  addresses `m.reportFrom`. `historyFrom` mirrors `confirmFrom` so `h`
  opened from the agenda or graph returns there on `esc`.

### 5.5 Snapshots and demo data

- `SnapshotView` adds `agenda` and `graph`; `cmd/tui-snapshot` accepts
  `-view agenda|graph`; `docs/scripts/generate-snapshots.mjs` `VIEWS` adds
  them; `TuiFrame.astro` imports the two new captures; `terminal-ui.mdx`
  embeds them with captions.
- The demo (`demo.go`) already provides `demoNow` = Thu 2026-12-10 10:07
  Europe/Paris and runs for Dec 6–10 plus next slots Dec 10/11/14; with the
  additions to `Actions`, `demoActions` implements `RunsBetween` by filtering
  its existing run slices, so the agenda shows week 50 and the graph shows the
  window ending Dec 10 without new fixtures. If a snapshot would look empty
  in a cell, add a deterministic demo run for backup on Dec 10 23:00 or
  status on Dec 9 (check in the plan's first task; keep `examples/*.toml`
  alignment intact).

### 5.6 Tests

- `internal/schedule`: tests for `Between`/cap semantics (daily, weekday,
  weekly, hourly, cron, empty range, cap).
- `internal/state`: tests for `ListRunsBetween` (instant bounds across
  automation timezones, `-N` suffix directories, missing slug, corrupt meta
  skipped).
- `internal/tui`: fake actions gain `RunsBetween`; tests for slot matching
  (slot filled, late catch-up, missed computed, future pending, multiple
  slots per day capped), agenda rendering at 100×30 and 80×24 (glyph, colour,
  today column, summary line, disabled row dimmed), graph rendering (grid,
  `+N`, sparkline, detail panel, navigation across windows and days), and
  keys: `a`/`g` open views; `esc` returns; `enter` opens report and `esc`
  returns to the same view; `r`/`e`/`m`/`d`/`h` act on the selected
  automation from both views; delete confirmation returns to the opening
  view; in-flight `q` refusal from both views. Snapshot tests for the two new
  views.
- Docs gate: regenerate captures, `pnpm snapshots:check`, `verify:reference`,
  `build`, `check:dist`; Go gate from `AGENTS.md`.

## 6. What Is Left to the Builder

- Exact column widths, label truncation and glyph spacing within the budgets
  above (settle by rendering at 80/100/120 columns and checking snapshots).
- Exact French wording of the two summary lines, the empty-cell messages and
  the sparkline label (follow the existing French style; update the docs'
  English translations).
- Whether the sparkline counts `completed` only or treats coloured verdicts as
  failures (default: `completed` counts as success regardless of verdict
  colour; document it).
- Exact arrangement of `activity.go` helpers and test table shapes.
