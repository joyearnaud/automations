package state_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/state"
)

func TestRunLifecycle(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	start := time.Date(2026, 12, 3, 9, 0, 5, 0, time.UTC)
	if got := state.RunID(start); got != "20261203T090005" {
		t.Fatalf("RunID = %q, want 20261203T090005", got)
	}
	id, err := d.StartRun(state.RunMeta{
		Slug:      "backup",
		Name:      "N",
		Agent:     "pi",
		Trigger:   state.TriggerManual,
		StartedAt: start,
		Status:    state.StatusRunning,
		PID:       os.Getpid(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(d.Root, "backup", "runs", id); d.RunDir("backup", id) != want {
		t.Errorf("RunDir = %q, want %q", d.RunDir("backup", id), want)
	}
	if id != "20261203T090005" {
		t.Errorf("id = %q, want 20261203T090005", id)
	}
	if !d.HasRunningRun("backup") {
		t.Error("live pid not seen as running")
	}
	id2, err := d.StartRun(state.RunMeta{Slug: "backup", StartedAt: start, Status: state.StatusRunning, PID: 1 << 30})
	if err != nil {
		t.Fatal(err)
	}
	if id2 != "20261203T090005-2" {
		t.Errorf("second run same second = %q, want 20261203T090005-2", id2)
	}
	m, err := d.ReadMeta("backup", id)
	if err != nil {
		t.Fatal(err)
	}
	if m.PID != os.Getpid() {
		t.Errorf("meta pid = %d, want %d", m.PID, os.Getpid())
	}
	if m.ID != id {
		t.Errorf("meta ID = %q, want %q", m.ID, id)
	}
	end := start.Add(4 * time.Minute)
	if err := d.FinishRun("backup", id, state.RunMeta{
		Slug:            "backup",
		StartedAt:       start,
		FinishedAt:      end,
		DurationSeconds: 240,
		Status:          state.StatusCompleted,
		ExitCode:        0,
	}); err != nil {
		t.Fatal(err)
	}
	m, err = d.ReadMeta("backup", id)
	if err != nil {
		t.Fatal(err)
	}
	if m.Status != state.StatusCompleted || m.DurationSeconds != 240 {
		t.Errorf("FinishRun not persisted: %+v", m)
	}
	if err := os.WriteFile(filepath.Join(d.RunDir("backup", id), "report.md"), []byte("rapport"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := d.ReadReport("backup", id)
	if err != nil {
		t.Fatal(err)
	}
	if string(rep) != "rapport" {
		t.Errorf("ReadReport = %q, want %q", rep, "rapport")
	}
	runs, err := d.ListRuns("backup")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 {
		t.Fatalf("ListRuns len = %d, want 2", len(runs))
	}
	// Same StartedAt → id ascending: the unsuffixed id comes first.
	if runs[0].ID != id || runs[1].ID != id2 {
		t.Errorf("ListRuns ids = %q, %q; want %q, %q", runs[0].ID, runs[1].ID, id, id2)
	}
	latest, ok, err := d.LatestRun("backup")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || latest.ID != id {
		t.Errorf("LatestRun ok = %v, id = %q; want true, %q", ok, latest.ID, id)
	}
	if d.HasRunningRun("backup") {
		t.Error("finished run still seen as running")
	}
}

func TestHasRunningRun_deadPid(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	if _, err := d.StartRun(state.RunMeta{Slug: "x", StartedAt: time.Now(), Status: state.StatusRunning, PID: 1 << 30}); err != nil {
		t.Fatal(err)
	}
	if d.HasRunningRun("x") {
		t.Error("dead pid counted as running")
	}
}

func TestHasRunningRun_zeroPid(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	if _, err := d.StartRun(state.RunMeta{Slug: "x", StartedAt: time.Now(), Status: state.StatusRunning, PID: 0}); err != nil {
		t.Fatal(err)
	}
	if d.HasRunningRun("x") {
		t.Error("zero pid counted as running")
	}
	n, err := d.Reconcile("x")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("Reconcile = %d, want 1", n)
	}
}

func TestReconcile(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	if _, err := d.StartRun(state.RunMeta{Slug: "x", StartedAt: time.Now(), Status: state.StatusRunning, PID: 1 << 30}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.StartRun(state.RunMeta{Slug: "x", StartedAt: time.Now().Add(time.Second), Status: state.StatusRunning, PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}
	n, err := d.Reconcile("x")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("Reconcile = %d, want 1", n)
	}
	runs, err := d.ListRuns("x")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 {
		t.Fatalf("ListRuns len = %d, want 2", len(runs))
	}
	if runs[0].Status != state.StatusRunning {
		t.Errorf("runs[0].Status = %q, want %q", runs[0].Status, state.StatusRunning)
	}
	if runs[1].Status != state.StatusInterrupted || runs[1].Error != "interrupted (dead pid)" {
		t.Errorf("runs[1] = %+v; want status %q, error %q", runs[1], state.StatusInterrupted, "interrupted (dead pid)")
	}
}

func TestAutomationState(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	if _, err := d.LoadAutomationState("x"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing state error = %v, want fs.ErrNotExist", err)
	}
	next := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	if err := d.SaveAutomationState("x", state.AutomationState{NextAt: next, Schedule: "weekly sun 09:00", Timezone: "Europe/Paris"}); err != nil {
		t.Fatal(err)
	}
	st, err := d.LoadAutomationState("x")
	if err != nil {
		t.Fatal(err)
	}
	// next_at round-trips with what it was computed for: the clock compares
	// the two with the automation to tell a stale state from a live one.
	if !st.NextAt.Equal(next) || st.Schedule != "weekly sun 09:00" || st.Timezone != "Europe/Paris" {
		t.Errorf("LoadAutomationState = %+v, want NextAt %v, weekly sun 09:00, Europe/Paris", st, next)
	}
	// The write is atomic: the temp file is gone once the file is in place.
	if entries, _ := os.ReadDir(filepath.Join(d.Root, "x")); len(entries) != 1 || entries[0].Name() != "state.json" {
		t.Errorf("state directory holds more than state.json: %v", entries)
	}

	// A file written before the two fields existed still loads: both empty,
	// which the clock reads as unknown, hence stale.
	if err := os.WriteFile(filepath.Join(d.Root, "x", "state.json"), []byte("{\"next_at\": \"2026-11-01T09:00:00+01:00\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err = d.LoadAutomationState("x")
	if err != nil || st.NextAt.IsZero() || st.Schedule != "" || st.Timezone != "" {
		t.Errorf("old state file = %+v, %v; want next_at only", st, err)
	}
	if err := d.RenameAutomationState("x", "y"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.LoadAutomationState("x"); !errors.Is(err, fs.ErrNotExist) {
		t.Error("old slug state still present after rename")
	}
	if _, err := d.LoadAutomationState("y"); err != nil {
		t.Error("new slug state missing after rename")
	}
	if err := d.DeleteAutomationState("y"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d.Root, "y")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("directory not removed")
	}
}

func TestTickState(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	if err := d.SaveTickState(state.TickState{LastTickAt: now}); err != nil {
		t.Fatal(err)
	}
	ts, err := d.LoadTickState()
	if err != nil {
		t.Fatal(err)
	}
	if !ts.LastTickAt.Equal(now) {
		t.Errorf("LoadTickState = %+v, want LastTickAt %v", ts, now)
	}
}

func TestGlyph(t *testing.T) {
	for status, want := range map[string]string{
		state.StatusCompleted: "✓", state.StatusFailed: "✗", state.StatusTimeout: "⏱",
		state.StatusInterrupted: "⚠", state.StatusSkippedPrecheck: "–", state.StatusMissed: "⊘",
		state.StatusRunning: "…", "autre": "?", "": "?",
	} {
		if got := state.Glyph(status); got != want {
			t.Errorf("Glyph(%q) = %q, want %q", status, got, want)
		}
	}
}

func TestWeekdayAbbr(t *testing.T) {
	for d, want := range []string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."} {
		if got := state.WeekdayAbbr(time.Weekday(d)); got != want {
			t.Errorf("weekday %d: %q, want %q", d, got, want)
		}
	}
}

// StatusLabel names every status in French, as the interface and the end
// notification show it; an unknown one is shown as is.
func TestStatusLabel(t *testing.T) {
	cases := map[string]string{
		state.StatusCompleted:       "réussie",
		state.StatusFailed:          "échec",
		state.StatusTimeout:         "délai dépassé",
		state.StatusInterrupted:     "interrompue",
		state.StatusSkippedPrecheck: "pré-vérification négative",
		state.StatusMissed:          "manquée",
		state.StatusRunning:         "en cours",
		"":                          "",
		"bogus":                     "bogus",
	}
	for status, want := range cases {
		if got := state.StatusLabel(status); got != want {
			t.Errorf("StatusLabel(%q) = %q, want %q", status, got, want)
		}
	}
}

// Verdict is the first non-empty line of the report, trimmed — the one
// table for the detail pane, the notification and the list's bullet; blank
// lines are skipped, and a blank report has none.
func TestVerdict(t *testing.T) {
	for _, tc := range []struct{ report, want string }{
		{"🟡 Nasj — dégradé\n– Conteneurs : 18/18 en marche\n", "🟡 Nasj — dégradé"},
		{"\n   \n  🟢 fait  \nsuite\n", "🟢 fait"},
		{"tout va bien", "tout va bien"},
		{"", ""},
		{"\n \n", ""},
	} {
		if got := state.Verdict([]byte(tc.report)); got != tc.want {
			t.Errorf("Verdict(%q) = %q, want %q", tc.report, got, tc.want)
		}
	}
}

// A run recorded before the English names still has its report read.
func TestReadReport_bothGenerations(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	legacy := state.RunMeta{Slug: "old", StartedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	id, err := d.StartRun(legacy)
	if err != nil {
		t.Fatal(err)
	}
	dir := d.RunDir("old", id)
	if _, err := d.ReadReport("old", id); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("no report at all: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rapport.md"), []byte("ancien"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := d.ReadReport("old", id); err != nil || string(b) != "ancien" {
		t.Errorf("legacy rapport.md: %q, %v", b, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := d.ReadReport("old", id); err != nil || string(b) != "new" {
		t.Errorf("both present: %q, %v; want the English one", b, err)
	}
}

// ReadJournal returns the run's journal.log and wraps fs.ErrNotExist when
// the run has none, as a missed run.
func TestDir_ReadJournal(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	start := time.Date(2026, 12, 3, 9, 0, 5, 0, time.UTC)
	id, err := d.StartRun(state.RunMeta{Slug: "backup", StartedAt: start})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.ReadJournal("backup", id); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing journal error = %v, want fs.ErrNotExist", err)
	}
	if err := os.WriteFile(filepath.Join(d.RunDir("backup", id), "journal.log"), []byte("terminated: read ECONNRESET"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := d.ReadJournal("backup", id)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "terminated: read ECONNRESET" {
		t.Errorf("ReadJournal = %q", got)
	}
}

// ListRunsBetween filters on the stored StartedAt instant, not on the
// directory name read in the local zone: a run id written in the
// automation's timezone stays inside a viewer-zone window around midnight,
// a -2 collision suffix is not dropped, a missing runs/ directory yields
// nil and a corrupted meta.json is skipped.
func TestListRunsBetween_filtersByInstantAcrossTimezones(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Skip(err)
	}
	d := state.Dir{Root: t.TempDir()}
	// Run id/dir name written in Paris time (the automation's zone).
	started := time.Date(2026, 12, 9, 23, 30, 0, 0, paris) // 22:30 UTC
	meta := state.RunMeta{Slug: "backup", Trigger: state.TriggerSchedule, Status: state.StatusCompleted, StartedAt: started}
	id, err := d.StartRun(meta)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.FinishRun("backup", id, meta); err != nil {
		t.Fatal(err)
	}
	// Collision suffix directory, same second: same base, later instant.
	second := started.Add(500 * time.Millisecond)
	if _, err := d.StartRun(state.RunMeta{Slug: "backup", StartedAt: second, Status: state.StatusRunning}); err != nil {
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
	// Corrupt meta is skipped: the bad directory changes nothing.
	if err := os.MkdirAll(d.RunDir("backup", "20261209T200000"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d.RunDir("backup", "20261209T200000"), "meta.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	runs, err = d.ListRunsBetween("backup", from, to)
	if err != nil || len(runs) != 2 {
		t.Fatalf("with corrupt meta: got %d runs, err %v", len(runs), err)
	}
}

// DeleteRun removes one run's directory and leaves the other runs alone.
func TestDir_DeleteRun(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	start := time.Date(2026, 12, 3, 9, 0, 5, 0, time.UTC)
	id, err := d.StartRun(state.RunMeta{Slug: "backup", StartedAt: start})
	if err != nil {
		t.Fatal(err)
	}
	id2, err := d.StartRun(state.RunMeta{Slug: "backup", StartedAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.DeleteRun("backup", id); err != nil {
		t.Fatal(err)
	}
	runs, err := d.ListRuns("backup")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != id2 {
		t.Errorf("runs after delete = %+v, want only %s", runs, id2)
	}
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	d := state.Dir{Root: t.TempDir()}
	id, err := d.StartRun(state.RunMeta{Slug: "x", StartedAt: time.Now(), Status: state.StatusRunning, PID: 1 << 30})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := d.Reconcile("x"); err != nil || n != 1 {
		t.Fatalf("Reconcile = %d, %v", n, err)
	}
	m, err := d.ReadMeta("x", id)
	if err != nil {
		t.Fatal(err)
	}
	if m.Status != state.StatusInterrupted || m.Error != "interrompue (pid mort)" {
		t.Errorf("reconciled meta: %q, %q", m.Status, m.Error)
	}
	_, err = d.ReadMeta("x", "absent")
	if err == nil || !strings.HasPrefix(err.Error(), "méta du run « absent » de « x » illisible (") || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadMeta error = %v", err)
	}
}
