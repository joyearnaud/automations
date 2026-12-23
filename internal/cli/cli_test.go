package cli_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/cli"
	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/power"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

var paris, _ = time.LoadLocation("Europe/Paris")

// runIDRE matches a run directory name, with or without its same-second suffix.
var runIDRE = regexp.MustCompile(`^\d{8}T\d{6}(-\d+)?$`)

func freshDirs(t *testing.T) (registry.Store, state.Dir) {
	t.Helper()
	prevInh, prevChk, prevNtf := cli.NewInhibitor, cli.NewPowerChecker, cli.NewNotifier
	cli.NewInhibitor = func() power.Inhibitor { return nil }
	cli.NewPowerChecker = func() power.Checker { return nil }
	cli.NewNotifier = func() notify.Notifier { return &spyNotifier{} }
	t.Cleanup(func() {
		cli.NewInhibitor, cli.NewPowerChecker, cli.NewNotifier = prevInh, prevChk, prevNtf
	})
	cfgDir := t.TempDir()
	t.Setenv("AUTOMATIONS_CONFIG_DIR", cfgDir)
	root := t.TempDir()
	t.Setenv("AUTOMATIONS_STATE_DIR", root)
	return registry.Store{Dir: cfgDir}, state.Dir{Root: root}
}

func okAutomation(t *testing.T, slug, command string) registry.Automation {
	t.Helper()
	return registry.Automation{
		Slug:                   slug,
		Name:                   "Ok",
		Enabled:                true,
		Agent:                  "command",
		Command:                command,
		Cwd:                    t.TempDir(),
		Schedule:               "hourly",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Caffeinate:             true,
		Prompt:                 "p",
	}
}

// okCommand returns an enabled command automation whose report is
// "all is well"; mustSave it under slug.
func okCommand(t *testing.T, slug string) registry.Automation {
	t.Helper()
	return okAutomation(t, slug, "printf 'all is well'")
}

func mustSave(t *testing.T, st registry.Store, a registry.Automation) {
	t.Helper()
	if err := st.Save(a); err != nil {
		t.Fatal(err)
	}
}

func mustSaveState(t *testing.T, sd state.Dir, slug string, nextAt time.Time) {
	t.Helper()
	if err := sd.SaveAutomationState(slug, state.AutomationState{NextAt: nextAt}); err != nil {
		t.Fatal(err)
	}
}

// recordRun writes one run of m.Slug that already ended with m's status, so
// the display commands find a history without running anything (StartRun
// alone leaves a running meta on disk).
func recordRun(t *testing.T, sd state.Dir, m state.RunMeta) {
	t.Helper()
	id, err := sd.StartRun(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := sd.FinishRun(m.Slug, id, m); err != nil {
		t.Fatal(err)
	}
}

func TestRun_executeSubcommand(t *testing.T) {
	st, _ := freshDirs(t)
	for slug, command := range map[string]string{"ok": "printf 'all is well'", "empty": "true"} {
		if err := st.Save(okAutomation(t, slug, command)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"execute", "ok", "--trigger", "manual"}, &out, &errb); code != 0 {
		t.Errorf("exit = %d, stderr = %q", code, errb.String())
	}
	if code := cli.Run([]string{"execute", "absent"}, &out, &errb); code != 1 {
		t.Errorf("unknown slug exit = %d", code)
	}
	if code := cli.Run([]string{"execute", "ok", "--trigger", "bogus"}, &out, &errb); code != 1 {
		t.Errorf("bogus trigger exit = %d", code)
	}
	if code := cli.Run([]string{"execute", "empty"}, &out, &errb); code != 1 {
		t.Errorf("failed run with exit 0 must exit 1, got %d (stderr = %q)", code, errb.String())
	}
}

func TestRun_usage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"unknown"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "Usage") {
		t.Errorf("exit = %d, stderr = %q", code, errb.String())
	}
	errb.Reset()
	if code := cli.Run([]string{"execute"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "Usage") {
		t.Errorf("execute without slug: exit = %d, stderr = %q", code, errb.String())
	}
	errb.Reset()
	if code := cli.Run([]string{"tick", "extra"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "tick") {
		t.Errorf("tick with an argument: exit = %d, stderr = %q", code, errb.String())
	}

	// Every wrong arity prints the usage and nothing else; no argument at all
	// opens the interface (TestRun_noArgsOpensTheInterface).
	for _, args := range [][]string{
		{"help"}, {"list", "extra"}, {"run"}, {"run", "a", "b"}, {"runs"},
		{"report"}, {"report", "a", "b", "c"}, {"enable"}, {"disable", "a", "b"},
		{"install", "x"}, {"uninstall", "x"}, {"version", "x"}, {"notify", "x"},
	} {
		errb.Reset()
		if code := cli.Run(args, &out, &errb); code != 2 || !strings.Contains(errb.String(), "Usage") {
			t.Errorf("%v: exit = %d, stderr = %q", args, code, errb.String())
		}
	}
	for _, name := range []string{"list", "run", "runs", "report", "enable", "disable", "install", "uninstall", "version", "notify", "execute", "tick"} {
		if !strings.Contains(errb.String(), "\n  "+name+" ") {
			t.Errorf("usage does not list %q:\n%s", name, errb.String())
		}
	}
	if out.Len() != 0 {
		t.Errorf("usage wrote on stdout: %q", out.String())
	}
}

// TestRun_upgradeIsUnknown: the subcommand was removed in v0.2.0; the
// dispatcher treats it like any unknown command.
func TestRun_upgradeIsUnknown(t *testing.T) {
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"upgrade"}, &out, &errb); code != 2 || !strings.HasPrefix(errb.String(), "Usage: automation <command> [arguments]") {
		t.Errorf("upgrade: exit = %d, stderr = %q", code, errb.String())
	}
}

// TestRun_version: the subcommand prints one line naming the version of the
// binary that runs it, whatever go test stamped into the test binary, and
// writes nothing on stderr.
func TestRun_version(t *testing.T) {
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"version"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("version = %d, stderr = %q", code, errb.String())
	}
	if line := out.String(); !strings.HasPrefix(line, "automation ") || strings.Count(line, "\n") != 1 || !strings.HasSuffix(line, "\n") {
		t.Errorf("version output = %q, want one line \"automation <version>\"", line)
	}
}

func TestRun_noArgsOpensTheInterface(t *testing.T) {
	st, sd := freshDirs(t)
	mustSave(t, st, backup())
	original := cli.OpenTUI
	t.Cleanup(func() { cli.OpenTUI = original })
	var opened int
	var gotSt registry.Store
	var gotSd state.Dir
	var gotLang i18n.Language
	cli.OpenTUI = func(_ context.Context, s registry.Store, d state.Dir, lang i18n.Language) error {
		opened++
		gotSt, gotSd, gotLang = s, d, lang
		return nil
	}
	var out, errb bytes.Buffer
	if code := cli.Run(nil, &out, &errb); code != 0 || opened != 1 || out.Len() != 0 || errb.Len() != 0 {
		t.Errorf("no args: exit = %d, opened %d, stdout = %q, stderr = %q", code, opened, out.String(), errb.String())
	}
	if gotSt.Dir != st.Dir || gotSd.Root != sd.Root {
		t.Errorf("interface opened on %q / %q, want the production registry and state", gotSt.Dir, gotSd.Root)
	}
	// TestMain pins the language to English, so the interface opens in it.
	if gotLang != i18n.English {
		t.Errorf("interface language = %q, want en", gotLang)
	}
	cli.OpenTUI = func(context.Context, registry.Store, state.Dir, i18n.Language) error {
		return errors.New("cannot open the interface")
	}
	if code := cli.Run([]string{}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "cannot open the interface") {
		t.Errorf("failed interface: exit = %d, stderr = %q", code, errb.String())
	}
}

func TestRunsAndReport(t *testing.T) {
	st, _ := freshDirs(t)
	mustSave(t, st, okCommand(t, "demo")) // command: printf 'all is well'
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"run", "demo"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if out.String() != "all is well" {
		t.Errorf("run output = %q", out.String())
	}
	out.Reset()
	if code := cli.Run([]string{"runs", "demo"}, &out, &errb); code != 0 {
		t.Fatalf("runs exit = %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "completed  manual") {
		t.Errorf("runs output = %q", out.String())
	}
	// One line of five cells: id, status, trigger, duration, mark.
	line := strings.TrimSuffix(out.String(), "\n")
	cells := strings.Split(line, "  ")
	if strings.Count(out.String(), "\n") != 1 || len(cells) != 5 || !runIDRE.MatchString(cells[0]) || cells[1] != "completed" || cells[2] != "manual" || cells[4] != "✓" {
		t.Errorf("runs line = %q", out.String())
	}
	out.Reset()
	if code := cli.Run([]string{"report", "demo"}, &out, &errb); code != 0 {
		t.Fatalf("report exit = %d: %s", code, errb.String())
	}
	if out.String() != "all is well" {
		t.Errorf("report = %q", out.String())
	}
	out.Reset()
	errb.Reset()
	if code := cli.Run([]string{"report", "demo", "20990101T000000"}, &out, &errb); code != 1 {
		t.Errorf("unknown run id exit = %d", code)
	}
	if out.Len() != 0 || errb.Len() == 0 {
		t.Errorf("unknown run id: stdout = %q, stderr = %q", out.String(), errb.String())
	}
	out.Reset()
	if code := cli.Run([]string{"report", "never-run"}, &out, &errb); code != 1 || out.Len() != 0 {
		t.Errorf("no run at all: exit = %d, stdout = %q", code, out.String())
	}
}

func TestRun_reportsFailure(t *testing.T) {
	st, _ := freshDirs(t)
	a := okCommand(t, "empty")
	a.Command = "true" // exit 0 but an empty report: failed
	mustSave(t, st, a)
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"run", "empty"}, &out, &errb); code != 1 {
		t.Errorf("empty report exit = %d, stderr = %q", code, errb.String())
	}
	if out.Len() != 0 || !strings.Contains(errb.String(), "empty report") {
		t.Errorf("empty report: stdout = %q, stderr = %q", out.String(), errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := cli.Run([]string{"run", "absent"}, &out, &errb); code != 1 || out.Len() != 0 || errb.Len() == 0 {
		t.Errorf("unknown slug: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
}

func TestRun_exitsWithTheRunsCode(t *testing.T) {
	st, _ := freshDirs(t)
	a := okCommand(t, "code3")
	a.Command = "echo partial; exit 3"
	mustSave(t, st, a)
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"run", "code3"}, &out, &errb); code != 3 {
		t.Errorf("exit = %d, want the run's code (stderr = %q)", code, errb.String())
	}
	if out.String() != "partial\n" {
		t.Errorf("report = %q, want what the run wrote before failing", out.String())
	}
	if !strings.Contains(errb.String(), "exit code 3") {
		t.Errorf("stderr = %q, want the failure named", errb.String())
	}
}

// ctrl+c interrupts a foreground run instead of killing the process: the
// run is recorded as interrupted, its error goes to stderr and run exits
// 130, the shell's code for a death by SIGINT.
func TestRun_interruptedExits130(t *testing.T) {
	st, sd := freshDirs(t)
	marker := filepath.Join(t.TempDir(), "started")
	mustSave(t, st, okAutomation(t, "long", "touch '"+marker+"'; sleep 30"))
	// SIGINT must never kill the test binary, whatever the timing: once the
	// agent has started, the signal also reaches the handler run installed.
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt)
	defer signal.Stop(interrupted)
	var out, errb bytes.Buffer
	done := make(chan int, 1)
	go func() { done <- cli.Run([]string{"run", "long"}, &out, &errb) }()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the agent never started")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	if code := <-done; code != 130 {
		t.Errorf("exit = %d, stderr = %q", code, errb.String())
	}
	if !strings.Contains(errb.String(), "cancelled") || out.Len() != 0 {
		t.Errorf("stdout = %q, stderr = %q; want the interruption named on stderr only", out.String(), errb.String())
	}
	runs, err := sd.ListRuns("long")
	if err != nil || len(runs) != 1 || runs[0].Status != state.StatusInterrupted {
		t.Errorf("runs = %+v, %v", runs, err)
	}
}

func TestEnableDisable(t *testing.T) {
	st, _ := freshDirs(t)
	mustSave(t, st, backup())
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"disable", "backup"}, &out, &errb); code != 0 {
		t.Fatalf("disable exit = %d: %s", code, errb.String())
	}
	if out.String() != "backup disabled\n" {
		t.Errorf("disable output = %q", out.String())
	}
	if a, err := st.Load("backup"); err != nil || a.Enabled {
		t.Errorf("still enabled: %+v, %v", a, err)
	}
	out.Reset()
	if code := cli.Run([]string{"enable", "backup"}, &out, &errb); code != 0 {
		t.Fatalf("enable exit = %d: %s", code, errb.String())
	}
	if out.String() != "backup enabled\n" {
		t.Errorf("enable output = %q", out.String())
	}
	if a, err := st.Load("backup"); err != nil || !a.Enabled {
		t.Errorf("not re-enabled: %+v, %v", a, err)
	}
	out.Reset()
	errb.Reset()
	if code := cli.Run([]string{"disable", "absent"}, &out, &errb); code != 1 || out.Len() != 0 || errb.Len() == 0 {
		t.Errorf("unknown slug: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
}

func TestEnable_resetsNextAt(t *testing.T) {
	st, sd := freshDirs(t)
	a := backup()
	a.Enabled = false
	mustSave(t, st, a)
	mustSaveState(t, sd, "backup", time.Date(2026, 11, 1, 9, 0, 0, 0, paris))
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"enable", "backup"}, &out, &errb); code != 0 {
		t.Fatalf("enable exit = %d: %s", code, errb.String())
	}
	stt, err := sd.LoadAutomationState("backup")
	if err != nil || stt.NextAt.Before(time.Now().Add(-time.Minute)) {
		t.Errorf("enable did not reset next_at: %s (%v)", stt.NextAt, err)
	}
}

func TestDisable_keepsNextAt(t *testing.T) {
	st, sd := freshDirs(t)
	mustSave(t, st, backup())
	nextAt := time.Date(2026, 12, 8, 9, 0, 0, 0, paris)
	mustSaveState(t, sd, "backup", nextAt)
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"disable", "backup"}, &out, &errb); code != 0 {
		t.Fatalf("disable exit = %d: %s", code, errb.String())
	}
	if stt, err := sd.LoadAutomationState("backup"); err != nil || !stt.NextAt.Equal(nextAt) {
		t.Errorf("disable moved next_at: %s (%v)", stt.NextAt, err)
	}
}

func TestRun_tick(t *testing.T) {
	st, sd := freshDirs(t)
	// No state yet: the tick only registers the next slot, nothing is due,
	// so nothing is spawned (the production spawner would re-exec the test
	// binary).
	if err := st.Save(okAutomation(t, "hourly", "true")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(st.Dir, "broken.toml"), []byte("name = "), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"tick"}, &out, &errb); code != 0 {
		t.Errorf("tick with a broken file must exit 0, got %d", code)
	}
	if out.String() != "" {
		t.Errorf("tick wrote on stdout: %q", out.String())
	}
	// The tick's log goes to stderr, where launchd keeps it.
	if logOut := errb.String(); !strings.Contains(logOut, "invalid file") || !strings.Contains(logOut, "broken.toml") {
		t.Errorf("tick log = %q, want the broken file named", logOut)
	}
	ts, err := sd.LoadTickState()
	if err != nil || ts.LastTickAt.After(time.Now()) || time.Since(ts.LastTickAt) > time.Minute {
		t.Errorf("tick.state = %+v, %v", ts, err)
	}
	stt, err := sd.LoadAutomationState("hourly")
	if err != nil || !stt.NextAt.After(time.Now()) {
		t.Errorf("state.json = %+v, %v", stt, err)
	}

	// A missing registry folder is an empty setup: tick exits 0 silently.
	t.Setenv("AUTOMATIONS_CONFIG_DIR", filepath.Join(t.TempDir(), "absent"))
	errb.Reset()
	if code := cli.Run([]string{"tick"}, &out, &errb); code != 0 || out.Len() != 0 || errb.Len() != 0 {
		t.Errorf("missing registry: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}

	// A registry that cannot be read at all is the only fatal error.
	notDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(notDir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AUTOMATIONS_CONFIG_DIR", notDir)
	errb.Reset()
	if code := cli.Run([]string{"tick"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "cannot read the directory") {
		t.Errorf("unreadable registry: exit = %d, stderr = %q", code, errb.String())
	}
}

type spyInhibitor struct {
	acquired int
	released int
}

func (s *spyInhibitor) Acquire(context.Context, int) (func(), error) {
	s.acquired++
	return func() { s.released++ }, nil
}

type spyPowerChecker struct {
	calls  int
	closed bool
}

func (s *spyPowerChecker) LidClosedOnBattery(context.Context) (bool, error) {
	s.calls++
	return s.closed, nil
}

func TestRun_wiresPowerInhibitorAndChecker(t *testing.T) {
	st, sd := freshDirs(t)
	inh := &spyInhibitor{}
	chk := &spyPowerChecker{closed: true}
	cli.NewInhibitor = func() power.Inhibitor { return inh }
	cli.NewPowerChecker = func() power.Checker { return chk }

	a := okCommand(t, "ok")
	mustSave(t, st, a)

	var out, errb bytes.Buffer
	if code := cli.Run([]string{"execute", "ok", "--trigger", "manual"}, &out, &errb); code != 0 {
		t.Fatalf("execute exit = %d, stderr = %q", code, errb.String())
	}
	if inh.acquired != 1 || inh.released != 1 {
		t.Errorf("inhibitor acquired=%d released=%d, want 1/1", inh.acquired, inh.released)
	}

	due := time.Now().Add(-5 * time.Minute).Truncate(time.Second)
	if err := sd.SaveAutomationState("ok", state.AutomationState{
		NextAt:   due,
		Schedule: a.Schedule,
		Timezone: a.Timezone,
	}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := cli.Run([]string{"tick"}, &out, &errb); code != 0 {
		t.Fatalf("tick exit = %d, stderr = %q", code, errb.String())
	}
	if chk.calls != 1 {
		t.Errorf("checker calls = %d, want 1", chk.calls)
	}
	if !strings.Contains(errb.String(), "deferred (lid closed on battery") {
		t.Errorf("tick stderr = %q, want battery deferral log", errb.String())
	}
	if stt, err := sd.LoadAutomationState("ok"); err != nil || !stt.NextAt.Equal(due) {
		t.Errorf("next_at = %+v, err = %v; want unchanged %s", stt, err, due)
	}
}

// prune deletes old runs by count or by age, never the latest one, prints
// each deleted id, and rejects a missing slug, both flags or neither on
// usage with exit 2.
func TestRun_prune(t *testing.T) {
	_, sd := freshDirs(t)
	now := time.Now().In(paris)
	recordRun(t, sd, state.RunMeta{Slug: "backup", StartedAt: now.Add(-70 * time.Hour), Status: state.StatusCompleted})
	recordRun(t, sd, state.RunMeta{Slug: "backup", StartedAt: now.Add(-48 * time.Hour), Status: state.StatusCompleted})
	recordRun(t, sd, state.RunMeta{Slug: "backup", StartedAt: now.Add(-24 * time.Hour), Status: state.StatusCompleted})

	var out, errb bytes.Buffer
	if code := cli.Run([]string{"prune", "backup", "--older-than", "3"}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != "" {
		t.Errorf("older-than 3: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	out.Reset()
	if code := cli.Run([]string{"prune", "backup", "--keep", "2"}, &out, &errb); code != 0 || strings.Count(strings.TrimSpace(out.String()), "\n") != 0 {
		t.Errorf("keep 2: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	runs, err := sd.ListRuns("backup")
	if err != nil || len(runs) != 2 {
		t.Fatalf("after keep 2: %d runs, err %v", len(runs), err)
	}
	// Keep 1 leaves the newest; --older-than never removes it either.
	out.Reset()
	if code := cli.Run([]string{"prune", "backup", "--keep", "1"}, &out, &errb); code != 0 {
		t.Errorf("keep 1: exit = %d, stderr = %q", code, errb.String())
	}
	runs, _ = sd.ListRuns("backup")
	if len(runs) != 1 {
		t.Fatalf("after keep 1: %d runs", len(runs))
	}
	out.Reset()
	if code := cli.Run([]string{"prune", "backup", "--older-than", "1"}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != "" {
		t.Errorf("older-than 1 on the latest run: exit = %d, stdout = %q", code, out.String())
	}
	if runs, _ = sd.ListRuns("backup"); len(runs) != 1 {
		t.Errorf("the latest run was deleted")
	}
	for _, args := range [][]string{
		{"prune"},
		{"prune", "backup"},
		{"prune", "backup", "--keep", "0"},
		{"prune", "backup", "--keep", "2", "--older-than", "3"},
		{"prune", "backup", "--unknown", "2"},
	} {
		errb.Reset()
		if code := cli.Run(args, &out, &errb); code != 2 {
			t.Errorf("%v: exit = %d, want 2", args, code)
		}
	}
}
