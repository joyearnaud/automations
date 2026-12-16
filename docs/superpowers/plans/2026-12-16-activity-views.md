# Agenda and Success/Failure Graph Views Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add two interactive TUI views — a weekly agenda and a 14-day success/failure graph — over the existing registry/state, with the same actions as the list view (`r`, `e`, `m`, `d`, `h`, `enter`).

**Architecture:** Two new Bubble Tea view modes (`modeAgenda`, `modeGraph`) reuse `Actions`, `reload`, key bindings and the shared action handlers. Range-filtered runs come from new `schedule.Schedule.Between`, `state.Dir.ListRunsBetween`, and `Actions.RunsBetween`. A new `internal/tui/activity.go` derives per-day timelines (runs + scheduled slots matched/computed-missed/pending) and renders both views. Snapshots, demo data and the Starlight docs are updated in the same branch.

**Tech Stack:** Go (pure Go, no new dependencies), Bubble Tea / Lip Gloss, Astro Starlight docs (`docs/`, Node `>=22.23.4`, `pnpm@12.29.0`).

**Spec:** `docs/superpowers/specs/2026-12-16-activity-views-design.md`

## Global Constraints

- Pure Go, no new dependencies, no `cgo`; tests must pass with no host `pi`, `ante`, `caffeinate`, `pmset`, `ioreg` or `osascript` on `PATH`; never run `automation install/uninstall/tick` against host state.
- Language split: TUI labels and status lines in French; code, comments, commits, `README.md`, and `docs/` in English.
- No new TOML field, no change to `meta.json`/`state.json` or any file written on disk; both views are derived and read-only while rendering.
- English prompt/appendix conventions of this repo: comments explain why; tests use `t.Errorf`/`t.Fatalf`; helpers near their use.
- Go gate: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
- Docs gate (from `docs/`, wrap with `mise exec node@22 --` if host Node differs): `pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`

## Review Focus

1. **Timezones around midnight**: a run whose directory ID is written in the automation's timezone (`Europe/Paris`) must still be returned by `RunsBetween` for a viewer-zone instant near midnight, and a `-2`/`-3` collision suffix must not be dropped (pinned in Task 2).
2. **Disabled automation**: past recorded runs stay visible in agenda and graph, no slot is invented, and the summary counts ignore its non-enumerated slots (pinned in Task 4).
3. **Cron with many occurrences**: an every-minute cron must not hang rendering; at most 96 slots per day are enumerated and a cap marker `+` is shown (pinned in Task 1 and Task 4).
4. **Deterministic captures**: `Snapshot(ViewAgenda|ViewGraph, …)` must not depend on the machine timezone or clock; the snapshot model pins `demoParis()` (pinned in Task 7).
5. **Navigation state on return**: opening a report/history/form/confirm from agenda or graph and pressing `esc`/`n` returns to the same view with the same window and cursor, and delete confirmation returns to the opening view (pinned in Task 5 and Task 6).

---

## File Structure

- `internal/schedule/schedule.go`, `internal/schedule/schedule_test.go` — `Schedule.Between(from, to time.Time, max int) []time.Time`.
- `internal/state/state.go`, `internal/state/state_test.go` — `Dir.ListRunsBetween(slug string, from, to time.Time) ([]RunMeta, error)`.
- `internal/tui/actions.go`, `internal/tui/model_test.go`, `internal/tui/demo.go` — `Actions.RunsBetween`, fake and demo implementations.
- `internal/tui/model.go` — view modes, `m.loc`, range state, `openAgenda`/`openGraph`, `activityKey`, return targets (`reportFrom`, `historyFrom`, `formFrom`, `confirmFrom`).
- `internal/tui/keys.go` — new bindings and help lines.
- `internal/tui/activity.go` (new), `internal/tui/activity_test.go` (new) — timeline derivation, pure render helpers, `viewAgenda`, `viewGraph`.
- `internal/tui/confirm.go`, `internal/tui/model.go` — confirm/form/history return to opening view.
- `internal/tui/snapshot.go`, `internal/tui/snapshot_test.go`, `cmd/tui-snapshot/main.go`, `cmd/tui-snapshot/main_test.go` — `agenda` and `graph` snapshot views.
- `docs/scripts/generate-snapshots.mjs`, `docs/src/assets/captures/{agenda,graph}.html`, `docs/src/components/TuiFrame.astro`.
- `docs/src/content/docs/reference/keybindings.md`, `docs/src/content/docs/reference/statuses.md`, `docs/src/content/docs/concepts/terminal-ui.mdx`, `docs/src/content/docs/decisions/activity-views.md` (new).

---

### Task 1: `schedule.Schedule.Between`

**Files:**
- Modify: `internal/schedule/schedule.go`
- Test: `internal/schedule/schedule_test.go`

**Interfaces:**
- Consumes: existing `Schedule.Next(after time.Time) time.Time`, `Schedule.Loc`, `Parse(spec, loc)`.
- Produces: `func (s *Schedule) Between(from, to time.Time, max int) []time.Time` — occurrences strictly after `from` and at most `to` (instants compared in `s.Loc`), in `s.Loc`, ascending, at most `max` of them; `nil` when `max <= 0`, when `to` is not after `from`, or when there is no occurrence.

- [ ] **Step 1: Write failing tests in `internal/schedule/schedule_test.go`**

```go
func TestBetween_dailyWeekdaysWeeklyAndHourly(t *testing.T) {
	loc := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).Location()
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, loc) // Monday
	end := start.AddDate(0, 0, 7)
	cases := []struct {
		spec string
		want []string
	}{
		{"daily 09:00", []string{"2026-12-07 09:00", "2026-12-08 09:00", "2026-12-09 09:00", "2026-12-10 09:00", "2026-12-11 09:00", "2026-12-12 09:00", "2026-12-13 09:00"}},
		{"weekdays 09:00", []string{"2026-12-07 09:00", "2026-12-08 09:00", "2026-12-09 09:00", "2026-12-10 09:00", "2026-12-11 09:00"}},
		{"weekly mon 11:00", []string{"2026-12-07 11:00"}},
	}
	for _, c := range cases {
		s, err := Parse(c.spec, loc)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, at := range s.Between(start, end, 100) {
			got = append(got, at.Format("2006-01-02 15:04"))
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%s: got %v, want %v", c.spec, got, c.want)
		}
	}
	hourly, _ := Parse("hourly", loc)
	if got := hourly.Between(start, start.Add(3*time.Hour), 100); len(got) != 3 || !got[0].Equal(start.Add(time.Hour)) {
		t.Errorf("hourly: %v", got)
	}
}

func TestBetween_capAndBounds(t *testing.T) {
	loc := time.UTC
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 7)
	cron, err := Parse("cron * * * * *", loc)
	if err != nil {
		t.Fatal(err)
	}
	if got := cron.Between(start, end, 96); len(got) != 96 {
		t.Errorf("cap: got %d, want 96", len(got))
	}
	if got := cron.Between(start, end, 0); got != nil {
		t.Errorf("max 0: got %v", got)
	}
	daily, _ := Parse("daily 09:00", loc)
	if got := daily.Between(end, start, 10); got != nil {
		t.Errorf("to before from: %v", got)
	}
	// from is exclusive: a slot at 09:00 is excluded when from == 09:00.
	at9 := time.Date(2026, 12, 7, 9, 0, 0, 0, loc)
	if got := daily.Between(at9, end, 100); len(got) != 6 || !got[0].After(at9) {
		t.Errorf("from exclusive: %v", got)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/schedule/ -run TestBetween -v`
Expected: FAIL with `s.Between undefined`.

- [ ] **Step 3: Implement `Between` in `internal/schedule/schedule.go`**

Signature `func (s *Schedule) Between(from, to time.Time, max int) []time.Time`. Convert bounds with `from, to = from.In(s.Loc), to.In(s.Loc)`; return nil when `max <= 0 || !to.After(from)`. Loop from `cur := from`: `next := s.Next(cur)`; stop when `next.IsZero() || !next.After(cur)` (no occurrence / safety), when `next.After(to)` or `len(out) == max`; append `next`, set `cur = next`. Return `out` (nil when empty).

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/schedule/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/schedule/schedule.go internal/schedule/schedule_test.go
git commit -m "feat(schedule): add bounded Between for slot enumeration"
```

---

### Task 2: `state.Dir.ListRunsBetween`

**Files:**
- Modify: `internal/state/state.go`
- Test: `internal/state/state_test.go`

**Interfaces:**
- Consumes: `Dir.runEntries(slug)` (or `os.ReadDir` on `d.RunDir` root), `Dir.ReadMeta(slug, id)`, `RunMeta.StartedAt`, `RunMeta.ID`.
- Produces: `func (d Dir) ListRunsBetween(slug string, from, to time.Time) ([]RunMeta, error)` — runs of `slug` whose `StartedAt` is in `[from, to]` (inclusive, instant comparison), newest first (same sort as `ListRuns`), ID filled; missing `runs/` yields `nil, nil`; a corrupt `meta.json` is skipped as in `ListRuns`.

- [ ] **Step 1: Write failing tests in `internal/state/state_test.go`**

```go
func TestListRunsBetween_filtersByInstantAcrossTimezones(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	d := Dir{Root: root}
	// Run ID/dir name written in Paris time (the automation's zone).
	started := time.Date(2026, 12, 9, 23, 30, 0, 0, paris) // 22:30 UTC
	meta := RunMeta{Slug: "backup", Trigger: TriggerSchedule, Status: StatusCompleted, StartedAt: started}
	id, err := d.StartRun(meta)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun("backup", id, meta); err != nil {
		t.Fatal(err)
	}
	// Collision suffix directory, same second.
	second := started.Add(1500 * time.Millisecond)
	if _, err := d.StartRun(RunMeta{Slug: "backup", StartedAt: second, Status: StatusRunning}); err != nil {
		t.Fatal(err)
	}
	// Viewer bounds in UTC around the Paris date: a local-name filter would drop it.
	from := time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 9, 23, 0, 0, 0, time.UTC)
	runs, err := d.ListRunsBetween("backup", from, to)
	if err != nil || len(runs) != 2 {
		t.Fatalf("got %d runs, err %v", len(runs), err)
	}
	if runs[0].ID != id+"-2" || runs[1].ID != id {
		t.Errorf("ids: %q, %q (want newest first)", runs[0].ID, runs[1].ID)
	}
	if got, err := d.ListRunsBetween("backup", from.Add(-time.Hour), from.Add(-time.Minute)); err != nil || len(got) != 0 {
		t.Errorf("outside range: %v, %v", got, err)
	}
	if got, err := d.ListRunsBetween("absent", from, to); err != nil || got != nil {
		t.Errorf("missing slug: %v, %v", got, err)
	}
	// Corrupt meta is skipped.
	if err := os.WriteFile(filepath.Join(d.RunDir("backup", "20261209T200000"), "meta.json"), []byte("{"), 0o755); err == nil {
		t.Errorf("expected failure creating corrupt dir")
	}
}
```

(Adjust the corrupt-meta setup to create the directory first with `os.MkdirAll` then write `meta.json`.)

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/state/ -run TestListRunsBetween -v`
Expected: FAIL with `d.ListRunsBetween undefined`.

- [ ] **Step 3: Implement `ListRunsBetween` in `internal/state/state.go`**

Read directory entries of `<root>/<slug>/runs`; for each directory name `name`, take the base before the first `"-"` suffix, parse it with `time.ParseInLocation("20060102T150405", base, time.Local)`; skip entries whose parsed time falls outside `[from.Add(-24*time.Hour), to.Add(24*time.Hour)]` (widening for any timezone); read meta with `d.ReadMeta(slug, name)` (skip corrupt); keep when `!m.StartedAt.Before(from) && !m.StartedAt.After(to)`; sort newest first like `ListRuns` (StartedAt desc, then ID asc); return `nil, nil` when the directory is missing.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/state/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/state/state.go internal/state/state_test.go
git commit -m "feat(state): add instant-filtered ListRunsBetween"
```

---

### Task 3: `Actions.RunsBetween` and model location/range state

**Files:**
- Modify: `internal/tui/actions.go`
- Modify: `internal/tui/model_test.go` (fake), `internal/tui/demo.go` (demo), `internal/tui/actions_test.go`
- Modify: `internal/tui/model.go` (fields, `newModelWith`, `newModel`, `reload`)

**Interfaces:**
- Consumes: `state.Dir.ListRunsBetween`, `state.Dir.ListRuns`, `demoActions.Runs`.
- Produces:
  - `Actions` interface adds `RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error)`.
  - `func (a *actions) RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error)` delegates to `a.sd.ListRunsBetween`.
  - `fakeActions.RunsBetween` filters `f.runs[slug]` by `StartedAt` in `[from,to]` newest first; `demoActions.RunsBetween` filters its own `Runs(slug)` the same way.
  - `model.loc *time.Location` (default `time.Local` in `newModelWith`; `newSnapshotModel` sets `demoParis()` before `reload`).
  - Model fields: `modeAgenda`, `modeGraph` view modes; `dayCursor int`; `weekStart time.Time`; `graphEnd time.Time`; `rangeRuns map[string][]state.RunMeta`; `rangeVerdicts map[string]string`; `confirmFrom`, `historyFrom`, `formFrom viewMode`.

- [ ] **Step 1: Write failing tests**

In `internal/tui/actions_test.go` add a test that saves an automation, writes two runs via `sd.StartRun`/`FinishRun` (one inside the window, one outside) and asserts `newTestActions`'s `actions.RunsBetween` returns only the inside one. In `internal/tui/model_test.go` add `func (f *fakeActions) RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error)` and a test asserting `newModelWith(...)` leaves `m.loc == time.Local`, and that a model whose `loc` is `paris` and `now` fixed renders nothing location-dependent yet.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/tui/ -run "RunsBetween|Loc" -v`
Expected: FAIL (undefined methods/fields).

- [ ] **Step 3: Implement additions**

Add the interface method and implementations; add the fields; initialise `loc: time.Local` in `newModelWith`; in `newSnapshotModel` set `m.loc = demoParis()` before `m.reload()`; add `modeAgenda`, `modeGraph` constants after `modeConfirm`. Keep `reload` behaviour unchanged in this task.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/tui/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/tui/actions.go internal/tui/demo.go internal/tui/model.go internal/tui/model_test.go internal/tui/actions_test.go
git commit -m "feat(tui): expose range runs through Actions and pin the view location"
```

---

### Task 4: Activity timeline derivation (`internal/tui/activity.go`)

**Files:**
- Create: `internal/tui/activity.go`
- Test: `internal/tui/activity_test.go`

**Interfaces:**
- Consumes: `schedule.Schedule.Between`, `registry.Automation.ParsedSchedule`, `registry.Automation.Location`, `state.RunMeta`, `state.Glyph`, `RunColor`, `state.StatusMissed`.
- Produces (all in package `tui`):
  - `type entryKind int` with `entryRun`, `entryPending`, `entryCatchUp`, `entryMissed`, `entryCap`.
  - `type activityEntry struct { at time.Time; kind entryKind; run state.RunMeta; slot bool }` — `at` in the viewer's `loc`; `run` zero unless `kind == entryRun`; `slot` true when the entry stands for a scheduled slot (matched run, pending, catch-up, computed miss), false for a manual/unmatched run or a cap marker.
  - `const maxSlotsPerDay = 96`, `const slotTolerance = 2 * time.Minute`.
  - `func dayKey(t time.Time, loc *time.Location) time.Time` — midnight of `t`'s local date in `loc`.
  - `func activityDays(a registry.Automation, runs []state.RunMeta, from, to time.Time, loc *time.Location, now time.Time) map[time.Time][]activityEntry` — keys are `dayKey`s for each local day from `dayKey(from,loc)` while `day.Before(dayKey(to,loc))`; entries sorted by `at`; runs may include runs started after `to` (grace catch-up); for a disabled automation no slot is enumerated (only recorded runs, `slot=false`); a day with more than `maxSlotsPerDay` slots gets the first 96 plus one `entryCap` entry.
  - Slot matching rule: for each slot ascending, the earliest unused scheduled run (`Trigger == state.TriggerSchedule`, including recorded `missed` runs) whose `StartedAt` lies in `[slot, slot + grace + slotTolerance]` becomes the slot's entry; unmatched slots become `entryPending` when `slot.After(now)`, `entryCatchUp` when `!slot.After(now)` and `now` is at most `slot + grace + slotTolerance`, else `entryMissed`. Unused runs with `StartedAt` in `[from, to)` become `entryRun` with `slot=false` on their `StartedAt` day.
  - `func entryGlyph(e activityEntry) string` — run: `state.Glyph(run.Status)`; pending `·`; catch-up `…`; missed `⊘`; cap `+`.
  - `func entryGlyphStyle(e activityEntry, verdicts map[string]string) lipgloss.Style` — run: `glyphStyle(run.Status, verdicts[run.ID])`; pending/cap: `subtleStyle`; catch-up: `lipgloss.NewStyle().Foreground(lipgloss.Color(colorBlue))`; missed: `glyphStyle(state.StatusMissed, "")`.
  - `type agendaCounts struct { Due, Completed, Failed, Missed, Skipped, Running int }` and `func (c agendaCounts) String() string` — counts of `slot == true` entries with `at` not after `now` over the week: `Due` all due slots, `Completed` runs with `completed`, `Failed` runs with `failed`/`timeout`/`interrupted`, `Missed` `entryMissed` or runs with `missed`, `Skipped` runs with `skipped_precheck`, `Running` runs with `running`; joins `"%d slots dus"` plus each non-zero category with French plural (`1 réussi` / `3 réussis`, `1 échec` / `2 échecs`, `1 manqué` / `3 manqués`, `1 ignoré` / `2 ignorés`, `N en cours`) with `" · "`.
  - `func sparkline(ratios []float64) string` — `▁▂▃▄▅▆▇█`, index `int(math.Round(clamp(ratio,0,1)*7))`.
  - `func (m *model) loadRange() []error` — range for the current mode: agenda `[m.weekStart, m.weekStart+7d)`; graph `[dayKey(graphEnd)-13d, graphEnd+1d)`; fetch runs from display `from` to display `to` plus `maxGrace + slotTolerance` for enabled automations' grace; fills `m.rangeRuns` and `m.rangeVerdicts` (`m.reportVerdict`), returns non-nil read errors.

- [ ] **Step 1: Write failing tests in `internal/tui/activity_test.go`**

```go
func TestActivityDays_matchesSlotsAndMarksPendingAndMissed(t *testing.T) {
	a := twoAutomations()[0] // status, weekdays 09:00, Paris, grace 720
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris) // Thu
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)  // Mon
	to := from.AddDate(0, 0, 7)
	runs := []state.RunMeta{
		demoRun(a, time.Date(2026, 12, 7, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		demoRun(a, time.Date(2026, 12, 8, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		demoRun(a, time.Date(2026, 12, 9, 9, 0, 0, 0, paris), 1, state.StatusFailed, 1, "code de sortie 1"),
		// Manual run on a day with no slot day (Saturday) stays visible.
		{Slug: a.Slug, Trigger: state.TriggerManual, StartedAt: time.Date(2026, 12, 12, 15, 0, 0, 0, paris), Status: state.StatusCompleted},
	}
	days := activityDays(a, runs, from, to, paris, now)
	mon := days[dayKey(from, paris)]
	if len(mon) != 1 || mon[0].kind != entryRun || !mon[0].slot || mon[0].run.Status != state.StatusCompleted {
		t.Errorf("monday: %+v", mon)
	}
	thu := days[dayKey(time.Date(2026, 12, 10, 0, 0, 0, 0, paris), paris)]
	if len(thu) != 1 || !thu[0].slot || thu[0].kind != entryCatchUp {
		t.Errorf("thursday 09:00 (today 10:07, within grace, no run): %+v", thu)
	}
	fri := days[dayKey(time.Date(2026, 12, 11, 0, 0, 0, 0, paris), paris)]
	if len(fri) != 1 || fri[0].kind != entryPending {
		t.Errorf("friday (future): %+v", fri)
	}
	sat := days[dayKey(time.Date(2026, 12, 12, 0, 0, 0, 0, paris), paris)]
	if len(sat) != 1 || sat[0].slot || sat[0].kind != entryRun {
		t.Errorf("saturday manual run: %+v", sat)
	}
}

func TestActivityDays_disabledKeepsRunsWithoutSlots(t *testing.T) {
	a := twoAutomations()[0]
	a.Enabled = false
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	runs := []state.RunMeta{demoRun(a, time.Date(2026, 12, 8, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, "")}
	days := activityDays(a, runs, from, from.AddDate(0, 0, 7), paris, now)
	all := 0
	for _, entries := range days {
		for _, e := range entries {
			all++
			if e.slot {
				t.Errorf("disabled automation has a slot entry: %+v", e)
			}
		}
	}
	if all != 1 {
		t.Errorf("got %d entries, want only the recorded run", all)
	}
}

func TestActivityDays_capEveryMinuteCron(t *testing.T) {
	a := twoAutomations()[0]
	a.Schedule = "cron * * * * *"
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	days := activityDays(a, nil, from, from.AddDate(0, 0, 1), paris, from)
	entries := days[dayKey(from, paris)]
	if len(entries) != maxSlotsPerDay+1 || entries[len(entries)-1].kind != entryCap {
		t.Errorf("cap: got %d entries, last %+v", len(entries), entries[len(entries)-1])
	}
}

func TestSummaryAndSparkline(t *testing.T) {
	c := agendaCounts{Due: 9, Completed: 7, Failed: 1, Missed: 1}
	if got := c.String(); got != "9 slots dus · 7 réussis · 1 échec · 1 manqué" {
		t.Errorf("summary: %q", got)
	}
	if got := sparkline([]float64{0, 0.5, 1}); got != "▁▅█" {
		t.Errorf("sparkline: %q", got)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/tui/ -run "TestActivityDays|TestSummaryAndSparkline" -v`
Expected: FAIL (undefined identifiers).

- [ ] **Step 3: Implement `internal/tui/activity.go` helpers**

Implement the types and pure functions per the Interfaces block; `activityDays` enumerates each day's slots via `sched.Between(dayStart.In(loc), dayEnd.In(loc), maxSlotsPerDay+1)` (converted to instants), marks cap when more than `maxSlotsPerDay` were returned, matches runs greedily, builds day-keyed slices sorted by `at` (stable order: `entryRun` before non-run at the same instant when one consumed the slot). `loadRange` iterates `m.items`, computes the grace of enabled automations, calls `m.act.RunsBetween(a.Slug, fetchFrom, fetchTo)`, fills `m.rangeRuns[a.Slug]` and `m.rangeVerdicts[slug+"/"+run.ID]`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/tui/ -run "TestActivityDays|TestSummaryAndSparkline" -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/tui/activity.go internal/tui/activity_test.go
git commit -m "feat(tui): derive per-day activity timelines from schedules and runs"
```

---

### Task 5: Agenda view, keys, navigation, and shared actions

**Files:**
- Modify: `internal/tui/model.go`, `internal/tui/keys.go`, `internal/tui/confirm.go`, `internal/tui/activity.go`
- Test: `internal/tui/activity_test.go`, `internal/tui/model_test.go`, `internal/tui/layout_test.go`

**Interfaces:**
- Consumes: Task 4 `activityDays`, `entryGlyph`, `entryGlyphStyle`, `agendaCounts`, `dayKey`, `loadRange`.
- Produces:
  - `func (m *model) openAgenda() (tea.Model, tea.Cmd)` — sets `m.mode = modeAgenda`, `m.weekStart = weekStartOf(m.now(), m.loc)`, `m.dayCursor = int(m.now().In(m.loc).Weekday()+6)%7` (Monday=0), runs `m.loadRange()` (errors become status), returns.
  - `func weekStartOf(t time.Time, loc *time.Location) time.Time` — Monday 00:00 in `loc`.
  - `func viewAgenda(m *model) string` in `activity.go`: header `"Agenda — semaine <ISO week> · <jour date> · <timezone name>"`; column headers `lun. 07` … `dim. 13` with today highlighted; one row per automation with `scheduleColumn(a)+" "+a.Slug` label (dimmed if disabled), `▌` cursor on the selected row, cells from that day's entries (`entryGlyph`/`entryGlyphStyle`), at most 4 glyphs then `+N`; selected cell (cursor row × `dayCursor`) highlighted; summary line (`agendaCounts.String()`) above the footer; error/status lines like `viewList`.
  - Key handler `func (m *model) activityKey(msg tea.KeyMsg) (tea.Model, tea.Cmd)` shared by agenda and graph: `esc` → `modeList`; `↑`/`↓` → `m.move(±1)` (wrap, reload detail not needed); `←`/`→` clamp `dayCursor` in `[0, span-1]` (7 for agenda, 14 for graph, 0 = oldest day); `pgup`/`pgdown` shift `weekStart` ∓7 days or `graphEnd` ∓14 days and call `m.loadRange()`; `t` resets to today (same as opening); `enter` opens the report of the latest real run of the selected cell (`entryRun` with the greatest `StartedAt`) via `m.openReport(run, m.mode)`, else sets `m.status = "aucune exécution ce jour"`; `r`/`e`/`m`/`d`/`h` reuse `runNow`, `toggle`, `openForm(a,false)`, `confirmSlug/confirmFrom/ modeConfirm`, `openHistory`; `q` quits with the same in-flight guard as `listKey`.
  - `keys.Agenda` (`a`/`A`, `a agenda`), `keys.Graph` (`g`/`G`, `g graphe`), `keys.Today` (`t`/`T`, `t aujourd'hui`), `keys.Left` (`left`, `←`), `keys.Right` (`right`, `→`); `helpLines[modeAgenda]` and `helpLines[modeGraph]` (two lines, consult keys then action keys `r e m d échap q`); `listKey` opens `openAgenda`/`openGraph`.
  - `openHistory` records `m.historyFrom = m.mode`; `historyKey` back uses `m.historyFrom`; `openForm` records `m.formFrom = m.mode`; `closeForm` returns to `m.formFrom`; confirm opened from a view records `m.confirmFrom`; `confirmKey`/`deleteConfirmed` return to `m.confirmFrom` (default `modeList`).
  - `reload()` calls `m.loadRange()` when `m.mode` is `modeAgenda`/`modeGraph` and appends its errors to warnings.

- [ ] **Step 1: Write failing tests**

In `internal/tui/activity_test.go` add a `newAgendaTestModel(t)` helper building a model over `fakeActions` with `twoAutomations()`, the runs listed in `TestActivityDays_*`, `now` fixed at Thu 2026-12-10 10:07 Paris and `m.loc = paris`, then:

```go
func TestAgendaView_showsWeekCellsAndSummary(t *testing.T) {
	m := newAgendaTestModel(t) // fakeActions with status Mon-Wed runs, backup Mon-Wed runs, inventory Mon missed; now Thu 2026-12-10 10:07 Paris
	if _, cmd := m.openAgenda(); cmd != nil {
		m.Update(cmd())
	}
	s := Strip(viewAgenda(m))
	for _, want := range []string{"Agenda — semaine 50", "lun. 07", "jeu. 10", "09:00 status", "23:00 backup", "11:00 inventory", "slots dus", "manqué"} {
		if !strings.Contains(s, want) {
			t.Errorf("agenda lacks %q:\n%s", want, s)
		}
	}
}

func TestAgendaKeys_actionsAndReturn(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('a'))
	if m.mode != modeAgenda {
		t.Fatalf("mode = %v", m.mode)
	}
	// right moves the day cursor, left moves it back; pgdown advances a week.
	m.Update(key(tea.KeyRight))
	if m.dayCursor != 4 {
		t.Errorf("dayCursor = %d, want 4 (Thursday 0-based)", m.dayCursor)
	}
	m.Update(key(tea.KeyPgDown))
	if !m.weekStart.Equal(time.Date(2026, 12, 14, 0, 0, 0, 0, paris)) {
		t.Errorf("weekStart = %v", m.weekStart)
	}
	// r runs the selected automation, e toggles it.
	slug := m.selected().Slug
	m.Update(press('r'))
	if len(m.act.(*fakeActions).ran) != 1 {
		t.Errorf("run not dispatched")
	}
	m.Update(press('e'))
	if _, ok := m.act.(*fakeActions).toggled[slug]; !ok {
		t.Errorf("toggle not dispatched")
	}
	// h opens the history from the agenda and esc comes back to the agenda.
	m.Update(press('h'))
	if m.mode != modeHistory {
		t.Fatalf("mode after h = %v", m.mode)
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeAgenda {
		t.Errorf("history return = %v, want agenda", m.mode)
	}
	// m opens the form and esc (formCancelMsg) returns to the agenda.
	m.Update(press('m'))
	if m.mode != modeForm {
		t.Fatalf("mode after m = %v", m.mode)
	}
	m.Update(formCancelMsg{})
	if m.mode != modeAgenda {
		t.Errorf("form return = %v, want agenda", m.mode)
	}
	// enter opens a report and esc comes back to the agenda.
	m.Update(press('t'))
	m.Update(press('enter'))
	if m.mode != modeReport {
		t.Fatalf("mode after enter = %v", m.mode)
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeAgenda {
		t.Errorf("mode after esc = %v, want agenda", m.mode)
	}
	// d opens confirm; n returns to agenda.
	m.Update(press('d'))
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v", m.mode)
	}
	m.Update(press('n'))
	if m.mode != modeAgenda {
		t.Errorf("confirm return = %v, want agenda", m.mode)
	}
}
```

(Adapt to the fake's existing recording fields.)

In `internal/tui/layout_test.go` add a bounds test: `viewAgenda(m)` at `80x24` and `100x30` has every line `lipgloss.Width(line) <= width` and at most `height` lines.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/tui/ -run "TestAgenda" -v`
Expected: FAIL (undefined `openAgenda`, `viewAgenda`, `modeAgenda`).

- [ ] **Step 3: Implement agenda view, keys, navigation and return targets**

Add `viewAgenda` and its cell/label helpers to `activity.go`; add the key bindings and help lines to `keys.go`; add `openAgenda`, `openGraph` stub (Task 6 fills the renderer), `activityKey`, `weekStartOf`, the return-target fields and `reload` range loading to `model.go`; update `confirm.go` to return to `confirmFrom`; keep `layout_test` green (move `a`/`g` hints to the second list line if the first overflows 80 columns).

- [ ] **Step 4: Run the full Go test suite**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/tui/model.go internal/tui/keys.go internal/tui/confirm.go internal/tui/activity.go internal/tui/activity_test.go internal/tui/model_test.go internal/tui/layout_test.go
git commit -m "feat(tui): add the week agenda view with shared actions"
```

---

### Task 6: Graph view, sparkline, detail panel

**Files:**
- Modify: `internal/tui/activity.go`, `internal/tui/model.go`
- Test: `internal/tui/activity_test.go`, `internal/tui/model_test.go`

**Interfaces:**
- Consumes: Task 4 `activityDays`, `entryGlyph`, `entryGlyphStyle`, `sparkline`, `dayKey`, `loadRange`; Task 5 `activityKey`.
- Produces:
  - `func (m *model) openGraph() (tea.Model, tea.Cmd)` — `m.mode = modeGraph`, `m.graphEnd = dayKey(m.now(), m.loc)`, `m.dayCursor = 13`, `m.loadRange()`.
  - `func viewGraph(m *model) string` in `activity.go`: header `"Graphe — <jj/mm> → <jj/mm>"` over the 14 days ending `graphEnd`; day-number column header with today highlighted; one row per automation (slug label, dimmed if disabled), cell = glyph of the last entry of that day's timeline (`entryGlyph`) plus `+N` for the other entries (compact), blank when empty; selected cell (cursor row × `dayCursor`, 13 = today) highlighted; below the grid a sparkline line for the selected automation `"réussite 14 j : <sparkline> <pct> % · <n> j"` or `"réussite 14 j : —"` when no day has a due slot; below that a detail panel for the selected cell listing every entry of that automation and day (`HH:MM <glyph> <label>` with duration and verdict for runs, `manquée` for computed misses, `en attente` for pending/catch-up, `aucune exécution ce jour` when empty); footer and status lines like the other views.
  - `func (m *model) successRates(slug string) (ratios []float64, pct int, days int)` — per day in the graph window with at least one due `slot` entry, ratio `completed/due`, overall percentage rounded, number of days counted.
  - `func (m *model) selectedCellEntries() []activityEntry` — entries of the selected automation on the day at `dayCursor` in the displayed window.

- [ ] **Step 1: Write failing tests in `internal/tui/activity_test.go`**

```go
func TestGraphView_gridSparklineAndDetail(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('g'))
	if m.mode != modeGraph {
		t.Fatalf("mode = %v", m.mode)
	}
	s := Strip(viewGraph(m))
	for _, want := range []string{"Graphe — 27/11 → 10/12", "backup", "status", "inventory", "réussite 14 j :", "aucune exécution ce jour"} {
		if !strings.Contains(s, want) {
			t.Errorf("graph lacks %q:\n%s", want, s)
		}
	}
	// Move the cursor onto a cell with runs: detail panel names the run.
	m.Update(key(tea.KeyLeft))
	s = Strip(viewGraph(m))
	if !strings.Contains(s, "réussie") && !strings.Contains(s, "manquée") {
		t.Errorf("selected cell detail missing:\n%s", s)
	}
}

func TestGraphKeys_windowShiftAndWindowBounds(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('g'))
	m.Update(key(tea.KeyPgDown))
	if !m.graphEnd.Equal(time.Date(2026, 12, 24, 0, 0, 0, 0, paris)) {
		t.Errorf("graphEnd = %v", m.graphEnd)
	}
	m.Update(press('t'))
	if !m.graphEnd.Equal(time.Date(2026, 12, 10, 0, 0, 0, 0, paris)) || m.dayCursor != 13 {
		t.Errorf("today reset: end %v cursor %d", m.graphEnd, m.dayCursor)
	}
	m.Update(key(tea.KeyLeft))
	if m.dayCursor != 12 {
		t.Errorf("left: cursor %d", m.dayCursor)
	}
	// enter opens the latest real run of the selected cell or sets the status line.
	m.Update(press('t'))
	// Today (10 Dec) has the status run at 09:00.
	m.Update(press('enter'))
	if m.mode != modeReport {
		t.Errorf("mode after enter on a run cell = %v", m.mode)
	}
}
```

In `internal/tui/layout_test.go` add the same line-width/line-count bounds check for `viewGraph` at `80x24`, `100x30`, `120x40`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/tui/ -run "TestGraph" -v`
Expected: FAIL (undefined `viewGraph`, `openGraph`, `successRates`).

- [ ] **Step 3: Implement the graph view**

Add `viewGraph`, `successRates`, `selectedCellEntries` and helpers to `activity.go`; wire `openGraph` and the graph title into the view switch/Update of `model.go`; reuse `activityKey` (its `←`/`→` range is 14 for graph).

- [ ] **Step 4: Run the full Go test suite**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/tui/model.go internal/tui/activity.go internal/tui/activity_test.go internal/tui/model_test.go internal/tui/layout_test.go
git commit -m "feat(tui): add the navigable success/failure graph view"
```

---

### Task 7: Deterministic snapshots for agenda and graph

**Files:**
- Modify: `internal/tui/snapshot.go`, `internal/tui/snapshot_test.go`
- Modify: `cmd/tui-snapshot/main.go`, `cmd/tui-snapshot/main_test.go`
- Modify: `docs/scripts/generate-snapshots.mjs`
- Create: `docs/src/assets/captures/agenda.html`, `docs/src/assets/captures/graph.html`
- Modify: `docs/src/components/TuiFrame.astro`

**Interfaces:**
- Consumes: `Snapshot`, `newSnapshotModel`, `demoActions`, `demoNow`, `demoParis`, `demo.run` slices.
- Produces: `ViewAgenda SnapshotView = "agenda"`, `ViewGraph SnapshotView = "graph"`; `Snapshot` opens the agenda/graph on the demo model (with `m.loc = demoParis()` and `m.now = demoNow`); `cmd/tui-snapshot -view agenda|graph` accepts both; `generate-snapshots.mjs` `VIEWS = ['list', 'history', 'form', 'agenda', 'graph']`; `TuiFrame.astro` `CaptureName = 'list' | 'history' | 'form' | 'agenda' | 'graph'` with the two imports.

- [ ] **Step 1: Write failing tests**

In `internal/tui/snapshot_test.go` extend `snapshotViews` to include `ViewAgenda`, `ViewGraph`, and add:

```go
func TestSnapshot_agendaShowsWeek50OnEveryMachine(t *testing.T) {
	s := Strip(Snapshot(ViewAgenda, 100, 30))
	for _, want := range []string{"Agenda — semaine 50", "lun. 07", "09:00 status", "23:00 backup", "slots dus"} {
		if !strings.Contains(s, want) {
			t.Errorf("agenda snapshot lacks %q:\n%s", want, s)
		}
	}
}

func TestSnapshot_graphShowsFourteenDays(t *testing.T) {
	s := Strip(Snapshot(ViewGraph, 100, 30))
	for _, want := range []string{"Graphe —", "backup", "status", "réussite 14 j :"} {
		if !strings.Contains(s, want) {
			t.Errorf("graph snapshot lacks %q:\n%s", want, s)
		}
	}
}
```

In `cmd/tui-snapshot/main_test.go` add a case that `-view agenda` and `-view graph` exit 0 and print a non-empty first line.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/tui/ ./cmd/tui-snapshot/ -run Snapshot -v`
Expected: FAIL (unknown views / flag rejection).

- [ ] **Step 3: Implement snapshot wiring**

Add the `SnapshotView` constants and the `switch` cases in `Snapshot`: for agenda call `m.openAgenda()`, for graph `m.openGraph()`; handle their returned errors by ignoring the cmd (demo has no errors). Update the `-view` validation and usage text in `cmd/tui-snapshot/main.go` to `list|history|form|agenda|graph`. Update `VIEWS` in `generate-snapshots.mjs` and add the two capture imports/map entries to `TuiFrame.astro`.

- [ ] **Step 4: Regenerate captures and run the Go tests**

Run: `go test ./internal/tui/ ./cmd/tui-snapshot/ -v` (PASS), then from `docs/`: `pnpm snapshots` (writes `agenda.html` and `graph.html`), then `pnpm snapshots:check`.
Expected: `snapshots:check: ok (list, history, form, agenda, graph)`.

- [ ] **Step 5: Commit**

```bash
git add internal/tui/snapshot.go internal/tui/snapshot_test.go cmd/tui-snapshot/main.go cmd/tui-snapshot/main_test.go docs/scripts/generate-snapshots.mjs docs/src/assets/captures/agenda.html docs/src/assets/captures/graph.html docs/src/components/TuiFrame.astro
git commit -m "feat(docs): snapshot the agenda and graph views"
```

---

### Task 8: Documentation, ADR, and full verification gates

**Files:**
- Modify: `docs/src/content/docs/reference/keybindings.md`
- Modify: `docs/src/content/docs/reference/statuses.md`
- Modify: `docs/src/content/docs/concepts/terminal-ui.mdx`
- Create: `docs/src/content/docs/decisions/activity-views.md`

**Interfaces:**
- Consumes: Tasks 5–7 (keys, views, captures).
- Produces: complete reference and guide pages plus the ADR; no code changes beyond doc fixes found by the gates.

- [ ] **Step 1: Update `reference/keybindings.md`**

Add `a` (`a agenda`) and `g` (`g graphe`) to the `modeList` table; add `## Agenda view (modeAgenda)` and `## Graph view (modeGraph)` tables covering `↑`/`↓`, `←`/`→`, `pgup`/`pgdown`, `t`, `enter`, `r`, `e`, `m`, `d`, `h`, `esc`, `q` with their French footer hints and behavior; mention that `enter` opens the latest run of the selected day/cell and `esc` returns to the agenda/graph.

- [ ] **Step 2: Update `reference/statuses.md`**

Under "Non-status and fallback glyphs", add a small table of the agenda/graph derived marks: pending future slot `·` (dimmed), catch-up slot within grace `…` (blue), computed missed slot `⊘` (grey), capped day `+` (dimmed), `+N` count in graph cells; state they are never stored in `meta.json`.

- [ ] **Step 3: Update `concepts/terminal-ui.mdx`**

Add `## Agenda view` and `## Graph view` sections with `<TuiFrame capture="agenda" … />` and `<TuiFrame capture="graph" … />`, describing navigation, the summary line, the sparkline and the detail panel, and that the same actions (`r`, `e`, `m`, `d`, `h`, `enter`) apply to the selected automation.

- [ ] **Step 4: Add `decisions/activity-views.md`**

Short ADR (frontmatter with `title`, `description`, `sidebar.order` after existing ADRs): context (static timetable on the site, per-automation history only), decision (two derived TUI views, slot matching in `[slot, slot + grace + 2 min]`, computed misses past grace, timezone-aware `ListRunsBetween`, pinned viewer location for captures), consequences (no schema change; heuristic limit under overlapping grace windows; four follow-up ideas tracked as issues #3–#6).

- [ ] **Step 5: Run every verification gate**

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...
cd docs && pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist
```

Expected: all commands exit 0. Fix any reference/snapshot drift and rerun until clean.

- [ ] **Step 6: Commit**

```bash
git add docs/src/content/docs/reference/keybindings.md docs/src/content/docs/reference/statuses.md docs/src/content/docs/concepts/terminal-ui.mdx docs/src/content/docs/decisions/activity-views.md
git commit -m "docs: document the agenda and graph views"
```
