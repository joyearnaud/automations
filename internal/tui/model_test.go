package tui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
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

var paris, _ = time.LoadLocation("Europe/Paris")

// key builds the message of a special key: arrows, enter, escape, ctrl+c.
func key(t tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: t} }

// press builds the message of one typed key (called press because rune
// would shadow the predeclared type).
func press(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

// fakeActions records what the model asks; tests pre-load what it returns.
type fakeActions struct {
	itemsCalls     int // how many times Items was read: one per reload
	ran            []string
	runHook        func(ctx context.Context, slug string) (state.RunMeta, error) // replaces RunNow when set
	runErr         error
	toggled        map[string]bool
	setEnabledErr  error
	reports        map[string]string
	reportErr      error // what Report returns instead, to stand for an unreadable report
	journals       map[string]string
	journalErr     error // what Journal returns instead, to stand for an unreadable journal
	runs           map[string][]state.RunMeta
	runsBetweenErr error // what RunsBetween returns instead, to stand for an unreadable range
	warning        string
	items          []registry.Automation
	next           map[string]time.Time
	tick           state.TickState
	tickErr        error
	saved          []registry.Automation
	saveErr        error
	deleted        []string
	deleteErr      error
	deletedState   []string
}

// items is what a reload reads back; nil means twoAutomations(), so that a
// bare fake keeps the model's rows.
func (f *fakeActions) Items() ([]registry.Automation, error) {
	f.itemsCalls++
	if f.items == nil {
		return twoAutomations(), nil
	}
	return f.items, nil
}

func (f *fakeActions) RunNow(ctx context.Context, slug string) (state.RunMeta, error) {
	if f.runHook != nil {
		return f.runHook(ctx, slug)
	}
	f.ran = append(f.ran, slug)
	if f.runErr != nil {
		return state.RunMeta{}, f.runErr
	}
	m := state.RunMeta{Slug: slug, Status: state.StatusCompleted, ID: "20261203T090005"}
	// Like a real run, the result is what Runs returns first afterwards.
	if f.runs == nil {
		f.runs = map[string][]state.RunMeta{}
	}
	f.runs[slug] = append([]state.RunMeta{m}, f.runs[slug]...)
	return m, nil
}

func (f *fakeActions) SetEnabled(slug string, en bool) error {
	if f.setEnabledErr != nil {
		return f.setEnabledErr
	}
	if f.toggled == nil {
		f.toggled = map[string]bool{}
	}
	f.toggled[slug] = en
	return nil
}

func (f *fakeActions) Runs(slug string) ([]state.RunMeta, error) { return f.runs[slug], nil }

// RunsBetween filters runs, kept newest first as Runs stores them, on
// StartedAt in [from, to] (inclusive).
func (f *fakeActions) RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error) {
	if f.runsBetweenErr != nil {
		return nil, f.runsBetweenErr
	}
	var got []state.RunMeta
	for _, r := range f.runs[slug] {
		if !r.StartedAt.Before(from) && !r.StartedAt.After(to) {
			got = append(got, r)
		}
	}
	return got, nil
}

func (f *fakeActions) Report(slug, id string) (string, error) {
	if f.reportErr != nil {
		return "", f.reportErr
	}
	r, ok := f.reports[slug+"/"+id]
	if !ok {
		return "", fs.ErrNotExist
	}
	return r, nil
}

func (f *fakeActions) Journal(slug, id string) (string, error) {
	if f.journalErr != nil {
		return "", f.journalErr
	}
	r, ok := f.journals[slug+"/"+id]
	if !ok {
		return "", fs.ErrNotExist
	}
	return r, nil
}

func (f *fakeActions) NextAt(slug string) (time.Time, error) { return f.next[slug], nil }

func (f *fakeActions) TickState() (state.TickState, error) { return f.tick, f.tickErr }

func (f *fakeActions) Save(a registry.Automation) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = append(f.saved, a)
	return nil
}

func (f *fakeActions) Delete(slug string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deleted = append(f.deleted, slug)
	return nil
}

func (f *fakeActions) DeleteState(slug string) error {
	f.deletedState = append(f.deletedState, slug)
	return nil
}

func (f *fakeActions) RenameState(string, string) error { return nil }

func (f *fakeActions) Warning() string { return f.warning }

func twoAutomations() []registry.Automation {
	return []registry.Automation{
		{Slug: "inventory", Name: "Weekly inventory", Enabled: true, Agent: "pi", Model: "zai/glm-5.3-flash", Schedule: "weekdays 09:00", Timezone: "Europe/Paris", GraceMinutes: 720, TimeoutMinutes: 60, PrecheckTimeoutSeconds: 60, Prompt: "p"},
		{Slug: "backup", Name: "Nightly document backup", Enabled: true, Agent: "pi", Schedule: "daily 09:00", Timezone: "Europe/Paris", GraceMinutes: 720, TimeoutMinutes: 60, PrecheckTimeoutSeconds: 60, Prompt: "p"},
	}
}

// backupRun is a completed manual run of backup that lasted 4 minutes.
func backupRun() state.RunMeta {
	return state.RunMeta{
		Slug: "backup", Name: "Nightly document backup", Agent: "pi", Trigger: state.TriggerManual,
		StartedAt: time.Date(2026, 12, 3, 9, 0, 5, 0, paris), FinishedAt: time.Date(2026, 12, 3, 9, 4, 5, 0, paris),
		DurationSeconds: 4 * 60, Status: state.StatusCompleted, ID: "20261203T090005",
	}
}

// backupRuns returns the first n runs of backup, newest first: backupRun, a
// missed scheduled slot and a failed scheduled run.
func backupRuns(n int) []state.RunMeta {
	all := []state.RunMeta{
		backupRun(),
		{Slug: "backup", Trigger: state.TriggerSchedule, StartedAt: time.Date(2026, 12, 2, 9, 0, 0, 0, paris), FinishedAt: time.Date(2026, 12, 2, 9, 0, 0, 0, paris), Status: state.StatusMissed, Error: "missed: 3 h late, window 12 h", ID: "20261202T090000"},
		{Slug: "backup", Trigger: state.TriggerSchedule, StartedAt: time.Date(2026, 12, 1, 9, 0, 5, 0, paris), FinishedAt: time.Date(2026, 12, 1, 9, 7, 5, 0, paris), DurationSeconds: 7 * 60, Status: state.StatusFailed, Error: "exit code 3", ID: "20261201T090005"},
	}
	return all[:n]
}

// latest marks m as the latest run already known, under its own slug.
func latest(m state.RunMeta) state.RunMeta { return m }

// latestOf is latest with the slug set.
func latestOf(slug string, m state.RunMeta) state.RunMeta {
	m.Slug = slug
	return m
}

// none is no latest run.
func none() state.RunMeta { return state.RunMeta{} }

func tickFresh() TickInfo { return TickInfo{LastTickAt: time.Now()} }

func tickStale(d time.Duration) TickInfo { return TickInfo{LastTickAt: time.Now().Add(-d)} }

func tickMissing() TickInfo { return TickInfo{Err: fs.ErrNotExist} }

func TestModel_rendersListAndDetail(t *testing.T) {
	m := newModelWith(twoAutomations(), latest(backupRun()), tickFresh(), false, i18n.English)
	v := m.View()
	for _, want := range []string{"Automations", "Weekly inventory", "Nightly document backup", "agent pi · weekdays 09:00 · Europe/Paris", "next:", "✓"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
	// One line per automation: the cursor's column, the name, the agent, the
	// time, the glyph of the latest run; the other row's schedule is not
	// spelled out in the list.
	if row := rowLine(v, "Nightly document backup"); !regexp.MustCompile(`^\s*(▌ )?Nightly document backup\s+pi\s+09:00\s+✓`).MatchString(Strip(row)) {
		t.Errorf("row is not one line with its agent, time and glyph:\n%s", row)
	}
}

// TestModel_locDefaultsToLocal: the model renders in the machine's timezone
// by default, and a pinned location changes nothing yet: the agenda and the
// graph will read it, the current views must not.
func TestModel_locDefaultsToLocal(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	if m.loc != time.Local {
		t.Errorf("loc = %v, want time.Local", m.loc)
	}
	fixed := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	local := newModelWith(twoAutomations(), none(), TickInfo{LastTickAt: fixed.Add(-time.Minute)}, false, i18n.English)
	local.now = func() time.Time { return fixed }
	pinned := newModelWith(twoAutomations(), none(), TickInfo{LastTickAt: fixed.Add(-time.Minute)}, false, i18n.English)
	pinned.now = local.now
	pinned.loc = paris
	if Strip(local.View()) != Strip(pinned.View()) {
		t.Error("a pinned location changed the rendered views")
	}
}

// TestFakeActions_runsBetween: the fake filters its runs on the window and
// keeps the newest-first order of Runs.
func TestFakeActions_runsBetween(t *testing.T) {
	f := &fakeActions{runs: map[string][]state.RunMeta{
		"demo": {
			{ID: "20261203T090005", StartedAt: time.Date(2026, 12, 3, 9, 0, 5, 0, paris)},
			{ID: "20261202T120000", StartedAt: time.Date(2026, 12, 2, 12, 0, 0, 0, paris)},
			{ID: "20261201T090005", StartedAt: time.Date(2026, 12, 1, 9, 0, 5, 0, paris)},
		},
	}}
	runs, err := f.RunsBetween("demo", time.Date(2026, 12, 2, 0, 0, 0, 0, paris), time.Date(2026, 12, 4, 0, 0, 0, 0, paris))
	if err != nil || len(runs) != 2 || runs[0].ID != "20261203T090005" || runs[1].ID != "20261202T120000" {
		t.Errorf("RunsBetween = %v, %v; want the runs inside the window, newest first", runs, err)
	}
	bounds := time.Date(2026, 12, 1, 9, 0, 5, 0, paris)
	if runs, err = f.RunsBetween("demo", bounds, bounds); err != nil || len(runs) != 1 || runs[0].ID != "20261201T090005" {
		t.Errorf("bounds are inclusive: %v, %v", runs, err)
	}
}

func TestModel_rowsAreOneLineWithAScheduleColumn(t *testing.T) {
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	for _, tc := range []struct{ schedule, column string }{
		{"weekdays 09:00", "09:00 (d)"}, {"daily 09:00", "09:00"}, {"weekly sun 09:00", "09:00"},
		{"hourly", "hourly"}, {"cron 0 9 * * 1-5", "cron"},
	} {
		if got := m.scheduleColumn(registry.Automation{Schedule: tc.schedule}); got != tc.column {
			t.Errorf("%s: column = %q, want %q", tc.schedule, got, tc.column)
		}
	}
	m = newModelWith([]registry.Automation{
		{Slug: "cron", Name: "Cron job", Enabled: true, Agent: "command", Schedule: "cron 0 9 * * 1-5", Timezone: "Europe/Paris"},
		{Slug: "hebdo", Name: "Weekly job", Enabled: true, Agent: "pi", Schedule: "weekly sun 09:00"},
		{Slug: "horaire", Name: "Hourly job", Enabled: false, Agent: "pi", Schedule: "hourly"},
		{Slug: "inventory", Name: "Weekly inventory", Enabled: true, Agent: "pi", Schedule: "weekdays 09:00"},
	}, none(), tickFresh(), false, i18n.English)
	v := m.View()
	// The cursor's column, the name, the agent, the schedule column, the
	// glyph; the disabled row is the third one.
	for _, tc := range []struct{ name, row string }{
		{"Cron job", `^\s*(▌ )?Cron job\s+command\s+cron\s+∅`},
		{"Weekly job", `^\s*(▌ )?Weekly job\s+pi\s+09:00\s+∅`},
		{"Hourly job", `^\s*(▌ )?Hourly job\s+pi\s+hourly\s+∅`},
		{"Weekly inventory", `^\s*(▌ )?Weekly inventory\s+pi\s+09:00 \(d\)\s+∅`},
	} {
		if row := rowLine(v, tc.name); !regexp.MustCompile(tc.row).MatchString(Strip(row)) {
			t.Errorf("no row matching %q:\n%s", tc.row, row)
		}
	}
	if strings.Contains(Strip(v), "●") || strings.Contains(Strip(v), "○") {
		t.Errorf("a row carries a bullet:\n%s", v)
	}
}

func TestModel_selectionAndKeys(t *testing.T) {
	act := &fakeActions{}
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = act // newModelWith loads no Actions; the tests set one
	m.Update(key(tea.KeyDown))
	if m.selected().Slug != "backup" {
		t.Errorf("after Down selected = %s", m.selected().Slug)
	}
	m.Update(key(tea.KeyUp))
	if m.selected().Slug != "inventory" {
		t.Errorf("after Up selected = %s", m.selected().Slug)
	}
	// RunNow never blocks Update: it is a command, which the runtime runs.
	_, cmd := m.Update(press('r'))
	if cmd == nil {
		t.Fatal("r dispatches no command")
	}
	m.Update(cmd())
	if len(act.ran) != 1 || act.ran[0] != "inventory" {
		t.Errorf("r ran %v", act.ran)
	}
	m.Update(press('e'))
	if en, ok := act.toggled["inventory"]; !ok || en {
		t.Errorf("e toggled %v", act.toggled)
	}
}

func TestModel_reportAndHistoryViews(t *testing.T) {
	act := &fakeActions{reports: map[string]string{"backup/20261203T090005": "🟢 Backup — today, 9 h\nFolders: 18/18 copied"}, runs: map[string][]state.RunMeta{"backup": backupRuns(3)}}
	m := newModelWith(twoAutomations(), latestOf("backup", act.runs["backup"][0]), tickFresh(), false, i18n.English) // second automation selected
	m.act = act
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	if v := m.View(); !strings.Contains(v, "18/18 copied") {
		t.Errorf("report view:\n%s", v)
	}
	m.Update(key(tea.KeyEscape))
	if strings.Contains(m.View(), "18/18 copied") && !strings.Contains(m.View(), "Automations") {
		t.Error("escape did not return to the list")
	}
	m.Update(press('h'))
	if v := m.View(); !strings.Contains(v, "20261203T090005") || strings.Contains(v, "Automations ─") {
		t.Errorf("history view:\n%s", v)
	}
}

func TestModel_historyWalksAndOpensTheChosenRun(t *testing.T) {
	act := &fakeActions{reports: map[string]string{"backup/20261201T090005": "partial\n"}, runs: map[string][]state.RunMeta{"backup": backupRuns(3)}}
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown))
	m.Update(press('h'))
	if v := m.View(); !strings.Contains(v, "20261202T090000") || !strings.Contains(v, "✗ failed") || !strings.Contains(v, "⊘ missed") || !strings.Contains(v, "scheduled") || !strings.Contains(v, "7 min") {
		t.Errorf("history view:\n%s", v)
	}
	// The newest run is selected first; ↓ moves to the missed one, which
	// has no report to open: enter says so instead of failing.
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	if v := m.View(); !strings.Contains(v, "Missed run") || strings.Contains(v, "partial") {
		t.Errorf("missed run report view:\n%s", v)
	}
	m.Update(key(tea.KeyEscape))
	if !strings.Contains(m.View(), "History") {
		t.Error("escape left the history instead of returning to it")
	}
	// The report of the chosen run, then escape twice: history, list.
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	if v := m.View(); !strings.Contains(v, "partial") || !strings.Contains(v, "20261201T090005") {
		t.Errorf("chosen run report view:\n%s", v)
	}
	m.Update(key(tea.KeyEscape))
	m.Update(key(tea.KeyEscape))
	if !strings.Contains(m.View(), "Automations ─") {
		t.Error("escape did not return to the list")
	}
}

func TestModel_stoppedClockWarning(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickStale(10*time.Minute), true, i18n.English)
	if !strings.Contains(m.View(), "clock stopped?") {
		t.Error("no warning with a stale tick and the plist installed")
	}
	m = newModelWith(twoAutomations(), none(), tickStale(10*time.Minute), false, i18n.English)
	if strings.Contains(m.View(), "clock stopped?") {
		t.Error("warning shown without the plist")
	}
}

func TestModel_clockBanner(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), true, i18n.English)
	m.now = func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, paris) }
	m.tick = TickInfo{LastTickAt: m.now().Add(-3 * time.Minute)}
	if strings.Contains(m.View(), "clock stopped?") {
		t.Error("warning at exactly 3 minutes: only older ticks count")
	}
	m.tick = TickInfo{LastTickAt: m.now().Add(-95 * time.Minute)}
	if v := m.View(); !strings.Contains(v, "clock stopped? — last tick: 1 h 35 min ago") {
		t.Errorf("stale banner:\n%s", v)
	}
	m.tick = tickMissing()
	if v := m.View(); !strings.Contains(v, "clock stopped? — no tick yet") {
		t.Errorf("missing tick.state banner:\n%s", v)
	}
	m.tick = TickInfo{Err: errors.New("tick.state corrupted")}
	if v := m.View(); !strings.Contains(m.View(), "tick.state corrupted") {
		t.Errorf("unreadable tick.state banner:\n%s", v)
	}
}

func TestModel_brokenFileShowsWarning(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = &fakeActions{warning: "broken.toml: invalid file"}
	if !strings.Contains(m.View(), "broken.toml") {
		t.Error("registry warning not shown")
	}
}

func TestModel_quit(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	_, cmd := m.Update(key(tea.KeyCtrlC))
	if cmd == nil {
		t.Error("ctrl-c does not quit")
	}
	_, cmd = m.Update(press('q'))
	if cmd == nil {
		t.Error("q does not quit")
	}
}

func TestModel_runNowStatus(t *testing.T) {
	act := &fakeActions{items: twoAutomations()}
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = act
	_, cmd := m.Update(press('r'))
	if v := m.View(); !strings.Contains(v, "run in progress…") {
		t.Errorf("no in-flight status line:\n%s", v)
	}
	if _, again := m.Update(press('r')); again != nil {
		t.Error("r is not ignored while a run is in flight")
	}
	m.Update(cmd())
	if len(act.ran) != 1 || act.ran[0] != "inventory" {
		t.Errorf("ran %v", act.ran)
	}
	v := m.View()
	if !strings.Contains(v, "✓ ran in") || strings.Contains(v, "run in progress…") {
		t.Errorf("status after a completed run:\n%s", v)
	}
	// The reloaded detail shows the new latest run of the selected row.
	if m.latest["inventory"].ID != "20261203T090005" {
		t.Errorf("latest not reloaded: %+v", m.latest)
	}
	if _, again := m.Update(press('r')); again == nil {
		t.Error("r stays ignored after the run ended")
	}

	m.Update(runDoneMsg{meta: state.RunMeta{Slug: "inventory", Status: state.StatusFailed, ExitCode: 3, Error: "exit code 3", DurationSeconds: 30}})
	if v := m.View(); !strings.Contains(v, "✗ failed: exit code 3") {
		t.Errorf("status after a failed run:\n%s", v)
	}
	m.Update(runDoneMsg{meta: state.RunMeta{Slug: "inventory", Status: state.StatusTimeout, Error: "cap of 60 min reached"}})
	if v := m.View(); !strings.Contains(v, "⏱ timed out: cap of 60 min reached") {
		t.Errorf("status after a timed-out run:\n%s", v)
	}
	// A refusal: no run was claimed, nothing changed on disk.
	m.Update(runDoneMsg{err: errors.New("run of \"inventory\" already in progress")})
	if v := m.View(); !strings.Contains(v, "✗ failed: run of \"inventory\" already in progress") {
		t.Errorf("status after a refused run:\n%s", v)
	}
}

func TestModel_toggleReloadsAndReportsErrors(t *testing.T) {
	items := twoAutomations()
	act := &fakeActions{items: items}
	m := newModelWith(items, none(), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(press('e'))
	if v := m.View(); !strings.Contains(v, "Weekly inventory disabled") {
		t.Errorf("status after disabling:\n%s", v)
	}
	if len(m.items) != 2 || m.cursor != 0 {
		t.Errorf("reload: %d items, cursor %d", len(m.items), m.cursor)
	}
	act.setEnabledErr = errors.New("state of \"inventory\" corrupted")
	_, cmd := m.Update(press('e'))
	if cmd == nil {
		t.Fatal("a failed toggle reports nothing")
	}
	m.Update(cmd())
	if v := m.View(); !strings.Contains(v, "✗ state of \"inventory\" corrupted") {
		t.Errorf("status after a failed toggle:\n%s", v)
	}
}

func TestModel_showsNextSlot(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, paris)
	m.now = func() time.Time { return now }
	m.next["backup"] = now.Add(20 * time.Hour)
	m.Update(key(tea.KeyDown))
	if v := m.View(); !strings.Contains(v, "next: tomorrow 08:00") {
		t.Errorf("next slot:\n%s", v)
	}
	m.next["backup"] = now.Add(-2 * time.Hour)
	if v := m.View(); !strings.Contains(v, "next: today 10:00 (late)") {
		t.Errorf("overdue slot:\n%s", v)
	}
	// Another day, in the past: the date, still flagged.
	m.next["backup"] = now.AddDate(0, 0, -2)
	if v := m.View(); !strings.Contains(v, "next: Tue 12/01 12:00 (late)") {
		t.Errorf("overdue slot of another day:\n%s", v)
	}
	m.next["backup"] = now.AddDate(0, 0, 5)
	if v := m.View(); !strings.Contains(v, "next: Tue 12/08 12:00") || strings.Contains(v, "(late)") {
		t.Errorf("later slot:\n%s", v)
	}
}

func TestModel_emptyListIgnoresActions(t *testing.T) {
	act := &fakeActions{}
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.act = act
	if m.selected().Slug != "" {
		t.Errorf("selected without items = %+v", m.selected())
	}
	for _, msg := range []tea.Msg{key(tea.KeyDown), key(tea.KeyEnter), press('r'), press('e'), press('h')} {
		if _, cmd := m.Update(msg); cmd != nil {
			t.Errorf("%v dispatched a command without automations", msg)
		}
	}
	if len(act.ran) != 0 || len(act.toggled) != 0 {
		t.Errorf("actions without automations: ran %v, toggled %v", act.ran, act.toggled)
	}
	if v := m.View(); !strings.Contains(v, "no automations") {
		t.Errorf("empty view:\n%s", v)
	}
}

func TestModel_reportWrapsAtTheViewportWidth(t *testing.T) {
	long := strings.Repeat("all is well ", 35) // one 420-column line
	act := &fakeActions{reports: map[string]string{"backup/20261203T090005": long}}
	m := newModelWith(twoAutomations(), latest(backupRun()), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown)) // backup is selected second; enter opens its latest run's report
	m.Update(key(tea.KeyEnter))
	if m.report.TotalLineCount() < 2 {
		t.Errorf("long line not wrapped: %d lines", m.report.TotalLineCount())
	}
	check := func(what string) {
		for i, line := range strings.Split(m.report.View(), "\n") {
			if lipgloss.Width(line) > m.report.Width {
				t.Errorf("%s: line %d is %d columns wide, viewport %d", what, i, lipgloss.Width(line), m.report.Width)
			}
		}
		if joined := strings.Join(strings.Fields(m.report.View()), " "); !strings.Contains(joined, "all is well all is well") {
			t.Errorf("%s: wrapped text lost its content:\n%s", what, m.report.View())
		}
	}
	check("default width")
	wide := m.report.TotalLineCount()
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 12})
	if m.report.Width != 58 || m.report.TotalLineCount() <= wide {
		t.Errorf("not re-wrapped after a resize: width %d, %d lines for %d at the wide width", m.report.Width, m.report.TotalLineCount(), wide)
	}
	check("after a resize")
}

func TestModel_detailShowsLatestReport(t *testing.T) {
	report := "🟢 Backup — today, 9 h\nFolders: 18/18 copied\n" + strings.Repeat("lorem\n", 60)
	act := &fakeActions{reports: map[string]string{"backup/20261203T090005": report}}
	m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.act = act
	// The selected row (inventory) never ran: no report block.
	if strings.Contains(m.View(), "lorem") {
		t.Error("a report shows under an automation that never ran")
	}
	m.Update(key(tea.KeyDown))
	v := m.View()
	if !strings.Contains(v, "18/18 copied") || !strings.Contains(v, "Automations ─") {
		t.Errorf("the latest report is not in the detail pane before enter:\n%s", v)
	}
	if visible := m.detail.VisibleLineCount(); visible == 0 || visible >= m.detail.TotalLineCount() {
		t.Errorf("detail report shows %d of %d lines, want a scrollable window", visible, m.detail.TotalLineCount())
	}
	// The list keeps the arrows; the report scrolls with pgup/pgdn, or with
	// the arrows once tab gave it the focus.
	if m.detail.YOffset != 0 {
		t.Errorf("report does not start at the top")
	}
	m.Update(key(tea.KeyPgDown))
	if m.detail.YOffset == 0 || m.cursor != 1 {
		t.Errorf("pgdn: offset %d, cursor %d", m.detail.YOffset, m.cursor)
	}
	m.Update(key(tea.KeyPgUp))
	if m.detail.YOffset != 0 {
		t.Errorf("pgup: offset %d", m.detail.YOffset)
	}
	m.Update(key(tea.KeyTab))
	if !m.focusDetail || !strings.Contains(m.View(), "↑↓ scroll") {
		t.Errorf("tab does not give the report the focus:\n%s", m.View())
	}
	m.Update(key(tea.KeyDown))
	if m.detail.YOffset != 1 || m.cursor != 1 {
		t.Errorf("↓ with the report focused: offset %d, cursor %d", m.detail.YOffset, m.cursor)
	}
	m.Update(key(tea.KeyEscape))
	if m.focusDetail || m.mode != modeList {
		t.Errorf("esc: focus %v, mode %v", m.focusDetail, m.mode)
	}
	// Moving to a row without a run drops the report; coming back restores it from the top.
	m.Update(key(tea.KeyUp))
	if strings.Contains(m.View(), "18/18 copied") {
		t.Error("the previous row's report stays under another automation")
	}
	m.Update(key(tea.KeyDown))
	if !strings.Contains(m.View(), "18/18 copied") || m.detail.YOffset != 0 {
		t.Error("the report does not come back from the top")
	}
}

func TestModel_newEditDelete(t *testing.T) {
	act := &fakeActions{}
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(press('n'))
	if m.mode != modeForm || !strings.Contains(Strip(m.View()), "name") {
		t.Errorf("n does not open the creation form: mode %v\n%s", m.mode, Strip(m.View()))
	}
	f := newForm(registry.Automation{}, true, []string{"backup", "inventory"}, i18n.English)
	setField(t, f, fieldName, "Test")
	setField(t, f, fieldFolder, "/tmp")
	setField(t, f, fieldPrompt, "x")
	setField(t, f, fieldFrequency, freqHourly)
	a, _ := f.value()
	m.Update(formSubmitMsg{a: a})
	if len(act.saved) != 1 || act.saved[0].Slug != "test" {
		t.Errorf("saved = %+v", act.saved)
	}
	m.Update(press('m')) // edit the selected row
	if !strings.Contains(m.View(), fieldPrompt) {
		t.Error("enter does not open the edit form")
	}
	_, cmd := m.Update(key(tea.KeyEscape))
	m.Update(cmd()) // esc comes back as formCancelMsg, which returns to the list
	if m.mode != modeList {
		t.Fatalf("esc leaves the model in mode %v", m.mode)
	}
	m.Update(key(tea.KeyDown))
	m.Update(press('d'))
	if !strings.Contains(m.View(), `Delete "Nightly document backup"?`) {
		t.Errorf("confirm view:\n%s", m.View())
	}
	m.Update(press('n'))
	if strings.Contains(m.View(), `Delete "`) {
		t.Error("n does not cancel the deletion")
	}
	m.Update(press('d'))
	m.Update(press('y'))
	if len(act.deleted) != 1 || act.deleted[0] != "backup" || len(act.deletedState) != 1 {
		t.Errorf("deleted = %v state = %v", act.deleted, act.deletedState)
	}
	if v := m.View(); m.mode != modeList || !strings.Contains(v, "Nightly document backup deleted") {
		t.Errorf("after the deletion: mode %v, view:\n%s", m.mode, v)
	}
	// A refused deletion is reported and deletes no state.
	act.deleteErr = errors.New("cannot delete \"backup\"")
	m.Update(press('d'))
	_, cmd = m.Update(press('y'))
	m.Update(cmd())
	if len(act.deletedState) != 1 || !strings.Contains(m.View(), "✗ cannot delete \"backup\"") {
		t.Errorf("refused deletion: state %v, view:\n%s", act.deletedState, m.View())
	}
}

func TestModel_formRoundTrip(t *testing.T) {
	// The edit form shows the selected automation, and a form that cannot be
	// saved stays open with the error (twoAutomations lists no folder).
	act := &fakeActions{}
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown))
	m.Update(press('m'))
	if v := m.View(); !strings.Contains(v, "Nightly document backup") || !strings.Contains(v, "09:00") || !strings.Contains(v, "ctrl+s") {
		t.Errorf("edit form of backup:\n%s", v)
	}
	setField(t, m.form, fieldFolder, "/tmp")
	act.saveErr = errors.New("cannot write \"backup.toml\"")
	_, cmd := m.Update(key(tea.KeyCtrlS))
	if cmd == nil {
		t.Fatal("ctrl+s on a valid form dispatches no submit")
	}
	m.Update(cmd())
	if m.mode != modeForm || !strings.Contains(m.View(), "✗ cannot write \"backup.toml\"") {
		t.Errorf("a failed save leaves the form: mode %v, view:\n%s", m.mode, m.View())
	}
	// ctrl+s on a form that does not validate says so and dispatches nothing.
	m.Update(key(tea.KeyCtrlA))
	for range len("Nightly document backup") {
		m.Update(key(tea.KeyDelete))
	}
	if _, cmd := m.Update(key(tea.KeyCtrlS)); cmd != nil || !strings.Contains(m.View(), "name: the name is required") {
		t.Errorf("empty name: cmd %v, view:\n%s", cmd, m.View())
	}
	// An empty list offers nothing to edit or delete, but n still creates.
	m = newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(press('m'))
	m.Update(press('d'))
	if m.mode != modeList {
		t.Errorf("edit or delete without automations: mode %v", m.mode)
	}
	m.Update(press('n'))
	if m.mode != modeForm || !strings.Contains(m.View(), "New automation") {
		t.Errorf("n on an empty list: mode %v", m.mode)
	}
}

func TestModel_quitRefusedWhileRunning(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = &fakeActions{}
	_, cmd := m.Update(press('r'))
	if _, quit := m.Update(press('q')); quit != nil {
		t.Error("q quits while a run is in flight")
	}
	if v := m.View(); !strings.Contains(v, "run in progress… — wait for its end (ctrl-c to abandon)") {
		t.Errorf("q while running does not explain:\n%s", v)
	}
	if _, quit := m.Update(key(tea.KeyCtrlC)); quit == nil {
		t.Error("ctrl-c must stay the way out")
	}
	m.Update(cmd())
	if _, quit := m.Update(press('q')); quit == nil {
		t.Error("q does not quit once the run ended")
	}
}

// esc then ctrl+s (or the reverse) answer with a command each, and bubbletea
// runs both concurrently: whatever order the two messages arrive in, the
// form closes once and the automation is saved once or not at all, and the
// model never dereferences a closed form.
func TestModel_cancelAndSubmitRaceIsHarmless(t *testing.T) {
	for _, submitFirst := range []bool{false, true} {
		act := &fakeActions{}
		m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
		m.act = act
		m.Update(press('n'))
		setField(t, m.form, fieldName, "Test")
		setField(t, m.form, fieldFolder, "/tmp")
		setField(t, m.form, fieldPrompt, "x")
		_, cancel := m.Update(key(tea.KeyEscape))
		_, submit := m.Update(key(tea.KeyCtrlS))
		if cancel == nil || submit == nil {
			t.Fatalf("submit first %v: esc and ctrl+s must both answer (%v, %v)", submitFirst, cancel, submit)
		}
		first, second := cancel(), submit()
		if submitFirst {
			first, second = second, first
		}
		m.Update(first)
		m.Update(second)
		if m.mode != modeList || m.form != nil {
			t.Errorf("submit first %v: mode %v, form %v; want the list without a form", submitFirst, m.mode, m.form)
		}
		want := "not saved"
		if submitFirst {
			want = "saved once"
		}
		if (len(act.saved) == 1) != submitFirst {
			t.Errorf("submit first %v: saved %+v, want %s", submitFirst, act.saved, want)
		}
		if strings.Contains(m.View(), "Test created") != submitFirst {
			t.Errorf("submit first %v: status line:\n%s", submitFirst, m.View())
		}
	}
}

// The interface re-reads everything every minute: Init arms the first
// reload and each reload message re-arms the next, so a clock that ticks
// again clears the banner without a key being pressed.
func TestModel_reloadsEveryMinute(t *testing.T) {
	act := &fakeActions{}
	m := newModelWith(twoAutomations(), none(), tickStale(10*time.Minute), true, i18n.English)
	m.act = act
	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init arms no reload")
	}
	if !strings.Contains(m.View(), "clock stopped?") {
		t.Fatal("the banner must show before the reload")
	}
	act.tick = state.TickState{LastTickAt: time.Now()}
	_, cmd := m.Update(reloadMsg(time.Now()))
	if act.itemsCalls != 1 {
		t.Errorf("a reload message read Items %d times, want 1", act.itemsCalls)
	}
	if cmd == nil {
		t.Error("the reload does not re-arm itself")
	}
	if strings.Contains(m.View(), "clock stopped?") {
		t.Error("the banner stays after the reload read a fresh tick")
	}
}

// Every key is visible at 80 columns: the list, the agenda, the graph and
// the form show their hints on three lines rather than ending in an
// ellipsis, the other views on one.
func TestModel_helpShowsEveryKeyAt80Columns(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, tc := range []struct {
		mode  viewMode
		lines int
		hints []string
	}{
		{modeList, 3, []string{"↑ up", "↓ down", "tab scroll", "enter report", "h history", "a agenda", "g graph", "r run", "e toggle", "n new", "m edit", "d delete", "q quit"}},
		{modeAgenda, 3, []string{"↑ up", "↓ down", "← prev day", "→ next day", "t today", "pgup prev week", "pgdown next week", "enter report", "h history", "r run", "e toggle", "m edit", "d delete", "esc back", "q quit", "tab detail"}},
		{modeGraph, 3, []string{"↑ up", "↓ down", "← prev day", "→ next day", "t today", "pgup prev window", "pgdown next window", "enter report", "h history", "r run", "e toggle", "m edit", "d delete", "esc back", "q quit"}},
		{modeHistory, 1, []string{"↑ up", "↓ down", "enter report", "esc back"}},
		{modeReport, 1, []string{"↑ up", "↓ down", "esc back"}},
		{modeForm, 2, []string{"tab next field", "ctrl+s save", "ctrl+h help", "esc back"}},
		{modeConfirm, 1, []string{"y delete", "n keep"}},
	} {
		m.mode, m.status = tc.mode, "state"
		footer := m.footer()
		if got := strings.Count(footer, "\n"); got != tc.lines {
			t.Errorf("mode %d: %d lines of hints and status, want %d:\n%s", tc.mode, got, tc.lines, footer)
		}
		if strings.Contains(footer, "…") {
			t.Errorf("mode %d: hints truncated at 80 columns:\n%s", tc.mode, footer)
		}
		for _, want := range tc.hints {
			if !strings.Contains(footer, want) {
				t.Errorf("mode %d: footer lacks %q:\n%s", tc.mode, want, footer)
			}
		}
		for i, line := range strings.Split(footer, "\n") {
			if w := lipgloss.Width(line); w > 80 {
				t.Errorf("mode %d: footer line %d is %d columns wide", tc.mode, i, w)
			}
		}
	}
}

// A run in flight follows the interface's context and waitRun holds the
// process until its command returned: Run cancels the context once the
// program ended, then waits, so the agent dies with the interface and the
// run is recorded before the process exits.
func TestModel_runFollowsTheInterfaceContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan context.Context, 1)
	gate := make(chan struct{})
	act := &fakeActions{runHook: func(runCtx context.Context, _ string) (state.RunMeta, error) {
		started <- runCtx
		<-gate
		return state.RunMeta{}, nil
	}}
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act, m.ctx = act, ctx
	_, cmd := m.Update(press('r'))
	done := make(chan struct{})
	go func() { cmd(); close(done) }()
	if got := <-started; got != ctx {
		t.Errorf("RunNow got %v, want the model's context", got)
	}
	waited := make(chan struct{})
	go func() { m.waitRun(); close(waited) }()
	select {
	case <-waited:
		t.Error("waitRun returned while the run was in flight")
	case <-time.After(50 * time.Millisecond):
	}
	close(gate)
	<-done
	<-waited
	// No run in flight: nothing to wait for.
	m.waitRun()
}

// The rows carry no bullet: a line is the cursor's column, the name, the
// agent, the schedule and the glyph of the latest run — the green ✓ of a
// completed run without a verdict here, the dimmed ∅ of a slug that never
// ran. lipgloss writes palette entry 10 as the sequence 92.
func TestModel_rowsCarryNoBulletAndTheGlyphSaysTheRun(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	m := newModelWith(twoAutomations(), latest(state.RunMeta{Slug: "backup", Status: state.StatusCompleted, ID: "20261203T090005"}), tickFresh(), false, i18n.English)
	m.Update(key(tea.KeyDown)) // select backup
	v := m.View()
	if row := rowLine(v, "Nightly document backup"); !strings.HasPrefix(row, " \x1b[38;5;212m▌\x1b[0m\x1b[38;5;212m Nightly document backup") || !strings.Contains(row, "\x1b[92m✓\x1b[0m") {
		t.Errorf("the cursor, a space, the name, and a green ✓ at the end of the selected row:\n%s", row)
	}
	v2 := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English).View()
	if row := rowLine(v2, "Nightly document backup"); !strings.HasPrefix(row, "   Nightly document backup") || !strings.Contains(row, "\x1b[38;5;241m∅\x1b[0m") {
		t.Errorf("a space, the name and a dimmed ∅ for a never-run automation:\n%s", row)
	}
	if strings.Contains(Strip(v)+Strip(v2), "●") || strings.Contains(Strip(v)+Strip(v2), "○") {
		t.Errorf("a row carries a bullet:\n%s%s", v, v2)
	}
}

// rowLine is the line of view, a rendered list view, that carries the row
// of the automation named name: its cursor's column or a space, the name,
// then its agent; "" without it.
func rowLine(view, name string) string {
	row := regexp.MustCompile(`^\s*(▌ )?` + regexp.QuoteMeta(name) + `\s+(pi|command|ante)\s`)
	for _, line := range strings.Split(view, "\n") {
		if row.MatchString(Strip(line)) {
			return line
		}
	}
	return ""
}

// The glyph at the end of the row is the status's — one family of signs of
// one width — coloured with the sign of the verdict for a completed run:
// yellow for 🟡, red for 🔴, green for 🟢 or no sign; a run that did not
// complete keeps its status glyph and colour whatever its report says. The
// verdict is read for every row, not the selected one alone (inventory
// stays selected here). lipgloss writes palette entries 9–11 as the
// sequences 91–93.
func TestModel_glyphFollowsTheVerdict(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	timedOut := backupRun()
	timedOut.Status, timedOut.Error = state.StatusTimeout, "cap of 60 min reached"
	for _, tc := range []struct {
		name      string
		run       state.RunMeta
		report    string
		reportErr error
		glyph     string
	}{
		{"🟡 verdict", backupRun(), "🟡 Backup — repaired\nFolders: 17/18", nil, "\x1b[93m✓\x1b[0m"},
		{"🔴 verdict", backupRun(), "🔴 Backup — broken\nFolders: 0/18", nil, "\x1b[91m✓\x1b[0m"},
		{"🟢 verdict", backupRun(), "🟢 Backup — done\nFolders: 18/18", nil, "\x1b[92m✓\x1b[0m"},
		{"⚠️ verdict", backupRun(), "⚠️ Backup — partial\n", nil, "\x1b[93m✓\x1b[0m"},
		{"no sign", backupRun(), "Backup — done\nFolders: 18/18", nil, "\x1b[92m✓\x1b[0m"},
		{"unreadable report", backupRun(), "", errors.New("report.md: permission denied"), "\x1b[92m✓\x1b[0m"},
		{"timed out with a 🟢 verdict", timedOut, "🟢 Backup — done\n", nil, "\x1b[38;5;214m⏱\x1b[0m"},
	} {
		m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
		m.act = &fakeActions{runs: map[string][]state.RunMeta{"backup": {tc.run}}, reports: map[string]string{"backup/20261203T090005": tc.report}, reportErr: tc.reportErr}
		m.reload()
		row := rowLine(m.View(), "Nightly document backup")
		if !strings.HasPrefix(row, "   Nightly document backup") || !strings.Contains(row, tc.glyph) {
			t.Errorf("%s: the row lacks its %s glyph:\n%s", tc.name, tc.glyph, row)
		}
	}
}

// A disabled automation's row is dimmed, the glyph of its latest run keeps
// its colour, and its cursor alone says it is selected.
func TestModel_disabledRowIsDimmed(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	items := twoAutomations()
	items[1].Enabled = false
	m := newModelWith(items, latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	if row := rowLine(m.View(), "Nightly document backup"); !strings.HasPrefix(row, " \x1b[38;5;241m \x1b[0m\x1b[38;5;241m Nightly document backup  pi      09:00     \x1b[0m\x1b[92m✓\x1b[0m") {
		t.Errorf("a dimmed disabled row and the glyph of its run:\n%s", row)
	}
	m.Update(key(tea.KeyDown)) // select the disabled row
	if row := rowLine(m.View(), "Nightly document backup"); !strings.HasPrefix(row, " \x1b[38;5;212m▌\x1b[0m\x1b[38;5;241m Nightly document backup") {
		t.Errorf("the selected disabled row keeps its cells dimmed, its cursor aside:\n%s", row)
	}
}

// A styled glyph ends with a reset, so the highlight of the selected row
// runs from its cursor through its last cell, and the glyph keeps the
// colour of its run.
func TestModel_selectionStaysHighlightedAroundStatusColors(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.Update(key(tea.KeyDown))
	row := rowLine(m.View(), "Nightly document backup")
	if !strings.HasPrefix(row, " \x1b[38;5;212m▌\x1b[0m\x1b[38;5;212m Nightly document backup") || !strings.Contains(row, "\x1b[92m✓\x1b[0m") {
		t.Errorf("the selected row is not highlighted from its cursor through its cells, or loses its green ✓:\n%s", row)
	}
}

// In the history, a completed run's glyph takes the colour of its verdict
// as in the list, each run of its own; a run that did not complete keeps
// the colour of its status whatever its report says.
func TestModel_historyGlyphsFollowTheVerdict(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = &fakeActions{
		runs:    map[string][]state.RunMeta{"backup": backupRuns(3)},
		reports: map[string]string{"backup/20261203T090005": "🟡 Backup — repaired\n", "backup/20261201T090005": "🟢 done\n"},
	}
	m.Update(key(tea.KeyDown))
	m.Update(press('h'))
	v := m.View()
	for _, want := range []string{"\x1b[93m✓\x1b[0m \x1b[38;5;212mcompleted", "\x1b[91m✗\x1b[0m failed"} {
		if !strings.Contains(v, want) {
			t.Errorf("history lacks %q:\n%s", want, v)
		}
	}
}

// The history styles each run identifier: the year dimmed, the month bold
// bright yellow, the day in bold, the T separator dimmed, the time in
// bright blue; the selected row's day keeps the highlight's colour, and
// stripping the styling gives back the raw ID.
func TestModel_historyStylesRunIDs(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	m.act = &fakeActions{runs: map[string][]state.RunMeta{"backup": backupRuns(3)}}
	m.Update(key(tea.KeyDown))
	m.Update(press('h'))
	v := m.View()
	for _, want := range []string{
		"\x1b[38;5;241m2026\x1b[0m\x1b[1;93m12\x1b[0m\x1b[1m\x1b[38;5;212m03\x1b[0m\x1b[0m\x1b[38;5;241mT\x1b[0m\x1b[94m090005\x1b[0m",
		"\x1b[38;5;241m2026\x1b[0m\x1b[1;93m12\x1b[0m\x1b[1m02\x1b[0m\x1b[38;5;241mT\x1b[0m\x1b[94m090000\x1b[0m",
		"\x1b[38;5;241m2026\x1b[0m\x1b[1;93m12\x1b[0m\x1b[1m01\x1b[0m\x1b[38;5;241mT\x1b[0m\x1b[94m090005\x1b[0m",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("history lacks styled ID %q:\n%s", want, v)
		}
	}
	s := Strip(v)
	for _, id := range []string{"20261203T090005", "20261202T090000", "20261201T090005"} {
		if !strings.Contains(s, id) {
			t.Errorf("stripped history lacks raw ID %q:\n%s", id, s)
		}
	}
}

// A run ID with a collision suffix keeps it in the blue time part; an ID
// without a T, or not laid out as an eight-digit date, a T and a time, is
// left to the row's plain styler.
func TestStyledRunID_suffixAndNoSeparator(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	if got := styledRunID("20261216T091351-2", unstyled); got != "\x1b[38;5;241m2026\x1b[0m\x1b[1;93m12\x1b[0m\x1b[1m16\x1b[0m\x1b[38;5;241mT\x1b[0m\x1b[94m091351-2\x1b[0m" {
		t.Errorf("styledRunID with suffix = %q", got)
	}
	if got := Strip(styledRunID("20261216T091351-2", unstyled)); got != "20261216T091351-2" {
		t.Errorf("stripped styledRunID = %q, want 20261216T091351-2", got)
	}
	if got := styledRunID("identifier", highlight); got != "\x1b[38;5;212midentifier\x1b[0m" {
		t.Errorf("styledRunID without T = %q", got)
	}
	for _, id := range []string{"2026121T091351", "202612161T09135", "2026AB16T091351"} {
		if got := styledRunID(id, unstyled); got != id {
			t.Errorf("styledRunID(%q) = %q, want the plain ID", id, got)
		}
	}
}

// The full report's header styles its run identifier the same way as the
// the history, while its stripped text stays Report — <name> · <id> · ….
func TestModel_reportHeaderStylesRunID(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.act = &fakeActions{reports: map[string]string{"backup/20261203T090005": "🟢 Backup — done\n"}}
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	v := m.View()
	want := "\x1b[38;5;241m2026\x1b[0m\x1b[1;93m12\x1b[0m\x1b[1m03\x1b[0m\x1b[38;5;241mT\x1b[0m\x1b[94m090005\x1b[0m"
	if !strings.Contains(v, want) {
		t.Errorf("report header lacks styled ID %q:\n%s", want, v)
	}
	s := Strip(v)
	if !strings.Contains(s, "Report — Nightly document backup · 20261203T090005 · 12/03 09:00 · 4 min · manual") {
		t.Errorf("stripped report header:\n%s", s)
	}
}

// The detail shows the first non-empty line of the latest report, in bold,
// under "verdict :"; the lines that stand in for a missing or unreadable
// report are not a verdict.
func TestModel_detailShowsVerdict(t *testing.T) {
	act := &fakeActions{reports: map[string]string{"backup/20261203T090005": "\n   \n🟢 Backup — today, 9 h\nFolders: 18/18 copied\n"}}
	m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown))
	if v := m.View(); !strings.Contains(v, "verdict: 🟢 Backup — today, 9 h") {
		t.Errorf("verdict line missing or wrong (blank lines must be skipped):\n%s", v)
	}
}

func TestModel_verdictSkipsBlankLines(t *testing.T) {
	m := newModelWith(twoAutomations(), none(), tickFresh(), false, i18n.English)
	if strings.Contains(m.View(), "verdict:") {
		t.Error("no report → no verdict line")
	}
}

func TestModel_noVerdictWithoutAReport(t *testing.T) {
	missed := backupRuns(3)[1] // a missed run never launched the agent: no report
	m := newModelWith(twoAutomations(), latestOf("backup", missed), tickFresh(), false, i18n.English)
	m.act = &fakeActions{}
	m.Update(key(tea.KeyDown))
	if v := m.View(); !strings.Contains(v, "Missed run") || strings.Contains(v, "verdict:") {
		t.Errorf("a missed run has no verdict:\n%s", v)
	}
	m = newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.act = &fakeActions{reportErr: errors.New("report.md: permission denied")}
	m.Update(key(tea.KeyDown))
	if v := m.View(); !strings.Contains(v, "Unreadable report") || strings.Contains(v, "verdict:") {
		t.Errorf("an unreadable report has no verdict:\n%s", v)
	}
}

// The verdict takes the colour of its first sign: green for 🟢, yellow for
// 🟡 or ⚠️, red for 🔴; without one it is bold only. The glyph of "last"
// takes the same colour, the run's.
func TestModel_verdictTakesTheColourOfItsSign(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	for _, tc := range []struct{ report, want, glyph string }{
		{"🟢 Backup — today, 9 h", "\x1b[1;92mverdict: 🟢 Backup", "last: \x1b[92m✓"},
		{"🟡 Backup — repaired", "\x1b[1;93mverdict: 🟡 Backup", "last: \x1b[93m✓"},
		{"⚠️ Backup — partial", "\x1b[1;93mverdict: ⚠\ufe0f Backup", "last: \x1b[93m✓"},
		{"🔴 Backup — broken", "\x1b[1;91mverdict: 🔴 Backup", "last: \x1b[91m✓"},
		{"all is well", "\x1b[1mverdict: all is well", "last: \x1b[92m✓"},
	} {
		m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
		m.act = &fakeActions{reports: map[string]string{"backup/20261203T090005": tc.report + "\nFolders: 18/18 copied"}}
		m.Update(key(tea.KeyDown))
		v := m.View()
		if !strings.Contains(v, tc.want) || !strings.Contains(v, tc.glyph) {
			t.Errorf("verdict of %q lacks %q or %q:\n%s", tc.report, tc.want, tc.glyph, v)
		}
	}
}

// statusLabel names each run status in the model's language through the
// catalogue's status.* keys — the interface and the end notifications name
// a status alike — and shows a status it has no name for as written.
func TestModel_statusLabelNamesTheStatuses(t *testing.T) {
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	for status, want := range map[string]string{
		state.StatusCompleted: "completed", state.StatusFailed: "failed", state.StatusTimeout: "timed out",
		state.StatusInterrupted: "interrupted", state.StatusSkippedPrecheck: "precheck negative",
		state.StatusMissed: "missed", state.StatusRunning: "running", "bogus": "bogus", "": "",
	} {
		if got := m.statusLabel(status); got != want {
			t.Errorf("statusLabel(%q) = %q, want %q", status, got, want)
		}
	}
}

func TestModel_detailShowsCaffeinateState(t *testing.T) {
	items := twoAutomations()
	items[0].Caffeinate = true
	items[1].Caffeinate = false
	m := newModelWith(items, none(), tickFresh(), false, i18n.English)
	if v := Strip(m.View()); !strings.Contains(v, "caffeinate: yes") {
		t.Errorf("detail for Caffeinate=true lacks caffeinate: yes:\n%s", v)
	}
	m.Update(key(tea.KeyDown))
	if v := Strip(m.View()); !strings.Contains(v, "caffeinate: no") {
		t.Errorf("detail for Caffeinate=false lacks caffeinate: no:\n%s", v)
	}
}

// A run that wrote no report still says why it failed: the status and the
// error recorded in meta.json, then the end of its journal.log (the agent's
// stderr); the detail pane and the full report view show it, and none of it
// is taken for a verdict. An interrupted run is detailed the same way
// instead of a fixed sentence.
func TestModel_failedRunShowsWhyItHasNoReport(t *testing.T) {
	failed := backupRuns(3)[2] // ✗ failed, exit code 3
	failed.Error = "exit code 1"
	act := &fakeActions{
		runs:     map[string][]state.RunMeta{"backup": {failed}},
		journals: map[string]string{"backup/20261201T090005": "warning: x\nterminated: read ECONNRESET\n"},
	}
	m := newModelWith(twoAutomations(), latestOf("backup", failed), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown))
	v := Strip(m.View())
	for _, want := range []string{"✗ failed: exit code 1", "journal:", "terminated: read ECONNRESET"} {
		if !strings.Contains(v, want) {
			t.Errorf("detail pane lacks %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "verdict:") {
		t.Errorf("a failure explanation is shown as a verdict:\n%s", v)
	}
	m.Update(key(tea.KeyEnter))
	v = Strip(m.View())
	for _, want := range []string{"✗ failed: exit code 1", "journal:", "terminated: read ECONNRESET"} {
		if !strings.Contains(v, want) {
			t.Errorf("report view lacks %q:\n%s", want, v)
		}
	}
}

// A timed-out run names the cap it hit, a precheck skip its exit code, an
// interrupted run its cancellation; a journal with many lines keeps only
// its end, led by "…", and a missing or blank journal leaves the status
// line alone.
func TestModel_noReportBodyDetailsEachOutcome(t *testing.T) {
	for _, tc := range []struct {
		name       string
		run        state.RunMeta
		journal    string
		journalErr error
		want       []string
		absent     []string
	}{
		{"timeout", state.RunMeta{Status: state.StatusTimeout, Error: "cap of 5 min reached", ID: "r"}, "", nil, []string{"⏱ timed out: cap of 5 min reached"}, []string{"journal:"}},
		{"precheck", state.RunMeta{Status: state.StatusSkippedPrecheck, Error: "precheck: exit code 1", ID: "r"}, "", nil, []string{"– precheck negative: precheck: exit code 1"}, nil},
		{"interrupted", state.RunMeta{Status: state.StatusInterrupted, Error: "interrupted (dead pid)", ID: "r"}, "", nil, []string{"⚠ interrupted: interrupted (dead pid)"}, nil},
		{"blank journal", state.RunMeta{Status: state.StatusFailed, Error: "empty report", ID: "r"}, "\n \n", nil, []string{"✗ failed: empty report"}, []string{"journal:"}},
		{"unreadable journal", state.RunMeta{Status: state.StatusFailed, Error: "exit code 1", ID: "r"}, "", errors.New("refused"), []string{"✗ failed: exit code 1"}, []string{"journal:"}},
	} {
		act := &fakeActions{journals: map[string]string{"backup/" + tc.run.ID: tc.journal}, journalErr: tc.journalErr}
		m := newModelWith(twoAutomations(), latestOf("backup", tc.run), tickFresh(), false, i18n.English)
		m.act = act
		m.Update(key(tea.KeyDown))
		v := Strip(m.View())
		for _, w := range tc.want {
			if !strings.Contains(v, w) {
				t.Errorf("%s: lacks %q:\n%s", tc.name, w, v)
			}
		}
		for _, a := range tc.absent {
			if strings.Contains(v, a) {
				t.Errorf("%s: shows %q:\n%s", tc.name, a, v)
			}
		}
	}
	// The tail keeps the last ten lines only, led by "…".
	long := ""
	for i := 1; i <= 15; i++ {
		long += fmt.Sprintf("line %d\n", i)
	}
	act := &fakeActions{journals: map[string]string{"backup/r": long}}
	m := newModelWith(twoAutomations(), latestOf("backup", state.RunMeta{Status: state.StatusFailed, Error: "exit code 1", ID: "r"}), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown))
	v := Strip(m.View())
	for _, want := range []string{"…", "line 6", "line 15"} {
		if !strings.Contains(v, want) {
			t.Errorf("tail lacks %q:\n%s", want, v)
		}
	}
	for _, gone := range []string{"line 1\n", "line 5\n"} {
		if strings.Contains(v, gone) {
			t.Errorf("tail keeps %q beyond ten lines:\n%s", gone, v)
		}
	}
}

// newFrenchModel is newAgendaTestModel's fixture with French as the
// language.
func newFrenchModel(t *testing.T) *model {
	t.Helper()
	m := newAgendaTestModel(t)
	m.lang = i18n.French
	return m
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	m := newFrenchModel(t)
	m.openAgenda()
	s := Strip(viewAgenda(m))
	for _, want := range []string{"Agenda — semaine 50", "lun. 07", "slots dus", "↑ monter"} {
		if !strings.Contains(s, want) {
			t.Errorf("agenda lacks %q:\n%s", want, s)
		}
	}
	m.Update(key(tea.KeyDown)) // inventory ran on Monday only: its Thursday cell is empty
	if s := Strip(viewAgenda(m)); !strings.Contains(s, "aucune exécution ce jour") {
		t.Errorf("the empty agenda detail lacks %q:\n%s", "aucune exécution ce jour", s)
	}
	m.Update(key(tea.KeyEsc))
	m.Update(press('n'))
	if v := Strip(m.View()); !strings.Contains(v, "nom") || !strings.Contains(v, "Nouvelle automatisation") {
		t.Errorf("form label in French missing:\n%s", v)
	}
	// A week without a due slot keeps today's singular.
	if got := (agendaCounts{}).summary(i18n.French); got != "0 slot dû" {
		t.Errorf("empty summary = %q, want %q", got, "0 slot dû")
	}
}
