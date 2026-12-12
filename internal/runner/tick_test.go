package runner_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
)

type recorder struct{ spawned []string }

func (rec *recorder) Spawn(slug string) error {
	rec.spawned = append(rec.spawned, slug)
	return nil
}

type mutableClock struct{ t time.Time }

func (c *mutableClock) Now() time.Time { return c.t }

var paris, _ = time.LoadLocation("Europe/Paris")

func tickRunner(t *testing.T, start time.Time) (*runner.Runner, registry.Store, state.Dir, *recorder, *mutableClock) {
	t.Helper()
	clk := &mutableClock{t: start}
	st := registry.Store{Dir: t.TempDir()}
	sd := state.Dir{Root: t.TempDir()}
	r := runner.New(st, sd, clk)
	rec := &recorder{}
	r.SetSpawner(rec)
	r.Log = log.New(io.Discard, "", 0)
	return r, st, sd, rec, clk
}

// dailyAt returns a valid automation due every day at 09:00 in Paris.
func dailyAt(slug string, _ time.Time) registry.Automation {
	return registry.Automation{
		Slug:                   slug,
		Name:                   slug,
		Enabled:                true,
		Agent:                  "command",
		Command:                "true",
		Cwd:                    "/tmp",
		Schedule:               "daily 09:00",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "p",
	}
}

// mustSaveState pins the slug's next_at on disk as the clock writes it:
// with the schedule and timezone of a it was computed for.
func mustSaveState(t *testing.T, sd state.Dir, a registry.Automation, nextAt time.Time) {
	t.Helper()
	if err := sd.SaveAutomationState(a.Slug, state.AutomationState{NextAt: nextAt, Schedule: a.Schedule, Timezone: a.Timezone}); err != nil {
		t.Fatal(err)
	}
}

func mustTick(t *testing.T, r *runner.Runner) {
	t.Helper()
	if err := r.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestTick_createsMissingState(t *testing.T) {
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustTick(t, r)
	stt, err := sd.LoadAutomationState("a")
	if err != nil || !stt.NextAt.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) {
		t.Errorf("state = %+v, %v", stt, err)
	}
	// The state says what next_at was computed for: a later change of
	// either makes it stale (TestTick_handEditedScheduleStartsFresh).
	if stt.Schedule != "daily 09:00" || stt.Timezone != "Europe/Paris" {
		t.Errorf("state lacks the schedule and timezone: %+v", stt)
	}
	if len(rec.spawned) != 0 {
		t.Error("spawned before the slot")
	}
	ts, _ := sd.LoadTickState()
	if !ts.LastTickAt.Equal(now) {
		t.Errorf("tick.state = %+v", ts)
	}
}

func TestTick_reconcilesDeadRunningRun(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	if _, err := sd.StartRun(state.RunMeta{Slug: "a", StartedAt: now.Add(-time.Hour), Status: state.StatusRunning, PID: 1 << 30}); err != nil {
		t.Fatal(err)
	}
	mustTick(t, r)
	runs, _ := sd.ListRuns("a")
	if len(runs) != 1 || runs[0].Status != state.StatusInterrupted {
		t.Errorf("dead running run not reconciled: %+v", runs)
	}
	if len(rec.spawned) != 1 {
		t.Errorf("the slot must still launch after reconciliation: %v", rec.spawned)
	}
}

func TestResetState_andAfterSave(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, _, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	if err := r.ResetState(a); err != nil {
		t.Fatal(err)
	}
	if stt, _ := sd.LoadAutomationState("a"); !stt.NextAt.Equal(time.Date(2026, 12, 4, 9, 0, 0, 0, paris)) {
		t.Errorf("after ResetState next_at = %s, want 2026-12-04 09:00", stt.NextAt)
	}
	if stt, _ := sd.LoadAutomationState("a"); stt.Schedule != "daily 09:00" || stt.Timezone != "Europe/Paris" {
		t.Errorf("ResetState did not record the schedule and timezone: %+v", stt)
	}
	old := time.Date(2026, 12, 1, 9, 0, 0, 0, paris)
	mustSaveState(t, sd, a, old)
	renamed := a
	renamed.Name = "renommée"
	if err := r.AfterSave(a, renamed); err != nil {
		t.Fatal(err)
	}
	if stt, _ := sd.LoadAutomationState("a"); !stt.NextAt.Equal(old) {
		t.Error("AfterSave reset the state although schedule and timezone are unchanged")
	}
	moved := renamed
	moved.Schedule = "hourly"
	if err := r.AfterSave(renamed, moved); err != nil {
		t.Fatal(err)
	}
	if stt, _ := sd.LoadAutomationState("a"); !stt.NextAt.Equal(time.Date(2026, 12, 3, 10, 0, 0, 0, paris)) {
		t.Errorf("AfterSave did not reset for a new schedule: %s", stt.NextAt)
	}
}

func TestAfterSave_resetsOnTimezoneAndReEnable(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, _, _ := tickRunner(t, now)
	off := dailyAt("a", now)
	off.Enabled = false
	mustSave(t, st, off)
	old := time.Date(2026, 12, 1, 9, 0, 0, 0, paris)
	mustSaveState(t, sd, off, old)

	on := off
	on.Enabled = true
	if err := r.AfterSave(off, on); err != nil {
		t.Fatal(err)
	}
	if stt, _ := sd.LoadAutomationState("a"); !stt.NextAt.Equal(time.Date(2026, 12, 4, 9, 0, 0, 0, paris)) {
		t.Errorf("re-enabling did not reset next_at: %s, want 2026-12-04 09:00", stt.NextAt)
	}

	// Disabling leaves next_at alone.
	mustSaveState(t, sd, on, old)
	if err := r.AfterSave(on, off); err != nil {
		t.Fatal(err)
	}
	if stt, _ := sd.LoadAutomationState("a"); !stt.NextAt.Equal(old) {
		t.Errorf("disabling reset next_at: %s", stt.NextAt)
	}

	// 09:01 in Paris is 08:01 UTC: the next daily 09:00 UTC is the same day.
	utc := on
	utc.Timezone = "UTC"
	if err := r.AfterSave(on, utc); err != nil {
		t.Fatal(err)
	}
	if stt, _ := sd.LoadAutomationState("a"); !stt.NextAt.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("a new timezone did not reset next_at: %s, want 2026-12-03 09:00 UTC", stt.NextAt)
	}
}

func TestTick_dueWithinGraceLaunchesOnce(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	mustTick(t, r)
	if len(rec.spawned) != 1 || rec.spawned[0] != "a" {
		t.Errorf("spawned = %v", rec.spawned)
	}
	stt, _ := sd.LoadAutomationState("a")
	if !stt.NextAt.Equal(time.Date(2026, 12, 4, 9, 0, 0, 0, paris)) {
		t.Errorf("next_at = %s, want 2026-12-04 09:00", stt.NextAt)
	}
	// second tick the same minute: nothing more
	mustTick(t, r)
	if len(rec.spawned) != 1 {
		t.Errorf("spawned twice: %v", rec.spawned)
	}
}

func TestTick_beyondGraceRecordsMissed(t *testing.T) {
	now := time.Date(2026, 12, 3, 22, 0, 0, 0, paris) // 13 h after the 09:00 slot
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	mustTick(t, r)
	if len(rec.spawned) != 0 {
		t.Errorf("spawned beyond grace: %v", rec.spawned)
	}
	runs, _ := sd.ListRuns("a")
	if len(runs) != 1 || runs[0].Status != state.StatusMissed || runs[0].Trigger != state.TriggerSchedule {
		t.Errorf("runs = %+v", runs)
	}
	stt, _ := sd.LoadAutomationState("a")
	if !stt.NextAt.Equal(time.Date(2026, 12, 4, 9, 0, 0, 0, paris)) {
		t.Errorf("next_at = %s", stt.NextAt)
	}
}

func TestTick_graceZeroStillCatchesTheMinute(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 0, 30, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	a.GraceMinutes = 0
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	mustTick(t, r)
	if len(rec.spawned) != 1 {
		t.Errorf("30 s after the slot with grace 0: spawned = %v", rec.spawned)
	}
}

func TestTick_longSleepRecordsOneMissedAndAdvances(t *testing.T) {
	now := time.Date(2026, 12, 7, 9, 5, 0, 0, paris) // 4 days and 5 min after the slot
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	mustTick(t, r)
	if len(rec.spawned) != 0 {
		t.Errorf("spawned after 4 days with a 12 h grace: %v", rec.spawned)
	}
	// The whole sleep is one record, for the first slot missed.
	runs, _ := sd.ListRuns("a")
	if len(runs) != 1 || runs[0].Status != state.StatusMissed || runs[0].Trigger != state.TriggerSchedule ||
		!runs[0].StartedAt.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) || runs[0].Error != "manquée : 4 j de retard, délai 12 h" {
		t.Errorf("missed record = %+v", runs)
	}
	stt, _ := sd.LoadAutomationState("a")
	if !stt.NextAt.After(now) || !stt.NextAt.Equal(time.Date(2026, 12, 8, 9, 0, 0, 0, paris)) {
		t.Errorf("next_at = %s, want 2026-12-08 09:00", stt.NextAt)
	}
}

func TestTick_hourlySeveralSlotsDueLaunchesOnce(t *testing.T) {
	var buf bytes.Buffer
	now := time.Date(2026, 12, 3, 14, 5, 0, 0, paris) // five hourly slots overdue
	r, st, sd, rec, _ := tickRunner(t, now)
	r.Log = log.New(&buf, "", 0)
	a := dailyAt("a", now)
	a.Schedule = "hourly"
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	mustTick(t, r)
	if len(rec.spawned) != 1 || rec.spawned[0] != "a" {
		t.Errorf("spawned = %v, want exactly [a]", rec.spawned)
	}
	if runs, _ := sd.ListRuns("a"); len(runs) != 0 {
		t.Errorf("within grace, nothing is missed: %+v", runs)
	}
	stt, _ := sd.LoadAutomationState("a")
	if !stt.NextAt.Equal(time.Date(2026, 12, 3, 15, 0, 0, 0, paris)) {
		t.Errorf("next_at = %s, want 2026-12-03 15:00", stt.NextAt)
	}
	if want := "a: lancée (planifiée 09:00, 5 h 5 min de retard)"; !strings.Contains(buf.String(), want) {
		t.Errorf("log lacks %q:\n%s", want, buf.String())
	}
}

func TestTick_disabledIsSkipped(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	a.Enabled = false
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	mustTick(t, r)
	if len(rec.spawned) != 0 {
		t.Error("disabled automation spawned")
	}
	stt, _ := sd.LoadAutomationState("a")
	if !stt.NextAt.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) {
		t.Error("disabled automation's next_at moved")
	}
}

func TestTick_runningRunConsumesSlotWithoutSpawning(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	if _, err := sd.StartRun(state.RunMeta{Slug: "a", StartedAt: now, Status: state.StatusRunning, PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}
	mustTick(t, r)
	if len(rec.spawned) != 0 {
		t.Error("spawned while a run is in progress")
	}
	stt, _ := sd.LoadAutomationState("a")
	if !stt.NextAt.After(now) {
		t.Error("slot not consumed")
	}
}

func TestTick_brokenFileDoesNotBlockOthers(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	if err := os.WriteFile(filepath.Join(st.Dir, "broken.toml"), []byte("name = "), 0o644); err != nil {
		t.Fatal(err)
	}
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	if err := r.Tick(context.Background()); err != nil {
		t.Fatalf("tick must survive a broken file: %v", err)
	}
	if len(rec.spawned) != 1 {
		t.Errorf("healthy automation not spawned: %v", rec.spawned)
	}
}

// TestTick_unknownKeyDoesNotBlockOthers: a file holding an unknown key is a
// broken file to the clock — logged with its key, skipped — and the other
// automations still run.
func TestTick_unknownKeyDoesNotBlockOthers(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	typo := "name = \"Typo\"\nagent = \"command\"\ncommand = \"true\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\ntimeout_minute = 5\n"
	if err := os.WriteFile(filepath.Join(st.Dir, "typo.toml"), []byte(typo), 0o644); err != nil {
		t.Fatal(err)
	}
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	var buf bytes.Buffer
	r.Log = log.New(&buf, "", 0)
	if err := r.Tick(context.Background()); err != nil {
		t.Fatalf("tick must survive an unknown key: %v", err)
	}
	if len(rec.spawned) != 1 {
		t.Errorf("healthy automation not spawned: %v", rec.spawned)
	}
	if logOut := buf.String(); !strings.Contains(logOut, "fichier invalide: fichier « typo.toml »: fichier « typo »: clé inconnue « timeout_minute »") {
		t.Errorf("log = %q, want the file and the key named", logOut)
	}
}

func TestTick_defaultSpawnerDetaches(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, _, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	// The production spawner re-execs r.self. /bin/sh fails at once on
	// "execute: No such file or directory", which proves the tick did not
	// wait; re-executing the test binary would run the suite again.
	r.SetSelf("/bin/sh")
	r.SetSpawner(nil)
	start := time.Now()
	mustTick(t, r)
	if time.Since(start) > 5*time.Second {
		t.Error("tick waited on the spawned process")
	}
	if _, err := os.Stat(filepath.Join(sd.Root, "launchd.log")); err != nil {
		t.Errorf("launchd.log not created: %v", err)
	}
}

func TestTick_logLines(t *testing.T) {
	var buf bytes.Buffer
	slot := time.Date(2026, 12, 3, 9, 0, 0, 0, paris)
	r, st, sd, rec, clk := tickRunner(t, slot.Add(2*time.Minute))
	r.Log = log.New(&buf, "", 0)
	logged := func(want string) {
		t.Helper()
		if !strings.Contains(buf.String(), want) {
			t.Errorf("log lacks %q:\n%s", want, buf.String())
		}
		buf.Reset()
	}
	a := dailyAt("a", clk.t)
	mustSave(t, st, a)

	// A run in progress consumes the slot.
	mustSaveState(t, sd, a, slot)
	id, err := sd.StartRun(state.RunMeta{Slug: "a", StartedAt: clk.t, Status: state.StatusRunning, PID: os.Getpid()})
	if err != nil {
		t.Fatal(err)
	}
	mustTick(t, r)
	logged("a: exécution déjà en cours\n")

	// Two minutes late, within the 12 h grace.
	if err := sd.FinishRun("a", id, state.RunMeta{Slug: "a", StartedAt: clk.t, FinishedAt: clk.t, Status: state.StatusCompleted, PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}
	clk.t = time.Date(2026, 12, 4, 9, 2, 0, 0, paris)
	mustTick(t, r)
	logged("a: lancée (planifiée 09:00, 2 min de retard)\n")

	// Thirteen hours late: missed, the record says why.
	clk.t = time.Date(2026, 12, 5, 22, 0, 0, 0, paris)
	mustTick(t, r)
	logged("a: manquée (13 h de retard, délai 12 h)\n")
	runs, _ := sd.ListRuns("a")
	if len(runs) != 2 || runs[0].Status != state.StatusMissed || runs[0].Error != "manquée : 13 h de retard, délai 12 h" || !runs[0].StartedAt.Equal(time.Date(2026, 12, 5, 9, 0, 0, 0, paris)) {
		t.Errorf("missed record = %+v", runs)
	}
	if len(rec.spawned) != 1 {
		t.Errorf("spawned = %v", rec.spawned)
	}

	// A broken file is named in the log; the pass goes on.
	if err := os.WriteFile(filepath.Join(st.Dir, "broken.toml"), []byte("name = "), 0o644); err != nil {
		t.Fatal(err)
	}
	mustTick(t, r)
	logged("fichier invalide: fichier « broken.toml »")
}

func TestTick_stateWithoutNextAtStartsFromNow(t *testing.T) {
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Time{}) // a state file nobody filled: not a slot in year 1
	mustTick(t, r)
	stt, err := sd.LoadAutomationState("a")
	if err != nil || !stt.NextAt.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) {
		t.Errorf("state = %+v, %v", stt, err)
	}
	if runs, _ := sd.ListRuns("a"); len(runs) != 0 || len(rec.spawned) != 0 {
		t.Errorf("a zero next_at produced runs %+v and spawns %v", runs, rec.spawned)
	}
}

// A hand edit of schedule or timezone is not seen by AfterSave, which only
// follows the interface and enable/disable: the clock itself must treat the
// stored next_at as stale, so the new schedule starts from now instead of
// waiting for the old slot to pass (weekly sun 09:00 changed to hourly on a
// Thursday would otherwise wait until Sunday).
func TestTick_handEditedScheduleStartsFresh(t *testing.T) {
	now := time.Date(2026, 12, 3, 14, 5, 0, 0, paris) // a Thursday
	r, st, sd, rec, clk := tickRunner(t, now)
	a := dailyAt("a", now)
	a.Schedule = "hourly" // edited by hand after the clock computed the state
	mustSave(t, st, a)
	old := dailyAt("a", now)
	old.Schedule = "weekly sun 09:00"
	mustSaveState(t, sd, old, time.Date(2026, 12, 6, 9, 0, 0, 0, paris)) // next Sunday: long due to wait
	mustTick(t, r)
	stt, err := sd.LoadAutomationState("a")
	if err != nil || !stt.NextAt.Equal(time.Date(2026, 12, 3, 15, 0, 0, 0, paris)) {
		t.Errorf("state = %+v, %v; want the first occurrence from now", stt, err)
	}
	if stt.Schedule != "hourly" || stt.Timezone != "Europe/Paris" {
		t.Errorf("state not rewritten for the new schedule: %+v", stt)
	}
	if len(rec.spawned) != 0 {
		t.Errorf("a fresh state launched: %v", rec.spawned)
	}
	if runs, _ := sd.ListRuns("a"); len(runs) != 0 {
		t.Errorf("a fresh state recorded runs: %+v", runs)
	}
	// From there the clock is ordinary: the next slot launches.
	clk.t = time.Date(2026, 12, 3, 15, 0, 0, 0, paris)
	mustTick(t, r)
	if len(rec.spawned) != 1 {
		t.Errorf("spawned = %v, want the 15:00 slot", rec.spawned)
	}
}

// A new timezone makes the state stale like a new schedule does; so does a
// state file written before the two fields existed, which says nothing
// about what next_at was computed for.
func TestTick_staleStateOnTimezoneChangeAndOldFile(t *testing.T) {
	now := time.Date(2026, 12, 3, 8, 30, 0, 0, paris)
	r, st, sd, rec, _ := tickRunner(t, now)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	moved := a
	moved.Timezone = "UTC"
	mustSaveState(t, sd, moved, time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC))
	mustTick(t, r)
	if stt, _ := sd.LoadAutomationState("a"); !stt.NextAt.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) {
		t.Errorf("next_at after a timezone change = %s, want the first occurrence in Paris", stt.NextAt)
	}
	if len(rec.spawned) != 0 {
		t.Errorf("spawned = %v", rec.spawned)
	}

	// An old state.json: next_at only.
	oldFile := `{"next_at": "2026-12-01T09:00:00+01:00"}` + "\n"
	if err := os.WriteFile(filepath.Join(sd.Root, "a", "state.json"), []byte(oldFile), 0o644); err != nil {
		t.Fatal(err)
	}
	mustTick(t, r)
	stt, err := sd.LoadAutomationState("a")
	if err != nil || !stt.NextAt.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) || stt.Schedule != "daily 09:00" {
		t.Errorf("state after an old file = %+v, %v; want a fresh one", stt, err)
	}
	if runs, _ := sd.ListRuns("a"); len(runs) != 0 {
		t.Errorf("the old next_at was recorded as missed: %+v", runs)
	}
}

// A slot recorded as missed announces itself: when it was due, how late the
// clock is, and the catch-up window it exceeded. The notification follows
// the record.
func TestTick_missedSlotNotifies(t *testing.T) {
	slot := time.Date(2026, 12, 3, 9, 0, 0, 0, paris)
	cases := map[string]struct {
		now     time.Time
		grace   int
		message string
	}{
		"hours late":   {time.Date(2026, 12, 3, 22, 0, 0, 0, paris), 720, "prévue le 03/12 à 09:00 · 13 h de retard, délai de rattrapage 12 h"},
		"minutes late": {time.Date(2026, 12, 3, 14, 5, 0, 0, paris), 60, "prévue le 03/12 à 09:00 · 5 h 5 min de retard, délai de rattrapage 1 h"},
	}
	for name, tc := range cases {
		r, st, sd, _, _ := tickRunner(t, tc.now)
		nf := &fakeNotifier{}
		r.SetNotifier(nf)
		a := dailyAt("a", tc.now)
		a.GraceMinutes = tc.grace
		mustSave(t, st, a)
		mustSaveState(t, sd, a, slot)
		mustTick(t, r)
		want := []notify.Notification{{Title: "a", Subtitle: "⊘ créneau manqué", Message: tc.message}}
		if !reflect.DeepEqual(nf.posted, want) {
			t.Errorf("%s: posted =\n%+v\nwant\n%+v", name, nf.posted, want)
		}
	}
}

// The tick announces missed slots only: a slot it launches is the start of
// a run, whose own banners follow from the run.
func TestTick_launchedSlotDoesNotNotify(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 1, 0, 0, paris)
	r, st, sd, _, _ := tickRunner(t, now)
	nf := &fakeNotifier{}
	r.SetNotifier(nf)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	mustTick(t, r)
	if len(nf.posted) != 0 {
		t.Errorf("a launched slot posted %+v", nf.posted)
	}
}

// The banner follows the record: a missed slot that could not be recorded
// does not announce itself. The runs directory is read-only here, so the
// record cannot be created.
func TestTick_missedSlotNotifiesOnlyOnceRecorded(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes through a read-only directory")
	}
	now := time.Date(2026, 12, 3, 22, 0, 0, 0, paris) // 13 h after the slot
	r, st, sd, _, _ := tickRunner(t, now)
	nf := &fakeNotifier{}
	r.SetNotifier(nf)
	a := dailyAt("a", now)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	runs := filepath.Join(sd.Root, "a", "runs")
	if err := os.MkdirAll(runs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(runs, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(runs, 0o755) })
	mustTick(t, r)
	if len(nf.posted) != 0 {
		t.Errorf("a slot that was not recorded posted %+v", nf.posted)
	}
}

// A missing registry folder is an empty setup for the clock too: tick saves
// tick.state, logs no broken files, spawns nothing, and returns nil.
func TestTick_missingFolderRunsNothing(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, paris)
	clk := &mutableClock{t: now}
	st := registry.Store{Dir: filepath.Join(t.TempDir(), "absent")}
	sd := state.Dir{Root: t.TempDir()}
	r := runner.New(st, sd, clk)
	rec := &recorder{}
	r.SetSpawner(rec)
	var buf bytes.Buffer
	r.Log = log.New(&buf, "", 0)
	if err := r.Tick(context.Background()); err != nil {
		t.Fatalf("tick on missing registry = %v, want nil", err)
	}
	if len(rec.spawned) != 0 {
		t.Errorf("spawned = %v, want none", rec.spawned)
	}
	if buf.Len() != 0 {
		t.Errorf("log = %q, want empty", buf.String())
	}
	ts, err := sd.LoadTickState()
	if err != nil || !ts.LastTickAt.Equal(now) {
		t.Errorf("tick.state = %+v, %v; want %s", ts, err, now)
	}
}

type fakePowerChecker struct {
	calls  int
	closed bool
	err    error
}

func (f *fakePowerChecker) LidClosedOnBattery(context.Context) (bool, error) {
	f.calls++
	return f.closed, f.err
}

func TestTick_defersClosedLidBatteryWithoutConsumingNextAtAndCatchesUp(t *testing.T) {
	slot := time.Date(2026, 12, 4, 9, 0, 0, 0, paris)
	r, st, sd, rec, clk := tickRunner(t, time.Date(2026, 12, 4, 9, 45, 0, 0, paris))
	var logBuf bytes.Buffer
	r.Log = log.New(&logBuf, "", 0)
	pc := &fakePowerChecker{closed: true}
	r.SetPowerChecker(pc)
	if r.PowerChecker() != pc {
		t.Fatalf("PowerChecker() mismatch")
	}

	a := dailyAt("a", clk.t)
	a.Caffeinate = true
	mustSave(t, st, a)
	mustSaveState(t, sd, a, slot)

	mustTick(t, r)
	if len(rec.spawned) != 0 {
		t.Fatalf("spawned = %v while lid closed on battery, want none", rec.spawned)
	}
	if stt, err := sd.LoadAutomationState("a"); err != nil || !stt.NextAt.Equal(slot) {
		t.Errorf("next_at = %+v, err = %v; want unchanged %s", stt, err, slot)
	}
	if runs, err := sd.ListRuns("a"); err != nil || len(runs) != 0 {
		t.Errorf("runs = %+v, %v; want none", runs, err)
	}
	if got, want := logBuf.String(), "a: reportée (capot fermé sur batterie, planifiée 09:00)\n"; got != want {
		t.Errorf("log = %q, want %q", got, want)
	}

	// Lid opens later, still within 12 h grace: catches up and advances next_at.
	pc.closed = false
	clk.t = time.Date(2026, 12, 4, 14, 24, 0, 0, paris)
	mustTick(t, r)
	if !reflect.DeepEqual(rec.spawned, []string{"a"}) {
		t.Fatalf("spawned after wake = %v, want [a]", rec.spawned)
	}
	wantNext := time.Date(2026, 12, 5, 9, 0, 0, 0, paris)
	if stt, err := sd.LoadAutomationState("a"); err != nil || !stt.NextAt.Equal(wantNext) {
		t.Errorf("next_at after catch-up = %+v, %v; want %s", stt, err, wantNext)
	}
}

func TestTick_deferredSlotBecomesMissedOnceGraceExpires(t *testing.T) {
	slot := time.Date(2026, 12, 4, 9, 0, 0, 0, paris)
	r, st, sd, rec, clk := tickRunner(t, time.Date(2026, 12, 4, 21, 5, 0, 0, paris))
	pc := &fakePowerChecker{closed: true}
	r.SetPowerChecker(pc)
	a := dailyAt("a", clk.t)
	a.Caffeinate = true
	mustSave(t, st, a)
	mustSaveState(t, sd, a, slot)

	mustTick(t, r)
	if len(rec.spawned) != 0 {
		t.Errorf("spawned = %v, want none", rec.spawned)
	}
	if pc.calls != 0 {
		t.Errorf("power checker calls = %d, want 0 past grace", pc.calls)
	}
	runs, err := sd.ListRuns("a")
	if err != nil || len(runs) != 1 || runs[0].Status != state.StatusMissed {
		t.Errorf("runs = %+v, %v; want 1 missed run", runs, err)
	}
	wantNext := time.Date(2026, 12, 5, 9, 0, 0, 0, paris)
	if stt, err := sd.LoadAutomationState("a"); err != nil || !stt.NextAt.Equal(wantNext) {
		t.Errorf("next_at = %+v, %v; want %s", stt, err, wantNext)
	}
}

func TestTick_caffeinateFalseRunsEvenWhenLidClosedOnBattery(t *testing.T) {
	slot := time.Date(2026, 12, 4, 9, 0, 0, 0, paris)
	r, st, sd, rec, clk := tickRunner(t, time.Date(2026, 12, 4, 9, 5, 0, 0, paris))
	pc := &fakePowerChecker{closed: true}
	r.SetPowerChecker(pc)
	a := dailyAt("a", clk.t)
	a.Caffeinate = false
	mustSave(t, st, a)
	mustSaveState(t, sd, a, slot)

	mustTick(t, r)
	if !reflect.DeepEqual(rec.spawned, []string{"a"}) {
		t.Errorf("spawned = %v, want [a]", rec.spawned)
	}
	if pc.calls != 0 {
		t.Errorf("power checker calls = %d, want 0 for caffeinate=false", pc.calls)
	}
}

func TestTick_cachesPowerCheckAcrossMultipleDueAutomations(t *testing.T) {
	slot := time.Date(2026, 12, 4, 9, 0, 0, 0, paris)
	r, st, sd, rec, clk := tickRunner(t, time.Date(2026, 12, 4, 8, 55, 0, 0, paris))
	pc := &fakePowerChecker{closed: true}
	r.SetPowerChecker(pc)
	for _, slug := range []string{"a", "b"} {
		a := dailyAt(slug, clk.t)
		a.Caffeinate = true
		mustSave(t, st, a)
		mustSaveState(t, sd, a, slot)
	}

	// Nothing due yet: zero probes.
	mustTick(t, r)
	if pc.calls != 0 {
		t.Fatalf("power checker calls before due = %d, want 0", pc.calls)
	}

	// Both due at once: single cached probe defers both.
	clk.t = time.Date(2026, 12, 4, 9, 1, 0, 0, paris)
	mustTick(t, r)
	if pc.calls != 1 {
		t.Errorf("power checker calls = %d, want 1", pc.calls)
	}
	if len(rec.spawned) != 0 {
		t.Errorf("spawned = %v, want none", rec.spawned)
	}
}

func TestTick_powerCheckErrorFailsOpenAndLogsOnce(t *testing.T) {
	slot := time.Date(2026, 12, 4, 9, 0, 0, 0, paris)
	r, st, sd, rec, clk := tickRunner(t, time.Date(2026, 12, 4, 9, 1, 0, 0, paris))
	var logBuf bytes.Buffer
	r.Log = log.New(&logBuf, "", 0)
	pc := &fakePowerChecker{closed: false, err: errors.New("pmset a échoué")}
	r.SetPowerChecker(pc)
	for _, slug := range []string{"a", "b"} {
		a := dailyAt(slug, clk.t)
		a.Caffeinate = true
		mustSave(t, st, a)
		mustSaveState(t, sd, a, slot)
	}

	mustTick(t, r)
	if !reflect.DeepEqual(rec.spawned, []string{"a", "b"}) {
		t.Errorf("spawned = %v, want [a b]", rec.spawned)
	}
	if pc.calls != 1 {
		t.Errorf("power checker calls = %d, want 1", pc.calls)
	}
	if n := strings.Count(logBuf.String(), "vérification alimentation impossible (pmset a échoué)"); n != 1 {
		t.Errorf("probe error logged %d times, want 1:\n%s", n, logBuf.String())
	}
}

func TestAfterSave_changingCaffeinateKeepsNextAt(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, paris)
	r, _, sd, _, _ := tickRunner(t, now)
	old := dailyAt("a", now)
	old.Caffeinate = true
	pinned := time.Date(2026, 12, 3, 9, 0, 0, 0, paris)
	mustSaveState(t, sd, old, pinned)

	updated := old
	updated.Caffeinate = false
	if err := r.AfterSave(old, updated); err != nil {
		t.Fatal(err)
	}
	if stt, err := sd.LoadAutomationState("a"); err != nil || !stt.NextAt.Equal(pinned) {
		t.Errorf("next_at = %+v, %v; want unchanged %s", stt, err, pinned)
	}
}
