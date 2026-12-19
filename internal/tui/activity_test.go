package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

func TestActivityDays_matchesSlotsAndMarksPendingAndMissed(t *testing.T) {
	a := twoAutomations()[0]                           // status, weekdays 09:00, Paris, grace 720
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris) // Thu
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)  // Mon
	to := from.AddDate(0, 0, 7)
	runs := []state.RunMeta{
		demoRun(a, time.Date(2026, 12, 7, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		demoRun(a, time.Date(2026, 12, 8, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		demoRun(a, time.Date(2026, 12, 9, 9, 0, 0, 0, paris), 1, state.StatusFailed, 1, "exit code 1"),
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
	if got := c.summary(i18n.English); got != "9 slots due · 7 completed · 1 failed · 1 missed" {
		t.Errorf("summary: %q", got)
	}
	if got := (agendaCounts{Due: 1, Completed: 1}).summary(i18n.English); got != "1 slot due · 1 completed" {
		t.Errorf("one due slot: %q", got)
	}
	if got := (agendaCounts{}).summary(i18n.English); got != "0 slots due" {
		t.Errorf("no due slot: %q", got)
	}
	if got := sparkline([]float64{0, 0.5, 1}); got != "▁▅█" {
		t.Errorf("sparkline: %q", got)
	}
}

// newAgendaTestModel builds the model of the agenda tests: the three
// automations of the demonstration, their runs of the week of Monday
// 2026-12-07 and a clock fixed at Thursday 2026-12-10 10:07 in Paris, the
// viewer's timezone.
func newAgendaTestModel(t *testing.T) *model {
	t.Helper()
	items := []registry.Automation{
		{Slug: "backup", Name: "Nightly backup", Enabled: true, Agent: registry.AgentCommand, Schedule: "daily 23:00", Timezone: "Europe/Paris", GraceMinutes: 720},
		{Slug: "inventory", Name: "Old downloads inventory", Enabled: true, Agent: registry.AgentPi, Schedule: "weekly mon 11:00", Timezone: "Europe/Paris", GraceMinutes: 720},
		{Slug: "status", Name: "Morning status report", Enabled: true, Agent: registry.AgentCommand, Schedule: "weekdays 09:00", Timezone: "Europe/Paris", GraceMinutes: 720},
	}
	backup, inventory, status := items[0], items[1], items[2]
	runs := map[string][]state.RunMeta{
		"backup": {
			demoRun(backup, time.Date(2026, 12, 9, 23, 0, 0, 0, paris), 60, state.StatusCompleted, 0, ""),
			demoRun(backup, time.Date(2026, 12, 8, 23, 0, 0, 0, paris), 60, state.StatusFailed, 23, "code de sortie 23"),
			demoRun(backup, time.Date(2026, 12, 7, 23, 0, 0, 0, paris), 60, state.StatusCompleted, 0, ""),
		},
		"inventory": {
			demoRun(inventory, time.Date(2026, 12, 7, 11, 0, 0, 0, paris), 0, state.StatusMissed, 0, "missed: 13 h late, window 12 h"),
		},
		"status": {
			demoRun(status, time.Date(2026, 12, 10, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(status, time.Date(2026, 12, 9, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(status, time.Date(2026, 12, 8, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(status, time.Date(2026, 12, 7, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		},
	}
	reports := map[string]string{
		"status/20261210T090000": "🟢 Machine up 9 days — disk 81 % used\n",
		"status/20261209T090000": "🔴 Disk full\n",
		"backup/20261209T230000": "🟢 Backup done\n",
	}
	m := newModelWith(items, state.RunMeta{}, TickInfo{}, false, i18n.English)
	m.act = &fakeActions{items: items, runs: runs, reports: reports}
	m.loc = paris
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	m.now = func() time.Time { return now }
	m.reload()
	return m
}

func TestAgendaView_showsWeekCellsAndSummary(t *testing.T) {
	m := newAgendaTestModel(t)
	if _, cmd := m.openAgenda(); cmd != nil {
		m.Update(cmd())
	}
	s := Strip(viewAgenda(m))
	for _, want := range []string{"Agenda — week 50", "Mon 07", "Thu 10", "09:00 (d) status", "23:00 backup", "11:00 inventory", "slots due", "missed"} {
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
	m.Update(key(tea.KeyLeft))
	if m.dayCursor != 3 {
		t.Errorf("dayCursor after ← = %d, want 3", m.dayCursor)
	}
	m.Update(key(tea.KeyPgDown))
	if !m.weekStart.Equal(time.Date(2026, 12, 14, 0, 0, 0, 0, paris)) {
		t.Errorf("weekStart = %v", m.weekStart)
	}
	// r runs the selected automation, e toggles it.
	slug := m.selected().Slug
	_, cmd := m.Update(press('r'))
	if cmd == nil {
		t.Fatal("r dispatches no command")
	}
	m.Update(cmd())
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
	// m opens the form and esc (formCancelMsg) returns to the agenda; saving
	// the form returns to it as well.
	m.Update(press('m'))
	if m.mode != modeForm {
		t.Fatalf("mode after m = %v", m.mode)
	}
	m.Update(formCancelMsg{})
	if m.mode != modeAgenda {
		t.Errorf("form return = %v, want agenda", m.mode)
	}
	m.Update(press('m'))
	m.Update(formSubmitMsg{a: m.selected()})
	if m.mode != modeAgenda {
		t.Errorf("form save return = %v, want agenda", m.mode)
	}
	if saved := m.act.(*fakeActions).saved; len(saved) != 1 || saved[0].Slug != m.selected().Slug {
		t.Errorf("saved from the agenda = %+v", saved)
	}
	// t comes back to the week of now, with today selected; the status row
	// ran on Thursday: enter opens the report of its latest run there and
	// esc comes back to the agenda.
	m.Update(press('t'))
	if !m.weekStart.Equal(time.Date(2026, 12, 7, 0, 0, 0, 0, paris)) || m.dayCursor != 3 {
		t.Errorf("t: weekStart %v, dayCursor %d; want the week of Mon 7 and Thursday", m.weekStart, m.dayCursor)
	}
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyDown))
	if m.selected().Slug != "status" {
		t.Fatalf("selected = %s, want status", m.selected().Slug)
	}
	m.Update(key(tea.KeyEnter))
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
	// esc returns to the list; a opens the agenda again and a comes back.
	m.Update(key(tea.KeyEsc))
	if m.mode != modeList {
		t.Errorf("mode after esc = %v, want list", m.mode)
	}
	m.Update(press('a'))
	m.Update(press('a'))
	if m.mode != modeList {
		t.Errorf("a in the agenda = %v, want list", m.mode)
	}
}

// g opens the graph on the fourteen days ending today, today selected; in
// flight, q is refused there as in the list; esc comes back to the list.
func TestGraph_opensOnTheLastFourteenDays(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('g'))
	if m.mode != modeGraph {
		t.Fatalf("mode = %v, want graph", m.mode)
	}
	if !m.graphEnd.Equal(time.Date(2026, 12, 10, 0, 0, 0, 0, paris)) || m.dayCursor != 13 {
		t.Errorf("graphEnd %v, dayCursor %d; want Thu 10 and 13", m.graphEnd, m.dayCursor)
	}
	m.Update(key(tea.KeyLeft))
	if m.dayCursor != 12 {
		t.Errorf("dayCursor after ← = %d, want 12", m.dayCursor)
	}
	m.Update(key(tea.KeyPgUp))
	if !m.graphEnd.Equal(time.Date(2026, 11, 26, 0, 0, 0, 0, paris)) {
		t.Errorf("graphEnd after pgup = %v, want Thu 26 Nov", m.graphEnd)
	}
	m.Update(press('t'))
	if !m.graphEnd.Equal(time.Date(2026, 12, 10, 0, 0, 0, 0, paris)) || m.dayCursor != 13 {
		t.Errorf("t: graphEnd %v, dayCursor %d; want today", m.graphEnd, m.dayCursor)
	}
	_, cmd := m.Update(press('r'))
	if _, quit := m.Update(press('q')); quit != nil {
		t.Error("q quits while a run is in flight")
	}
	if !strings.Contains(m.status, "run in progress… — wait for its end") {
		t.Errorf("q while running does not explain: %q", m.status)
	}
	m.Update(cmd())
	m.Update(key(tea.KeyEsc))
	if m.mode != modeList {
		t.Errorf("mode after esc = %v, want list", m.mode)
	}
}

// The agenda and the graph read the runs of the range at every reload; a
// cell without a real run leaves enter with a status line and no report.
func TestAgenda_enterWithoutARunAndRangeReload(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('a'))
	if got := len(m.rangeRuns["status"]); got != 4 {
		t.Errorf("range runs of status = %d, want the four of the week", got)
	}
	// inventory ran only on Monday: no run on the Thursday cell.
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	if m.mode != modeAgenda || !strings.Contains(m.status, "no run that day") {
		t.Errorf("enter without a run: mode %v, status %q", m.mode, m.status)
	}
	// A run recorded in the range shows up on the next reload.
	backup := m.items[0]
	m.act.(*fakeActions).runs["backup"] = append([]state.RunMeta{demoRun(backup, time.Date(2026, 12, 10, 23, 0, 0, 0, paris), 60, state.StatusCompleted, 0, "")}, m.act.(*fakeActions).runs["backup"]...)
	m.reload()
	if got := len(m.rangeRuns["backup"]); got != 4 {
		t.Errorf("range runs of backup after the new run = %d, want 4", got)
	}
}

// verdictsFor bridges the range verdicts, keyed by slug and run ID, to the
// run-ID map entryGlyphStyle reads.
func TestAgenda_verdictsFor(t *testing.T) {
	m := newAgendaTestModel(t)
	m.openAgenda()
	if got := m.verdictsFor("status")["20261210T090000"]; !strings.HasPrefix(got, "🟢") {
		t.Errorf("verdictsFor(status) = %q, want the 🟢 verdict of the run", got)
	}
}

// activityFixtureModel builds a model over one automation and its runs, its
// clock pinned at now in Paris on a 120x40 terminal: the focused fixtures
// below need a day the shared demonstration model does not have — a computed
// miss, a day of five entries — and the colour test forces its profile on it.
func activityFixtureModel(t *testing.T, a registry.Automation, runs []state.RunMeta, reports map[string]string, now time.Time) *model {
	t.Helper()
	items := []registry.Automation{a}
	m := newModelWith(items, state.RunMeta{}, TickInfo{}, false, i18n.English)
	m.act = &fakeActions{items: items, runs: map[string][]state.RunMeta{a.Slug: runs}, reports: reports}
	m.loc = paris
	m.now = func() time.Time { return now }
	m.width, m.height = 120, 40
	m.resize()
	m.reload()
	return m
}

// wikiAutomation is the single row of the focused fixtures: one daily slot
// at 09:00 in Paris with the twelve-hour grace of the examples.
func wikiAutomation() registry.Automation {
	return registry.Automation{Slug: "wiki", Name: "Wiki sync", Enabled: true, Agent: registry.AgentCommand, Schedule: "daily 09:00", Timezone: "Europe/Paris", GraceMinutes: 720}
}

// nasjAutomation is the single row of the agenda detail panel fixtures,
// with the same daily 09:00 slot as wikiAutomation.
func nasjAutomation() registry.Automation {
	return registry.Automation{Slug: "nasj", Name: "Nasj sync", Enabled: true, Agent: registry.AgentCommand, Schedule: "daily 09:00", Timezone: "Europe/Paris", GraceMinutes: 720}
}

// multiEntryAgendaModel builds the agenda on Monday 7 December, whose cell
// holds a computed miss at 09:00 and two manual runs at 10:00 and 11:00 —
// the glyphs ⊘✓✓ — with the clock on Thursday 10 December. It returns the
// model and the two real runs, oldest first.
func multiEntryAgendaModel(t *testing.T) (*model, state.RunMeta, state.RunMeta) {
	t.Helper()
	a := nasjAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	first := demoRun(a, time.Date(2026, 12, 7, 10, 0, 0, 0, paris), 5, state.StatusCompleted, 0, "")
	first.Trigger = state.TriggerManual
	second := demoRun(a, time.Date(2026, 12, 7, 11, 0, 0, 0, paris), 60, state.StatusCompleted, 0, "")
	second.Trigger = state.TriggerManual
	reports := map[string]string{
		a.Slug + "/" + first.ID:  "🟢 First done\n",
		a.Slug + "/" + second.ID: "🟡 Second partly done\n",
	}
	m := activityFixtureModel(t, a, []state.RunMeta{second, first}, reports, now)
	m.openAgenda()
	for i := 0; i < 3; i++ { // Monday 7 December is three columns left of Thursday
		m.Update(key(tea.KeyLeft))
	}
	return m, first, second
}

// The graph shows the fourteen days ending today as two charts for the
// selected automation — daily executions by outcome, failures at the bottom
// and successes on top, and daily durations with one segment per execution
// — then a compact list of every automation with its percentage and days
// and the selected day's detail panel.
func TestGraphView_chartsListAndDetail(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('g'))
	if m.mode != modeGraph {
		t.Fatalf("mode = %v", m.mode)
	}
	s := Strip(viewGraph(m))
	for _, want := range []string{
		"Graph — 11/27 → 12/10 · Europe/Paris",
		"success / failure · 14 d", "duration · 14 d",
		"1┤", "1min┤", "30s┤", "0┤",
		// backup, daily 23:00: thirteen due days, two completed runs, one
		// failure and ten computed misses; the three runs fill the duration
		// chart.
		"success 15 % · 13 d · 2 ✓ · 1 ✗ · 10 missed",
		"longest 1 min · average 1 min · 3 runs",
		// the compact list: every automation in registry order, with its
		// aligned percentage and days counted.
		"▌ backup    15 % · 13 d",
		"  inventory  0 % · 2 d",
		"  status    40 % · 10 d",
		// the selected day's detail panel names it and lists its entry.
		"Thu 10 · backup",
		"23:00 · waiting",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("graph lacks %q:\n%s", want, s)
		}
	}
	baseline := rawLineContaining(s, "└27")
	pos := 0
	for _, day := range []string{"27", "28", "29", "30", "01", "02", "03", "04", "05", "06", "07", "08", "09", "10"} {
		i := strings.Index(baseline[pos:], day)
		if i < 0 {
			t.Errorf("the baseline lacks %q after column %d: %q", day, pos, baseline)
			break
		}
		pos += i + len(day)
	}
	lines := strings.Split(s, "\n")
	if !strings.Contains(lines[0], "Graph — 11/27 → 12/10 · Europe/Paris") ||
		!strings.Contains(lines[1], "success / failure · 14 d") || !strings.Contains(lines[1], "duration · 14 d") {
		t.Errorf("the title or the side-by-side charts are misplaced:\n%s", s)
	}
	// inventory runs on Mondays only: today's cell holds nothing.
	m.Update(key(tea.KeyDown))
	if s := Strip(viewGraph(m)); !strings.Contains(s, "Thu 10 · inventory") || !strings.Contains(s, "no run that day") {
		t.Errorf("empty cell detail missing:\n%s", s)
	}
	// status ran at 09:00 today with a 🟢 report: the detail names the run,
	// its duration and its verdict.
	m.Update(key(tea.KeyDown))
	s = Strip(viewGraph(m))
	for _, want := range []string{"09:00 ✓ completed", "1 s", "🟢 Machine up 9 days"} {
		if !strings.Contains(s, want) {
			t.Errorf("status cell detail lacks %q:\n%s", want, s)
		}
	}
}

// The graph's keys: pgup and pgdown shift the window by fourteen days, t
// comes back to the window ending today, the arrows move the day cursor,
// and enter opens the report of the selected cell's latest real run or
// explains there is none.
func TestGraphKeys_windowShiftAndWindowBounds(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('g'))
	m.Update(key(tea.KeyPgDown))
	if !m.graphEnd.Equal(time.Date(2026, 12, 24, 0, 0, 0, 0, paris)) {
		t.Errorf("graphEnd = %v", m.graphEnd)
	}
	// A window past today has no due slot: the success stats say so.
	if s := Strip(viewGraph(m)); !strings.Contains(s, "success — · 0 d") || !strings.Contains(s, "no duration") {
		t.Errorf("a future window shows outcomes or durations:\n%s", s)
	}
	m.Update(press('t'))
	if !m.graphEnd.Equal(time.Date(2026, 12, 10, 0, 0, 0, 0, paris)) || m.dayCursor != 13 {
		t.Errorf("today reset: end %v cursor %d", m.graphEnd, m.dayCursor)
	}
	m.Update(key(tea.KeyLeft))
	if m.dayCursor != 12 {
		t.Errorf("left: cursor %d", m.dayCursor)
	}
	m.Update(press('t'))
	// Today (10 Dec) holds no real run for backup, only its 23:00 slot still
	// to come: enter explains and stays on the graph.
	m.Update(key(tea.KeyEnter))
	if m.mode != modeGraph || !strings.Contains(m.status, "no run that day") {
		t.Errorf("enter without a run: mode %v, status %q", m.mode, m.status)
	}
	// status ran at 09:00 today: enter opens its report and esc returns to
	// the graph on the same window and cursors.
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	if m.mode != modeReport {
		t.Fatalf("mode after enter on a run cell = %v", m.mode)
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeGraph || !m.graphEnd.Equal(time.Date(2026, 12, 10, 0, 0, 0, 0, paris)) || m.dayCursor != 13 || m.cursor != 2 {
		t.Errorf("graph return: mode %v end %v day cursor %d row cursor %d", m.mode, m.graphEnd, m.dayCursor, m.cursor)
	}
}

// successRates counts the graph window's due entries day by day: a day
// without a due entry is left out of the ratios, and the percentage is over
// all the window's due entries; manual runs count alongside scheduled ones.
func TestGraph_successRates(t *testing.T) {
	m := newAgendaTestModel(t)
	m.openGraph()
	ratios, pct, days := m.successRates("status")
	if days != 10 || pct != 40 || len(ratios) != 10 {
		t.Errorf("status: days %d pct %d ratios %v; want 10 days, 40 %%, ten ratios", days, pct, ratios)
	}
	if got := sparkline(ratios); got != "▁▁▁▁▁▁████" {
		t.Errorf("status sparkline = %q, want six missed days then four successful ones", got)
	}
	if ratios, pct, days = m.successRates("backup"); days != 13 || pct != 15 || len(ratios) != 13 {
		t.Errorf("backup: days %d pct %d ratios %d; want 13 days, 15 %%", days, pct, len(ratios))
	}
	// A disabled automation with no recorded run has no ratio, and the line
	// says so.
	a := wikiAutomation()
	a.Enabled = false
	off := activityFixtureModel(t, a, nil, nil, time.Date(2026, 12, 10, 10, 7, 0, 0, paris))
	off.openGraph()
	if ratios, pct, days = off.successRates("wiki"); days != 0 || pct != 0 || len(ratios) != 0 {
		t.Errorf("disabled: days %d pct %d ratios %v; want none", days, pct, ratios)
	}
	if s := Strip(viewGraph(off)); !strings.Contains(s, "success — · 0 d") {
		t.Errorf("no due slot does not show the empty success stats:\n%s", s)
	}
}

// The graph counts every recorded execution, scheduled or manual, plus the
// derived missed slots: a day with one scheduled completed run and two
// manual completed runs weighs three units and reads 100 %, a manual failed
// run counts as a failure, the stats line lists every counted execution and
// the compact list's percentage and days agree with the graph.
func TestGraph_countsEveryRecordedRun(t *testing.T) {
	a := nasjAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	scheduled := demoRun(a, time.Date(2026, 12, 9, 9, 0, 0, 0, paris), 5, state.StatusCompleted, 0, "")
	manual := func(hour int, day int, status string, exitCode int) state.RunMeta {
		r := demoRun(a, time.Date(2026, 12, day, hour, 0, 0, 0, paris), 7, status, exitCode, "")
		r.Trigger = state.TriggerManual
		return r
	}
	runs := []state.RunMeta{
		scheduled,
		manual(10, 9, state.StatusCompleted, 0),
		manual(11, 9, state.StatusCompleted, 0),
		manual(10, 8, state.StatusFailed, 1),
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.openGraph()
	from, _ := m.rangeSpan()
	tallies := tallyDays(m.activityOf(a), from, graphDays, m.now())
	day := dayKey(time.Date(2026, 12, 9, 0, 0, 0, 0, paris), paris)
	i := 0
	for d := from; d.Before(day); d = d.AddDate(0, 0, 1) {
		i++
	}
	dec9 := tallies[i]
	if dec9.Due != 3 || dec9.Completed != 3 {
		t.Errorf("9 December tally = %+v, want 3 due and 3 completed", dec9)
	}
	if segs := dec9.successSegments(); len(segs) != 1 || segs[0].weight != 3 || segs[0].color != lipgloss.Color(colorGreen) {
		t.Errorf("9 December segments = %+v, want three green units", segs)
	}
	dec8 := tallies[i-1]
	if dec8.Due != 2 || dec8.Failed != 1 || dec8.Missed != 1 {
		t.Errorf("8 December tally = %+v, want 2 due, 1 failed and 1 missed", dec8)
	}
	stats := successSummary(tallies)
	if stats.Due != 17 || stats.Completed != 3 || stats.Failed != 1 || stats.Missed != 12 || stats.Days != 14 {
		t.Errorf("summary = %+v, want 17 due over 14 days: 3 completed, 1 failed, 12 missed", stats)
	}
	if got := stats.summary(i18n.English); got != "success 18 % · 14 d · 3 ✓ · 1 ✗ · 12 missed" {
		t.Errorf("stats line = %q", got)
	}
	ratios, pct, days := m.successRates(a.Slug)
	if days != 14 || pct != stats.Percent() || len(ratios) != 14 || ratios[i] != 1 {
		t.Errorf("successRates = days %d pct %d ratios %v; want 14 days, %d %% and a 100 %% 9 December", days, pct, ratios, stats.Percent())
	}
	if got := sparkline(ratios); got != "▁▁▁▁▁▁▁▁▁▁▁▁█▁" {
		t.Errorf("sparkline = %q", got)
	}
	raw, s := viewGraph(m), Strip(viewGraph(m))
	if !strings.Contains(s, "success 18 % · 14 d · 3 ✓ · 1 ✗ · 12 missed") {
		t.Errorf("graph stats do not include the manual runs:\n%s", s)
	}
	if line := rawLineContaining(raw, " nasj"); !strings.Contains(Strip(line), "18 % · 14 d") {
		t.Errorf("compact list row = %q, want the graph's 18 %% over 14 days", Strip(line))
	}
}

// dueEntry is the graph's shared population rule: every recorded run counts,
// matched to a slot or not, and a slot past due counts too — catch-up as
// undecided, computed missed as missed — while a pending slot and the cap
// marker stay out.
func TestDueEntry_countsRunsAndPastDueSlots(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, paris)
	cases := []struct {
		name string
		e    activityEntry
		want bool
	}{
		{"matched run", activityEntry{at: now.Add(-time.Hour), kind: entryRun, slot: true}, true},
		{"manual run", activityEntry{at: now.Add(-time.Hour), kind: entryRun}, true},
		{"run at now", activityEntry{at: now, kind: entryRun}, true},
		{"catch-up slot", activityEntry{at: now.Add(-time.Hour), kind: entryCatchUp, slot: true}, true},
		{"missed slot", activityEntry{at: now.Add(-2 * time.Hour), kind: entryMissed, slot: true}, true},
		{"slot due at now", activityEntry{at: now, kind: entryMissed, slot: true}, true},
		{"pending slot", activityEntry{at: now.Add(time.Hour), kind: entryPending, slot: true}, false},
		{"cap marker", activityEntry{at: now.Add(-time.Hour), kind: entryCap}, false},
	}
	for _, tc := range cases {
		if got := dueEntry(tc.e, now); got != tc.want {
			t.Errorf("%s: dueEntry = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A slot past its grace window with no run is a computed miss: it renders
// ⊘, counts as missed in the agenda's summary and reads missed in the
// graph's detail panel.
func TestActivity_computedMissedSlotRendersAndCounts(t *testing.T) {
	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris) // Thursday
	run := demoRun(a, time.Date(2026, 12, 9, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, "")
	m := activityFixtureModel(t, a, []state.RunMeta{run}, map[string]string{a.Slug + "/" + run.ID: "🟢 done\n"}, now)
	m.openAgenda()
	s := Strip(viewAgenda(m))
	if !strings.Contains(s, "⊘") {
		t.Errorf("the agenda lacks the computed miss glyph:\n%s", s)
	}
	if !strings.Contains(s, "4 slots due · 1 completed · 2 missed") {
		t.Errorf("the agenda summary does not count the computed misses:\n%s", s)
	}
	// Thursday's 09:00 slot is past due and still inside its grace window:
	// the catch-up glyph.
	if !strings.Contains(s, "…") {
		t.Errorf("the agenda lacks the catch-up glyph:\n%s", s)
	}
	// Monday 7 and Tuesday 8 December passed their grace with no run;
	// Tuesday 8 is the eleventh day of the graph's window.
	m.Update(key(tea.KeyEsc)) // back to the list
	m.Update(press('g'))
	m.Update(key(tea.KeyLeft))
	m.Update(key(tea.KeyLeft))
	s = Strip(viewGraph(m))
	if !strings.Contains(s, "⊘") || !strings.Contains(s, "09:00 ⊘ missed") {
		t.Errorf("the graph does not show the computed miss in its cell and detail:\n%s", s)
	}
}

// A completed run takes the colour of its report's sign: a report opening
// with 🟡 gives its ✓ the yellow of the verdict, in the agenda's cell and in
// the graph's.
func TestActivity_verdictColorInCells(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	run := demoRun(a, time.Date(2026, 12, 9, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, "")
	m := activityFixtureModel(t, a, []state.RunMeta{run}, map[string]string{a.Slug + "/" + run.ID: "🟡 Disk 81 % used\n"}, now)
	m.openAgenda()
	if got := viewAgenda(m); !strings.Contains(got, "\x1b[93m✓\x1b[0m") {
		t.Errorf("the agenda cell lacks the yellow ✓ of the verdict: %q", got)
	}
	m.Update(key(tea.KeyEsc)) // back to the list
	m.Update(press('g'))
	m.Update(key(tea.KeyLeft)) // Wednesday 9 December, the day of the run
	if got := viewGraph(m); !strings.Contains(got, "\x1b[93m✓\x1b[0m") {
		t.Errorf("the graph detail lacks the yellow ✓ of the verdict: %q", got)
	}
}

// A day's extra entries are capped: the agenda shows four glyphs then "+N",
// while the graph's detail panel lists every entry of the day.
func TestActivity_cellsCapExtraEntries(t *testing.T) {
	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	var runs []state.RunMeta
	for _, minute := range []int{0, 5, 10, 15, 20} {
		runs = append(runs, demoRun(a, time.Date(2026, 12, 7, 9, minute, 0, 0, paris), 1, state.StatusCompleted, 0, ""))
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.openAgenda()
	if s := Strip(viewAgenda(m)); !strings.Contains(s, "✓✓✓✓+1") {
		t.Errorf("the agenda cell does not cap at four glyphs:\n%s", s)
	}
	m.Update(key(tea.KeyEsc)) // back to the list
	m.Update(press('g'))
	for i := 0; i < 3; i++ { // Monday 7 December is the tenth day of the window
		m.Update(key(tea.KeyLeft))
	}
	s := Strip(viewGraph(m))
	if got := strings.Count(s, "✓ completed"); got != 5 {
		t.Errorf("the detail lists %d runs, want the five of the day:\n%s", got, s)
	}
	// a day of five runs sums five seconds in the duration chart.
	if !strings.Contains(s, "longest 5 s · average 5 s · 5 runs") {
		t.Errorf("the duration chart lacks the day's five runs:\n%s", s)
	}
}

// The agenda header names the viewer's zone: a pinned location by its name,
// the machine's local zone by the abbreviation of the clock's instant in it
// — never time.Local's unhelpful "Local".
func TestAgendaHead_labelsTheLocalZone(t *testing.T) {
	m := newAgendaTestModel(t)
	m.loc = time.Local
	zone, _ := m.now().In(time.Local).Zone()
	if zone == "" {
		t.Fatal("the machine's local zone has no abbreviation")
	}
	m.openAgenda()
	head := m.agendaHead(m.selectedDay())
	if strings.Contains(head, "Local") {
		t.Errorf("the agenda header names time.Local: %q", head)
	}
	if !strings.Contains(head, zone) {
		t.Errorf("the agenda header %q lacks the local zone %q", head, zone)
	}
}

// The agenda and the graph are siblings: a opens the agenda from the graph
// and g opens the graph from the agenda, while the view's own key or esc
// returns to the list.
func TestActivityKeys_switchBetweenAgendaAndGraph(t *testing.T) {
	m := newAgendaTestModel(t)
	m.Update(press('a'))
	if m.mode != modeAgenda {
		t.Fatalf("mode after a = %v, want agenda", m.mode)
	}
	m.Update(press('g'))
	if m.mode != modeGraph {
		t.Fatalf("g in the agenda = %v, want graph", m.mode)
	}
	m.Update(press('a'))
	if m.mode != modeAgenda {
		t.Fatalf("a in the graph = %v, want agenda", m.mode)
	}
	m.Update(press('a'))
	if m.mode != modeList {
		t.Fatalf("a in the agenda = %v, want list", m.mode)
	}
	m.Update(press('g'))
	if m.mode != modeGraph {
		t.Fatalf("mode after g = %v, want graph", m.mode)
	}
	m.Update(press('g'))
	if m.mode != modeList {
		t.Fatalf("g in the graph = %v, want list", m.mode)
	}
}

// A failed range read is reported once, however many key-driven reloads
// fail: each read replaces the previous range warnings instead of piling
// them up.
func TestActivity_rangeWarningIsNotDuplicated(t *testing.T) {
	a := wikiAutomation()
	m := activityFixtureModel(t, a, nil, nil, time.Date(2026, 12, 10, 10, 7, 0, 0, paris))
	m.act.(*fakeActions).runsBetweenErr = errors.New("cannot read the runs")
	m.Update(press('a'))
	m.Update(key(tea.KeyPgDown))
	m.Update(key(tea.KeyPgDown))
	if got := len(m.warningLines()); got != 1 {
		t.Errorf("warning lines = %d, want 1: %v", got, m.warningLines())
	}
	s := Strip(viewAgenda(m))
	if got := strings.Count(s, "cannot read the runs"); got != 1 {
		t.Errorf("the failed range read appears %d times in the view, want 1:\n%s", got, s)
	}
}

// The agenda's selected cell reverses its "+N" count as it reverses its
// glyphs; an unselected cell's "+N" stays plain dimmed.
func TestAgendaCell_selectedCapCountIsReversed(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	var runs []state.RunMeta
	for _, minute := range []int{0, 5, 10, 15, 20} {
		runs = append(runs, demoRun(a, time.Date(2026, 12, 7, 9, minute, 0, 0, paris), 1, state.StatusCompleted, 0, ""))
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.openAgenda()
	if got := viewAgenda(m); !strings.Contains(got, "\x1b[38;5;241m+1\x1b[0m") {
		t.Errorf("an unselected cell's +N is not dimmed: %q", got)
	}
	for i := 0; i < 3; i++ { // Monday 7 December is three columns left of Thursday
		m.Update(key(tea.KeyLeft))
	}
	if got := viewAgenda(m); !strings.Contains(got, "\x1b[7;38;5;241m+1\x1b[0m") {
		t.Errorf("the selected cell's +N is not reversed: %q", got)
	}
}

// A disabled automation's row is dimmed in both activity views, as in the
// list: its label keeps the subtle style and the cursor alone marks it.
func TestActivity_disabledRowIsDimmed(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	a := wikiAutomation()
	a.Enabled = false
	m := activityFixtureModel(t, a, nil, nil, time.Date(2026, 12, 10, 10, 7, 0, 0, paris))
	m.openAgenda()
	if line := rawLineContaining(viewAgenda(m), "09:00 wiki"); !strings.Contains(line, "\x1b[38;5;241m 09:00 wiki\x1b[0m") {
		t.Errorf("the agenda's disabled row is not dimmed: %q", line)
	}
	m.Update(key(tea.KeyEsc))
	m.Update(press('g'))
	if line := rawLineContaining(viewGraph(m), " wiki"); !strings.Contains(line, "\x1b[38;5;241m wiki\x1b[0m") {
		t.Errorf("the graph's disabled row is not dimmed: %q", line)
	}
}

// The agenda's detail panel names the selected cell — weekday, day number
// and slug — then lists its entries in order, with the same lines as the
// graph's detail panel; a cell without entries says so.
func TestAgendaDetail_panelRendersSelectedCellEntries(t *testing.T) {
	m, _, _ := multiEntryAgendaModel(t)
	s := Strip(viewAgenda(m))
	for _, want := range []string{
		"Mon 07 · nasj",
		"09:00 ⊘ missed",
		"10:00 ✓ completed · 5 s · 🟢 First done",
		"11:00 ✓ completed · 1 min · 🟡 Second partly done",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("agenda detail lacks %q:\n%s", want, s)
		}
	}
	if !strings.Contains(s, "Mon 07 · nasj\n09:00 ⊘ missed") {
		t.Errorf("the detail panel shows a cursor while the grid has focus:\n%s", s)
	}

	// An empty cell still names itself and says there is no execution.
	empty := newAgendaTestModel(t)
	empty.openAgenda()
	empty.Update(key(tea.KeyDown)) // inventory ran on Monday only; Thursday is empty
	s = Strip(viewAgenda(empty))
	for _, want := range []string{"Thu 10 · inventory", "no run that day"} {
		if !strings.Contains(s, want) {
			t.Errorf("empty agenda detail lacks %q:\n%s", want, s)
		}
	}
}

// tab focuses the detail panel when the selected cell has entries, and
// leaves the grid focused when it has none; the panel's footer is its own
// single compact line and the selected entry carries the cursor's mark.
func TestAgendaDetail_tabFocusesOnlyNonEmptyCell(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	m, _, _ := multiEntryAgendaModel(t)
	if m.agendaPanelFocus || m.agendaSel != 0 {
		t.Fatalf("default agenda focus: panel %v, entry %d", m.agendaPanelFocus, m.agendaSel)
	}
	m.Update(key(tea.KeyTab))
	if !m.agendaPanelFocus {
		t.Fatal("tab does not focus a non-empty cell's detail panel")
	}
	if !strings.Contains(viewAgenda(m), "\x1b[38;5;212m▌") {
		t.Errorf("the focused panel lacks the cursor's highlight: %q", viewAgenda(m))
	}
	s := Strip(viewAgenda(m))
	if !strings.Contains(s, "▌ 09:00 ⊘ missed") {
		t.Errorf("the first entry is not marked as selected:\n%s", s)
	}
	footer := Strip(m.footer())
	if !strings.Contains(footer, "↑↓ entry · enter report · tab grid · esc grid · q quit") {
		t.Errorf("panel footer = %q", footer)
	}
	for i, line := range strings.Split(footer, "\n") {
		if w := lipgloss.Width(line); w > 80 {
			t.Errorf("panel footer line %d is %d columns wide", i, w)
		}
	}

	empty := newAgendaTestModel(t)
	empty.openAgenda()
	empty.Update(key(tea.KeyDown)) // inventory's Thursday cell holds no entry
	empty.Update(key(tea.KeyTab))
	if empty.agendaPanelFocus || !strings.Contains(empty.status, "no run that day") {
		t.Errorf("tab on an empty cell: focus %v, status %q", empty.agendaPanelFocus, empty.status)
	}
}

// With the panel focused the arrows move through the selected cell's entries
// (clamped), enter opens the selected real run's report — not only the
// latest — and esc returns to the agenda with the panel focus and entry
// selection preserved; a derived mark says it has no report.
func TestAgendaDetail_panelKeysSelectAndOpenEntry(t *testing.T) {
	m, first, second := multiEntryAgendaModel(t)
	m.Update(key(tea.KeyTab))
	if !m.agendaPanelFocus || m.agendaSel != 0 {
		t.Fatalf("after tab: focus %v, entry %d", m.agendaPanelFocus, m.agendaSel)
	}
	m.Update(key(tea.KeyDown))
	if m.agendaSel != 1 {
		t.Fatalf("after down: entry %d, want 1", m.agendaSel)
	}
	s := Strip(viewAgenda(m))
	if !strings.Contains(s, "▌ 10:00 ✓ completed") || strings.Contains(s, "▌ 09:00 ⊘") {
		t.Errorf("the selection marker did not move to the second entry:\n%s", s)
	}
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyDown)) // clamped at the last entry
	if m.agendaSel != 2 {
		t.Errorf("after down past the end: entry %d, want 2", m.agendaSel)
	}
	m.Update(key(tea.KeyUp))
	if m.agendaSel != 1 {
		t.Fatalf("after up: entry %d, want 1", m.agendaSel)
	}
	m.Update(key(tea.KeyEnter))
	if m.mode != modeReport || m.reportFrom != modeAgenda {
		t.Fatalf("enter on the second entry: mode %v, from %v", m.mode, m.reportFrom)
	}
	if !strings.Contains(m.reportHead, first.ID) || strings.Contains(m.reportHead, second.ID) {
		t.Errorf("the report head %q is not the second entry's run %s", m.reportHead, first.ID)
	}
	if !strings.Contains(m.reportText, "🟢 First done") {
		t.Errorf("report text = %q, want the first run's report", m.reportText)
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeAgenda || !m.agendaPanelFocus || m.agendaSel != 1 {
		t.Errorf("report return: mode %v, panel focus %v, entry %d", m.mode, m.agendaPanelFocus, m.agendaSel)
	}
	if m.dayCursor != 0 || m.cursor != 0 {
		t.Errorf("report return moved the cursor: day %d, row %d", m.dayCursor, m.cursor)
	}
	if !strings.Contains(Strip(viewAgenda(m)), "▌ 10:00 ✓ completed") {
		t.Errorf("the selected entry is lost after the report returns:\n%s", Strip(viewAgenda(m)))
	}

	// The computed miss at 09:00 carries no run record and no report.
	m.Update(key(tea.KeyUp))
	if m.agendaSel != 0 {
		t.Fatalf("up to the computed miss: entry %d", m.agendaSel)
	}
	m.Update(key(tea.KeyEnter))
	if m.mode != modeAgenda || m.status != "this entry has no report" {
		t.Errorf("enter on a computed miss: mode %v, status %q", m.mode, m.status)
	}
}

// esc and tab return the panel's focus to the grid; on the grid a second esc
// returns to the list as before.
func TestAgendaDetail_escAndTabReturnToGrid(t *testing.T) {
	m, _, _ := multiEntryAgendaModel(t)
	m.Update(key(tea.KeyTab))
	if !m.agendaPanelFocus {
		t.Fatal("tab did not focus the panel")
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeAgenda || m.agendaPanelFocus {
		t.Errorf("esc from the panel: mode %v, focus %v", m.mode, m.agendaPanelFocus)
	}
	if !strings.Contains(Strip(m.footer()), "tab detail") {
		t.Errorf("the grid footer lacks the tab detail hint: %q", Strip(m.footer()))
	}
	m.Update(key(tea.KeyTab))
	m.Update(key(tea.KeyTab))
	if m.mode != modeAgenda || m.agendaPanelFocus {
		t.Errorf("tab from the panel: mode %v, focus %v", m.mode, m.agendaPanelFocus)
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeList {
		t.Errorf("second esc: mode %v, want list", m.mode)
	}
}

// The panel keeps the selected automation's actions — r launches it, e
// toggles it, h opens its history — and its view keys: a closes the agenda
// back to the list, g opens the graph.
func TestAgendaDetail_panelActionsAndViewKeys(t *testing.T) {
	m, _, _ := multiEntryAgendaModel(t)
	m.Update(key(tea.KeyTab))
	if !m.agendaPanelFocus {
		t.Fatal("tab did not focus the panel")
	}
	slug := m.selected().Slug
	_, cmd := m.Update(press('r'))
	if cmd == nil {
		t.Fatal("r from the panel dispatches no command")
	}
	m.Update(cmd())
	if ran := m.act.(*fakeActions).ran; len(ran) != 1 || ran[0] != slug {
		t.Errorf("r from the panel ran %v, want %s", ran, slug)
	}
	m.Update(press('e'))
	if _, ok := m.act.(*fakeActions).toggled[slug]; !ok {
		t.Errorf("e from the panel did not toggle %s", slug)
	}
	m.Update(press('h'))
	if m.mode != modeHistory || m.historyFrom != modeAgenda {
		t.Fatalf("h from the panel: mode %v, from %v", m.mode, m.historyFrom)
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeAgenda {
		t.Errorf("history return = %v, want agenda", m.mode)
	}
	m.Update(press('a'))
	if m.mode != modeList || m.agendaPanelFocus {
		t.Errorf("a from the panel: mode %v, focus %v", m.mode, m.agendaPanelFocus)
	}

	graph, _, _ := multiEntryAgendaModel(t)
	graph.Update(key(tea.KeyTab))
	graph.Update(press('g'))
	if graph.mode != modeGraph || graph.agendaPanelFocus {
		t.Errorf("g from the panel: mode %v, focus %v", graph.mode, graph.agendaPanelFocus)
	}
}

// Moving the grid's cursor to another cell resets the panel's entry
// selection to the first entry.
func TestAgendaDetail_gridMoveResetsEntrySelection(t *testing.T) {
	m, _, _ := multiEntryAgendaModel(t)
	m.Update(key(tea.KeyTab))
	m.Update(key(tea.KeyDown))
	if m.agendaSel != 1 {
		t.Fatalf("after down in the panel: entry %d, want 1", m.agendaSel)
	}
	m.Update(key(tea.KeyEsc))
	if m.agendaPanelFocus || m.agendaSel != 1 {
		t.Fatalf("esc back to the grid: focus %v, entry %d", m.agendaPanelFocus, m.agendaSel)
	}
	m.Update(key(tea.KeyRight))
	if m.dayCursor != 1 || m.agendaSel != 0 {
		t.Errorf("right from the grid: day %d, entry %d; want day 1 and entry 0", m.dayCursor, m.agendaSel)
	}
}

// A reload that lands while the report opened from the panel is on screen
// clamps the entry selection when the selected cell's entries shrank.
func TestAgendaDetail_agendaSelClampedAfterReloadInReport(t *testing.T) {
	m, _, _ := multiEntryAgendaModel(t)
	m.Update(key(tea.KeyTab))
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyDown))
	if m.agendaSel != 2 {
		t.Fatalf("panel selection = %d, want 2", m.agendaSel)
	}
	m.Update(key(tea.KeyEnter))
	if m.mode != modeReport || !m.agendaPanelFocus {
		t.Fatalf("enter from the panel: mode %v, focus %v", m.mode, m.agendaPanelFocus)
	}
	m.rangeRuns[m.selected().Slug] = nil // the cell now holds only its derived slot marks
	m.reload()
	if m.agendaSel != 0 {
		t.Errorf("agendaSel after a reload in the report = %d, want 0", m.agendaSel)
	}
	m.Update(key(tea.KeyEsc))
	if m.mode != modeAgenda || m.agendaSel != 0 {
		t.Errorf("report return: mode %v, entry %d", m.mode, m.agendaSel)
	}
}

// A day with more entries than the panel's lines ends with the count of the
// entries left out.
func TestAgendaDetail_truncatesWithOthersLine(t *testing.T) {
	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	var runs []state.RunMeta
	for _, minute := range []int{0, 5, 10, 15, 20} {
		runs = append(runs, demoRun(a, time.Date(2026, 12, 7, 9, minute, 0, 0, paris), 1, state.StatusCompleted, 0, ""))
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.openAgenda()
	m.width, m.height = 80, 24
	m.resize()
	for i := 0; i < 3; i++ { // Monday 7 December is three columns left of Thursday
		m.Update(key(tea.KeyLeft))
	}
	s := Strip(viewAgenda(m))
	if !strings.Contains(s, "Mon 07 · wiki") || !strings.Contains(s, "… 2 others") {
		t.Errorf("the detail panel does not truncate with the others count:\n%s", s)
	}
}

// A cell with more entries than the panel's lines scrolls its window to keep
// the selected entry visible while the panel has focus, the others line still
// counting every entry left out.
func TestAgendaDetail_scrollsToKeepSelectionVisible(t *testing.T) {
	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	var runs []state.RunMeta
	for _, minute := range []int{0, 5, 10, 15, 20} {
		runs = append(runs, demoRun(a, time.Date(2026, 12, 7, 9, minute, 0, 0, paris), 1, state.StatusCompleted, 0, ""))
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.openAgenda()
	// At 22 rows with the panel focused, the panel's budget is five lines:
	// its title, three entries and the others line.
	m.width, m.height = 80, 22
	m.resize()
	for i := 0; i < 3; i++ { // Monday 7 December is three columns left of Thursday
		m.Update(key(tea.KeyLeft))
	}
	m.Update(key(tea.KeyTab))
	if !m.agendaPanelFocus {
		t.Fatal("tab did not focus the panel")
	}
	s := Strip(viewAgenda(m))
	if !strings.Contains(s, "▌ 09:00 ✓ completed") || !strings.Contains(s, "… 2 others") {
		t.Fatalf("initial panel window lacks the selected first entry or the others count:\n%s", s)
	}
	// The panel shows three entries at this height: moving past them scrolls
	// the window so the selected entry stays in the list.
	for i := 0; i < 3; i++ {
		m.Update(key(tea.KeyDown))
	}
	if m.agendaSel != 3 {
		t.Fatalf("agendaSel = %d, want 3", m.agendaSel)
	}
	s = Strip(viewAgenda(m))
	if !strings.Contains(s, "▌ 09:15 ✓ completed") || !strings.Contains(s, "  09:05 ✓ completed") {
		t.Errorf("the window did not scroll to the selected entry:\n%s", s)
	}
	if strings.Contains(s, "09:00 ✓ completed") || !strings.Contains(s, "… 2 others") {
		t.Errorf("the scrolled-out entry still shows or the others count is off:\n%s", s)
	}
	// Down to the last entry scrolls once more and clamps there.
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyDown))
	if m.agendaSel != 4 {
		t.Fatalf("agendaSel = %d, want 4", m.agendaSel)
	}
	s = Strip(viewAgenda(m))
	if !strings.Contains(s, "▌ 09:20 ✓ completed") || strings.Contains(s, "09:00 ✓ completed") {
		t.Errorf("the window did not follow the last entry:\n%s", s)
	}
}

// rawLineContaining is the first raw line of view whose stripped text holds
// sub, "" when none does.
func rawLineContaining(view, sub string) string {
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(Strip(line), sub) {
			return line
		}
	}
	return ""
}
