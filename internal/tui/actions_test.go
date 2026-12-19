package tui

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

// newTestActions returns production actions over temporary directories, the
// clock fixed at 08:00 on 2026-12-03 in Paris: a daily 09:00 schedule is
// next at 09:00 that day.
func newTestActions(t *testing.T) (*actions, registry.Store, state.Dir) {
	t.Helper()
	st := registry.Store{Dir: t.TempDir()}
	sd := state.Dir{Root: t.TempDir()}
	r := runner.New(st, sd, fixedClock{time.Date(2026, 12, 3, 8, 0, 0, 0, paris)})
	return newActions(st, sd, r), st, sd
}

// printfAutomation is a valid command automation whose report is "all is
// well".
func printfAutomation(slug string) registry.Automation {
	return registry.Automation{
		Slug:                   slug,
		Name:                   "Ok",
		Enabled:                true,
		Agent:                  registry.AgentCommand,
		Command:                "printf 'all is well'",
		Cwd:                    "/",
		Schedule:               "daily 09:00",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "p",
	}
}

func mustSave(t *testing.T, st registry.Store, a registry.Automation) {
	t.Helper()
	if err := st.Save(a); err != nil {
		t.Fatal(err)
	}
}

func TestActions_itemsAndWarning(t *testing.T) {
	a, st, _ := newTestActions(t)
	items, err := a.Items()
	if err != nil || len(items) != 0 || a.Warning() != "" {
		t.Errorf("empty registry: %v, %v, warning %q", items, err, a.Warning())
	}
	mustSave(t, st, printfAutomation("demo"))
	mustSave(t, st, printfAutomation("alpha")) // sorts before demo
	if err := os.WriteFile(filepath.Join(st.Dir, "broken.toml"), []byte("name = "), 0o644); err != nil {
		t.Fatal(err)
	}
	items, err = a.Items()
	if err == nil || len(items) != 2 || items[0].Slug != "alpha" || !strings.Contains(a.Warning(), "broken.toml") {
		t.Errorf("broken file: %v, %v, warning %q", items, err, a.Warning())
	}
	if err := os.Remove(filepath.Join(st.Dir, "broken.toml")); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Items(); err != nil || a.Warning() != "" {
		t.Errorf("warning stays after the file is fixed: %v, %q", err, a.Warning())
	}
}

// TestActions_unknownKeyIsABrokenFile: to the interface too, a file holding
// an unknown key is a broken file — the ⚠ line of the list view names it with
// its key, the valid automations stay listed.
func TestActions_unknownKeyIsABrokenFile(t *testing.T) {
	a, st, _ := newTestActions(t)
	mustSave(t, st, printfAutomation("demo"))
	typo := "name = \"Typo\"\nagent = \"command\"\ncommand = \"true\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\ntimeout_minute = 5\n"
	if err := os.WriteFile(filepath.Join(st.Dir, "typo.toml"), []byte(typo), 0o644); err != nil {
		t.Fatal(err)
	}
	items, err := a.Items()
	if err == nil || len(items) != 1 || items[0].Slug != "demo" {
		t.Errorf("unknown key: %v, %v", items, err)
	}
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.act = a
	m.reload()
	if v := Strip(m.View()); !strings.Contains(v, "⚠ file \"typo.toml\" (file \"typo\": unknown key \"timeout_minute\")") || !strings.Contains(v, "  Ok ") {
		t.Errorf("the interface does not treat the file as broken:\n%s", v)
	}
}

// TestActions_missingFolderIsEmpty: on a fresh machine without the registry
// folder yet, the interface opens empty with no ⚠ warning line.
func TestActions_missingFolderIsEmpty(t *testing.T) {
	st := registry.Store{Dir: filepath.Join(t.TempDir(), "absent")}
	sd := state.Dir{Root: t.TempDir()}
	r := runner.New(st, sd, fixedClock{time.Date(2026, 12, 3, 8, 0, 0, 0, paris)})
	a := newActions(st, sd, r)
	items, err := a.Items()
	if err != nil || len(items) != 0 || a.Warning() != "" {
		t.Errorf("missing folder: %v, %v, warning %q", items, err, a.Warning())
	}
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.act = a
	m.reload()
	v := Strip(m.View())
	if !strings.Contains(v, "no automations") || strings.Contains(v, "⚠") {
		t.Errorf("missing folder view must be empty without warnings:\n%s", v)
	}
}

func TestActions_setEnabledResetsNextAt(t *testing.T) {
	a, st, sd := newTestActions(t)
	auto := printfAutomation("demo")
	auto.Enabled = false
	mustSave(t, st, auto)
	old := time.Date(2026, 11, 1, 9, 0, 0, 0, paris)
	if err := sd.SaveAutomationState("demo", state.AutomationState{NextAt: old}); err != nil {
		t.Fatal(err)
	}
	if err := a.SetEnabled("demo", true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if loaded, err := st.Load("demo"); err != nil || !loaded.Enabled {
		t.Errorf("file after enable: %+v, %v", loaded, err)
	}
	if next, err := a.NextAt("demo"); err != nil || !next.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) {
		t.Errorf("next_at after enable = %s (%v), want the first occurrence from now", next, err)
	}
	if err := a.SetEnabled("demo", false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if loaded, err := st.Load("demo"); err != nil || loaded.Enabled {
		t.Errorf("file after disable: %+v, %v", loaded, err)
	}
	if next, err := a.NextAt("demo"); err != nil || !next.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) {
		t.Errorf("disable moved next_at: %s (%v)", next, err)
	}
	if err := a.SetEnabled("absent", true); err == nil {
		t.Error("unknown slug accepted")
	}
}

func TestActions_stateReaders(t *testing.T) {
	a, _, sd := newTestActions(t)
	if _, err := a.TickState(); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing tick.state: %v", err)
	}
	if next, err := a.NextAt("jamais"); err != nil || !next.IsZero() {
		t.Errorf("missing state.json: %s, %v", next, err)
	}
	if runs, err := a.Runs("jamais"); err != nil || len(runs) != 0 {
		t.Errorf("runs without a run: %v, %v", runs, err)
	}
	if _, err := a.Report("jamais", "20261203T090005"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing report: %v", err)
	}
	last := time.Date(2026, 12, 3, 7, 59, 0, 0, paris)
	next := time.Date(2026, 12, 4, 9, 0, 0, 0, paris)
	if err := sd.SaveTickState(state.TickState{LastTickAt: last}); err != nil {
		t.Fatal(err)
	}
	if err := sd.SaveAutomationState("demo", state.AutomationState{NextAt: next}); err != nil {
		t.Fatal(err)
	}
	if ts, err := a.TickState(); err != nil || !ts.LastTickAt.Equal(last) {
		t.Errorf("tick state: %+v, %v", ts, err)
	}
	if got, err := a.NextAt("demo"); err != nil || !got.Equal(next) {
		t.Errorf("next_at: %s, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(sd.Root, "demo", "state.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.NextAt("demo"); err == nil {
		t.Error("corrupt state.json accepted")
	}
}

// TestActions_runsBetween: the production RunsBetween delegates to the state
// tree and keeps only the runs whose StartedAt falls in the window.
func TestActions_runsBetween(t *testing.T) {
	a, st, sd := newTestActions(t)
	mustSave(t, st, printfAutomation("demo"))
	inside := state.RunMeta{Slug: "demo", Trigger: state.TriggerSchedule, Status: state.StatusCompleted, StartedAt: time.Date(2026, 12, 3, 9, 0, 5, 0, paris)}
	idInside, err := sd.StartRun(inside)
	if err != nil {
		t.Fatal(err)
	}
	if err := sd.FinishRun("demo", idInside, inside); err != nil {
		t.Fatal(err)
	}
	outside := inside
	outside.StartedAt = time.Date(2026, 12, 1, 9, 0, 5, 0, paris)
	idOutside, err := sd.StartRun(outside)
	if err != nil {
		t.Fatal(err)
	}
	if err := sd.FinishRun("demo", idOutside, outside); err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 12, 3, 0, 0, 0, 0, paris)
	to := time.Date(2026, 12, 4, 0, 0, 0, 0, paris)
	runs, err := a.RunsBetween("demo", from, to)
	if err != nil || len(runs) != 1 || runs[0].ID != idInside {
		t.Errorf("RunsBetween = %v, %v; want only %s", runs, err, idInside)
	}
	if got, err := a.RunsBetween("absent", from, to); err != nil || len(got) != 0 {
		t.Errorf("RunsBetween on an unknown slug = %v, %v; want none", got, err)
	}
}

func TestActions_runNowSaveAndDelete(t *testing.T) {
	a, st, sd := newTestActions(t)
	mustSave(t, st, printfAutomation("demo"))
	m, err := a.RunNow(context.Background(), "demo")
	if err != nil || m.Status != state.StatusCompleted || m.ID == "" || m.Trigger != state.TriggerManual {
		t.Errorf("RunNow: %+v, %v", m, err)
	}
	if report, err := a.Report("demo", m.ID); err != nil || report != "all is well" {
		t.Errorf("report = %q, %v", report, err)
	}
	if runs, err := a.Runs("demo"); err != nil || len(runs) != 1 || runs[0].ID != m.ID {
		t.Errorf("runs: %v, %v", runs, err)
	}
	if _, err := a.RunNow(context.Background(), "absent"); err == nil {
		t.Error("unknown slug accepted")
	}
	// The manual run left the next slot alone: there is none.
	if next, err := a.NextAt("demo"); err != nil || !next.IsZero() {
		t.Errorf("manual run wrote a next_at: %s, %v", next, err)
	}

	// Save: a new slug gets a file and no state; a changed schedule moves
	// next_at like `automation enable` would.
	if err := a.Save(printfAutomation("nouveau")); err != nil {
		t.Fatalf("save new: %v", err)
	}
	if _, err := st.Load("nouveau"); err != nil {
		t.Errorf("new file: %v", err)
	}
	if next, err := a.NextAt("nouveau"); err != nil || !next.IsZero() {
		t.Errorf("new slug got a state: %s, %v", next, err)
	}
	if err := sd.SaveAutomationState("demo", state.AutomationState{NextAt: time.Date(2026, 12, 3, 9, 0, 0, 0, paris)}); err != nil {
		t.Fatal(err)
	}
	changed := printfAutomation("demo")
	changed.Schedule = "daily 10:00"
	if err := a.Save(changed); err != nil {
		t.Fatalf("save existing: %v", err)
	}
	if loaded, err := st.Load("demo"); err != nil || loaded.Schedule != "daily 10:00" {
		t.Errorf("file after save: %+v, %v", loaded, err)
	}
	if next, err := a.NextAt("demo"); err != nil || !next.Equal(time.Date(2026, 12, 3, 10, 0, 0, 0, paris)) {
		t.Errorf("next_at after a schedule change = %s, %v", next, err)
	}

	// RenameState moves the state directory, Delete removes the file and
	// DeleteState the state.
	mustSave(t, st, printfAutomation("ancien"))
	if err := sd.SaveAutomationState("ancien", state.AutomationState{NextAt: time.Date(2026, 12, 3, 9, 0, 0, 0, paris)}); err != nil {
		t.Fatal(err)
	}
	if err := a.RenameState("ancien", "neuf"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if _, err := sd.LoadAutomationState("neuf"); err != nil {
		t.Errorf("state after rename: %v", err)
	}
	if err := a.Delete("ancien"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := st.Load("ancien"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("file after delete: %v", err)
	}
	if err := a.DeleteState("neuf"); err != nil {
		t.Fatalf("delete state: %v", err)
	}
	if _, err := sd.LoadAutomationState("neuf"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("state after delete: %v", err)
	}
}
