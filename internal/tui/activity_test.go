package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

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
			demoRun(inventory, time.Date(2026, 12, 7, 11, 0, 0, 0, paris), 0, state.StatusMissed, 0, "manquée : 13 h de retard, délai 12 h"),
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
	m := newModelWith(items, state.RunMeta{}, TickInfo{}, false)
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
	for _, want := range []string{"Agenda — semaine 50", "lun. 07", "jeu. 10", "09:00 (j) status", "23:00 backup", "11:00 inventory", "slots dus", "manqué"} {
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
	// m opens the form and esc (formCancelMsg) returns to the agenda.
	m.Update(press('m'))
	if m.mode != modeForm {
		t.Fatalf("mode after m = %v", m.mode)
	}
	m.Update(formCancelMsg{})
	if m.mode != modeAgenda {
		t.Errorf("form return = %v, want agenda", m.mode)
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
	if !strings.Contains(m.status, "exécution en cours… — attendez la fin") {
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
	if m.mode != modeAgenda || !strings.Contains(m.status, "aucune exécution ce jour") {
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
