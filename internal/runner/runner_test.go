package runner_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/agent"
	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
)

type fakeClock struct{ t time.Time }

func (c fakeClock) Now() time.Time { return c.t }

func newTestRunner(t *testing.T) (*runner.Runner, registry.Store, state.Dir) {
	t.Helper()
	st := registry.Store{Dir: t.TempDir()}
	sd := state.Dir{Root: t.TempDir()}
	// 09:00 UTC is 10:00 in Europe/Paris: the run id must follow the automation's timezone.
	r := runner.New(st, sd, fakeClock{t: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)})
	r.SetTimeoutUnit(20 * time.Millisecond)
	return r, st, sd
}

func commandAutomation(t *testing.T, slug, command string) registry.Automation {
	t.Helper()
	return registry.Automation{
		Slug:                   slug,
		Name:                   "Fake " + slug,
		Enabled:                true,
		Agent:                  "command",
		Command:                command,
		Cwd:                    t.TempDir(),
		Schedule:               "hourly",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "do it",
	}
}

func mustSave(t *testing.T, st registry.Store, a registry.Automation) {
	t.Helper()
	if err := st.Save(a); err != nil {
		t.Fatal(err)
	}
}

func TestExecute_completed(t *testing.T) {
	r, st, sd := newTestRunner(t)
	mustSave(t, st, commandAutomation(t, "ok", "printf 'report ok'"))
	m, err := r.Execute(context.Background(), "ok", state.TriggerManual)
	if err != nil {
		t.Fatal(err)
	}
	if m.Status != state.StatusCompleted || m.ExitCode != 0 || m.Trigger != state.TriggerManual || m.Agent != "command" || m.Name != "Fake ok" || m.DurationSeconds < 0 {
		t.Errorf("meta = %+v", m)
	}
	if m.ID != "20261203T100000" {
		t.Errorf("ID = %q, want the clock time in Europe/Paris", m.ID)
	}
	if onDisk, err := sd.ReadMeta("ok", m.ID); err != nil || onDisk.Status != state.StatusCompleted {
		t.Errorf("meta.json = %+v, %v", onDisk, err)
	}
	rep, err := sd.ReadReport("ok", m.ID)
	if err != nil || string(rep) != "report ok" {
		t.Errorf("report.md = %q, %v", rep, err)
	}
	prompt, err := os.ReadFile(filepath.Join(sd.RunDir("ok", m.ID), "prompt.txt"))
	if err != nil || string(prompt) != "do it" {
		t.Errorf("prompt.txt = %q, %v", prompt, err)
	}
}

func TestExecute_emptyReportFails(t *testing.T) {
	r, st, _ := newTestRunner(t)
	mustSave(t, st, commandAutomation(t, "vide", "true"))
	m, err := r.Execute(context.Background(), "vide", state.TriggerManual)
	if err != nil || m.Status != state.StatusFailed || m.Error != "empty report" {
		t.Errorf("meta = %+v, err = %v", m, err)
	}
}

func TestExecute_nonZeroExit(t *testing.T) {
	r, st, sd := newTestRunner(t)
	mustSave(t, st, commandAutomation(t, "ko", "printf 'partial'; exit 3"))
	m, err := r.Execute(context.Background(), "ko", state.TriggerManual)
	if err != nil || m.Status != state.StatusFailed || m.ExitCode != 3 {
		t.Errorf("meta = %+v, err = %v", m, err)
	}
	if rep, _ := sd.ReadReport("ko", m.ID); string(rep) != "partial" {
		t.Errorf("partial report not kept: %q", rep)
	}
}

func TestExecute_timeout(t *testing.T) {
	r, st, _ := newTestRunner(t)
	a := commandAutomation(t, "lent", "sleep 5")
	a.TimeoutMinutes = 1
	mustSave(t, st, a)
	m, err := r.Execute(context.Background(), "lent", state.TriggerManual)
	if err != nil || m.Status != state.StatusTimeout {
		t.Errorf("meta = %+v, err = %v", m, err)
	}
}

type fakeExec struct {
	stdout []byte
	code   int
}

func (f fakeExec) Run(ctx context.Context, plan agent.Plan, cwd string, so, se io.Writer) (int, error) {
	_, _ = so.Write(f.stdout)
	return f.code, nil
}

// The timeout must kill the whole process group: a grandchild left behind
// would keep running after the run is recorded as timed out.
func TestExecute_timeoutKillsTheProcessGroup(t *testing.T) {
	r, st, _ := newTestRunner(t)
	r.SetTimeoutUnit(500 * time.Millisecond)
	pidFile := filepath.Join(t.TempDir(), "grandchild.pid")
	a := commandAutomation(t, "arbre", fmt.Sprintf("sleep 30 & echo $! > '%s'; wait", pidFile))
	a.TimeoutMinutes = 1
	mustSave(t, st, a)
	m, err := r.Execute(context.Background(), "arbre", state.TriggerManual)
	if err != nil || m.Status != state.StatusTimeout {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("pid file = %q", raw)
	}
	// A killed orphan lingers as a zombie until launchd reaps it.
	deadline := time.Now().Add(2 * time.Second)
	for syscall.Kill(pid, 0) == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if err := syscall.Kill(pid, 0); err == nil {
		t.Errorf("grandchild %d survived the timeout", pid)
	}
}

// ctrl+c cancels the caller's context: the run ends as interrupted, not as
// a timeout, and the agent's process group dies with it. The deadline (60
// minutes) never fires here.
func TestExecute_cancelledContextIsInterrupted(t *testing.T) {
	// The leftover check looks for "sleep 30" on the whole machine: a
	// process of that name that is not ours would blind it.
	if pids, err := exec.Command("pgrep", "-f", "sleep 30").Output(); err == nil {
		t.Skipf("a process matching \"sleep 30\" already runs (pids %s)", strings.Join(strings.Fields(string(pids)), " "))
	}
	r, st, sd := newTestRunner(t)
	r.SetTimeoutUnit(time.Minute)
	a := commandAutomation(t, "annulee", "sleep 30")
	a.TimeoutMinutes = 60
	mustSave(t, st, a)

	// Cancelled 100 ms in, as ctrl+c cancels the run's context.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	m, err := r.Execute(ctx, "annulee", state.TriggerManual)
	cancel()
	if err != nil || m.Status != state.StatusInterrupted || m.ExitCode != -1 || m.Error != "cancelled" {
		t.Errorf("meta = %+v, err = %v", m, err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("the cancellation took %s to end the run", elapsed)
	}
	if onDisk, err := sd.ReadMeta("annulee", m.ID); err != nil || onDisk.Status != state.StatusInterrupted {
		t.Errorf("meta.json = %+v, %v", onDisk, err)
	}
	// Nothing of the agent survives: pgrep exits 1 when it matched nothing.
	deadline := time.Now().Add(2 * time.Second)
	for {
		out, err := exec.Command("pgrep", "-f", "sleep 30").Output()
		if err != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Errorf("a child survived the cancellation: %s", out)
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// An already cancelled context interrupts before the agent even starts.
	m, err = r.Execute(ctx, "annulee", state.TriggerManual)
	if err != nil || m.Status != state.StatusInterrupted || m.ExitCode != -1 || m.Error != "cancelled" {
		t.Errorf("meta = %+v, err = %v", m, err)
	}
	if out, err := exec.Command("pgrep", "-f", "sleep 30").Output(); err == nil {
		t.Errorf("the cancelled run left a child behind: %s", out)
	}
}

func TestExecute_anteExtractsFinalMessage(t *testing.T) {
	// Execute resolves ante in PATH before calling fakeExec; provide a stub so
	// the test does not depend on ante being installed on the host.
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "ante"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	r, st, sd := newTestRunner(t)
	a := commandAutomation(t, "ante-faux", "x")
	a.Agent, a.Command = "ante", ""
	mustSave(t, st, a)
	raw, err := os.ReadFile("../agent/testdata/ante-ok.json")
	if err != nil {
		t.Fatal(err)
	}
	r.SetExecutor(fakeExec{stdout: raw, code: 0})
	m, err := r.Execute(context.Background(), "ante-faux", state.TriggerManual)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	if rep, _ := sd.ReadReport("ante-faux", m.ID); strings.TrimSpace(string(rep)) != "ok" {
		t.Errorf("report.md = %q", rep)
	}
	if raw2, err := os.ReadFile(filepath.Join(sd.RunDir("ante-faux", m.ID), "output.json")); err != nil || string(raw2) != string(raw) {
		t.Errorf("output.json = %q, %v", raw2, err)
	}
	if _, err := os.Stat(filepath.Join(sd.RunDir("ante-faux", m.ID), "output.json")); err != nil {
		t.Errorf("output.json: %v", err)
	}
}

func TestExecute_precheck(t *testing.T) {
	r, st, _ := newTestRunner(t)
	for _, tc := range []struct {
		precheck string
		status   string
	}{
		{"exit 0", state.StatusCompleted},
		{"exit 1", state.StatusSkippedPrecheck},
		{"sleep 5", state.StatusSkippedPrecheck}, // precheck_timeout_seconds = 1
	} {
		a := commandAutomation(t, "pc", "printf 'rapport'")
		a.Precheck = tc.precheck
		a.PrecheckTimeoutSeconds = 1
		mustSave(t, st, a)
		m, err := r.Execute(context.Background(), "pc", state.TriggerSchedule)
		if err != nil || m.Status != tc.status {
			t.Errorf("precheck %q → %+v, %v", tc.precheck, m, err)
		}
	}
	a, err := st.Load("pc")
	if err != nil {
		t.Fatal(err)
	}
	a.Precheck = "exit 1"
	mustSave(t, st, a)
	m, err := r.Execute(context.Background(), "pc", state.TriggerManual)
	if err != nil || m.Status != state.StatusCompleted {
		t.Errorf("manual run must bypass the precheck: %+v, %v", m, err)
	}
}

func TestExecute_missingAgentFailsFast(t *testing.T) {
	r, st, _ := newTestRunner(t)
	a := commandAutomation(t, "pi-manquant", "x")
	a.Agent, a.Command = "pi", ""
	mustSave(t, st, a)
	// PrepareEnv prepends $HOME/.pi/agent/bin: a temp home keeps the real pi out of reach.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", "/nonexistent")
	r.SetExecutor(nil) // rebuild the production executor from the current environment
	start := time.Now()
	m, err := r.Execute(context.Background(), "pi-manquant", state.TriggerManual)
	if err != nil || m.Status != state.StatusFailed || !strings.Contains(m.Error, "pi") {
		t.Errorf("meta = %+v, err = %v", m, err)
	}
	if time.Since(start) > 5*time.Second {
		t.Error("missing agent did not fail fast")
	}
}

// Under launchd the parent PATH lacks the user directories: the agent must
// be launched through the path resolved in the plan's PATH, not looked up
// again in the parent's.
func TestExecute_launchesThroughPreparedPath(t *testing.T) {
	// PrepareEnv lists the Homebrew directories first: never let a real pi
	// shadow the fake one.
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		if _, err := os.Stat(filepath.Join(dir, "pi")); err == nil {
			t.Skipf("a real %s/pi would shadow the fake one", dir)
		}
	}
	home := t.TempDir()
	bin := filepath.Join(home, ".pi", "agent", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "pi"), []byte("#!/bin/sh\nprintf 'report ok'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", "/usr/bin:/bin")

	r, st, sd := newTestRunner(t)
	a := commandAutomation(t, "pi-prepare", "x")
	a.Agent, a.Command = "pi", ""
	mustSave(t, st, a)
	r.SetExecutor(nil) // production executor
	// The test runner counts a timeout minute as 20 ms (1.2 s here): too tight for a
	// real process spawn under load. One second per minute keeps a wrong PATH
	// failing in a minute instead of an hour.
	r.SetTimeoutUnit(time.Second)
	m, err := r.Execute(context.Background(), "pi-prepare", state.TriggerManual)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	if rep, err := sd.ReadReport("pi-prepare", m.ID); err != nil || string(rep) != "report ok" {
		t.Errorf("report.md = %q, %v", rep, err)
	}
}

func TestExecute_refusesConcurrentRun(t *testing.T) {
	r, st, sd := newTestRunner(t)
	mustSave(t, st, commandAutomation(t, "occupe", "printf 'x'"))
	if _, err := sd.StartRun(state.RunMeta{Slug: "occupe", StartedAt: time.Now(), Status: state.StatusRunning, PID: os.Getpid()}); err != nil {
		t.Fatal(err)
	}
	_, err := r.Execute(context.Background(), "occupe", state.TriggerManual)
	if err == nil || !strings.Contains(err.Error(), "already in progress") {
		t.Errorf("err = %v, want refusal", err)
	}
	runs, _ := sd.ListRuns("occupe")
	if len(runs) != 1 {
		t.Errorf("a second run directory was created: %+v", runs)
	}
}

func TestExecute_unknownSlugIsRefused(t *testing.T) {
	r, _, sd := newTestRunner(t)
	_, err := r.Execute(context.Background(), "absent", state.TriggerManual)
	if err == nil || !strings.Contains(err.Error(), "absent") {
		t.Errorf("err = %v, want an error naming the slug", err)
	}
	if runs, _ := sd.ListRuns("absent"); len(runs) != 0 {
		t.Errorf("a run was recorded for an unknown slug: %+v", runs)
	}
}

// A first run on a fresh machine: the folder of the automation is under ~,
// carries a space and does not exist yet. It is created and the run happens
// there. (pwd -P: the temporary home is a symlink on macOS.)
func TestExecute_createsAMissingHomeCwd(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	r, st, sd := newTestRunner(t)
	a := commandAutomation(t, "dossier", "/bin/pwd -P")
	a.Cwd = "~/Mes documents/notes"
	mustSave(t, st, a)
	m, err := r.Execute(context.Background(), "dossier", state.TriggerManual)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(home, "Mes documents", "notes"))
	if err != nil {
		t.Fatalf("the folder was not created: %v", err)
	}
	if rep, err := sd.ReadReport("dossier", m.ID); err != nil || strings.TrimSpace(string(rep)) != want {
		t.Errorf("report.md = %q, %v; want %q", rep, err, want)
	}
}

type fakeInhibitor struct {
	mu       sync.Mutex
	calls    int
	pids     []int
	released int
	active   bool
	err      error
	events   *[]string
}

func (f *fakeInhibitor) Acquire(_ context.Context, pid int) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.pids = append(f.pids, pid)
	if f.events != nil {
		*f.events = append(*f.events, "acquire")
	}
	if f.err != nil {
		return nil, f.err
	}
	f.active = true
	var once sync.Once
	return func() {
		once.Do(func() {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.released++
			f.active = false
			if f.events != nil {
				*f.events = append(*f.events, "release")
			}
		})
	}, nil
}

type stepExecutor struct {
	events *[]string
	run    func(ctx context.Context, plan agent.Plan, cwd string, stdout, stderr io.Writer) (int, error)
}

func (s stepExecutor) Run(ctx context.Context, plan agent.Plan, cwd string, stdout, stderr io.Writer) (int, error) {
	if s.events != nil {
		*s.events = append(*s.events, plan.Argv[0]+":"+strings.Join(plan.Argv[1:], " "))
	}
	return s.run(ctx, plan, cwd, stdout, stderr)
}

func TestExecute_caffeinateAcquiresBeforePrecheckAndReleasesAfterAgent(t *testing.T) {
	r, st, _ := newTestRunner(t)
	var events []string
	inh := &fakeInhibitor{events: &events}
	r.SetInhibitor(inh)
	if r.Inhibitor() != inh {
		t.Fatalf("Inhibitor() mismatch")
	}
	r.SetExecutor(stepExecutor{
		events: &events,
		run: func(_ context.Context, _ agent.Plan, _ string, stdout, _ io.Writer) (int, error) {
			inh.mu.Lock()
			held := inh.active
			inh.mu.Unlock()
			if !held {
				t.Errorf("inhibitor not held while executor ran")
			}
			_, _ = io.WriteString(stdout, "ok")
			return 0, nil
		},
	})
	a := commandAutomation(t, "caf", "echo agent")
	a.Precheck = "echo precheck"
	a.Caffeinate = true
	mustSave(t, st, a)

	m, err := r.Execute(context.Background(), "caf", state.TriggerSchedule)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	if inh.calls != 1 || inh.released != 1 || len(inh.pids) != 1 || inh.pids[0] != os.Getpid() {
		t.Errorf("inhibitor calls=%d released=%d pids=%v, want 1/1/[%d]", inh.calls, inh.released, inh.pids, os.Getpid())
	}
	wantOrder := []string{"acquire", "sh:-c echo precheck", "sh:-c echo agent", "release"}
	if strings.Join(events, "|") != strings.Join(wantOrder, "|") {
		t.Errorf("order = %v, want %v", events, wantOrder)
	}
}

func TestExecute_caffeinateFalseSkipsInhibitor(t *testing.T) {
	r, st, _ := newTestRunner(t)
	inh := &fakeInhibitor{}
	r.SetInhibitor(inh)
	a := commandAutomation(t, "nocaf", "printf 'ok'")
	a.Caffeinate = false
	mustSave(t, st, a)

	m, err := r.Execute(context.Background(), "nocaf", state.TriggerManual)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	if inh.calls != 0 {
		t.Errorf("inhibitor calls = %d, want 0", inh.calls)
	}
}

func TestExecute_caffeinateAcquireFailureDegradesGracefully(t *testing.T) {
	r, st, sd := newTestRunner(t)
	var logBuf bytes.Buffer
	r.Log = log.New(&logBuf, "", 0)
	inh := &fakeInhibitor{err: errors.New("cannot run caffeinate (absent)")}
	r.SetInhibitor(inh)
	a := commandAutomation(t, "degrade", "printf 'ok'")
	a.Caffeinate = true
	mustSave(t, st, a)

	m, err := r.Execute(context.Background(), "degrade", state.TriggerManual)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	journal, err := os.ReadFile(filepath.Join(sd.RunDir("degrade", m.ID), "journal.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(journal), "warning: cannot run caffeinate (absent)") {
		t.Errorf("journal.log = %q, want warning", string(journal))
	}
	if !strings.Contains(logBuf.String(), "degrade: cannot run caffeinate (absent)") {
		t.Errorf("runner log = %q, want warning", logBuf.String())
	}
}

func TestExecute_caffeinateReleasedOnPrecheckSkipTimeoutAndCancel(t *testing.T) {
	t.Run("precheck skip", func(t *testing.T) {
		r, st, _ := newTestRunner(t)
		inh := &fakeInhibitor{}
		r.SetInhibitor(inh)
		a := commandAutomation(t, "skip", "printf 'ok'")
		a.Precheck = "exit 1"
		a.Caffeinate = true
		mustSave(t, st, a)
		m, err := r.Execute(context.Background(), "skip", state.TriggerSchedule)
		if err != nil || m.Status != state.StatusSkippedPrecheck {
			t.Fatalf("meta = %+v, err = %v", m, err)
		}
		if inh.calls != 1 || inh.released != 1 {
			t.Errorf("calls=%d released=%d, want 1/1", inh.calls, inh.released)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		r, st, _ := newTestRunner(t)
		inh := &fakeInhibitor{}
		r.SetInhibitor(inh)
		a := commandAutomation(t, "slow", "sleep 5")
		a.TimeoutMinutes = 1
		a.Caffeinate = true
		mustSave(t, st, a)
		m, err := r.Execute(context.Background(), "slow", state.TriggerManual)
		if err != nil || m.Status != state.StatusTimeout {
			t.Fatalf("meta = %+v, err = %v", m, err)
		}
		if inh.calls != 1 || inh.released != 1 {
			t.Errorf("calls=%d released=%d, want 1/1", inh.calls, inh.released)
		}
	})

	t.Run("cancel", func(t *testing.T) {
		r, st, _ := newTestRunner(t)
		inh := &fakeInhibitor{}
		r.SetInhibitor(inh)
		a := commandAutomation(t, "cancel", "sleep 5")
		a.Caffeinate = true
		mustSave(t, st, a)
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(40*time.Millisecond, cancel)
		defer cancel()
		m, err := r.Execute(ctx, "cancel", state.TriggerManual)
		if err != nil || m.Status != state.StatusInterrupted {
			t.Fatalf("meta = %+v, err = %v", m, err)
		}
		if inh.calls != 1 || inh.released != 1 {
			t.Errorf("calls=%d released=%d, want 1/1", inh.calls, inh.released)
		}
	})
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English. The language
// is the receiver's, so the process default stays English.
func TestFrenchMessages(t *testing.T) {
	st, sd, clk := frenchFixture(t) // one command automation, a recording notifier, a fake executor exiting 1
	r := runner.New(st, sd, clk)
	r.SetLanguage(i18n.French)
	rec := &fakeNotifier{}
	r.SetNotifier(rec)
	r.SetExecutor(exitOne{})
	m, err := r.Execute(context.Background(), "status", state.TriggerSchedule)
	if err != nil || m.Error != "code de sortie 1" {
		t.Fatalf("Execute: %+v, %v", m, err)
	}
	if len(rec.posted) != 2 || !strings.HasPrefix(rec.posted[0].Subtitle, "exécution lancée à ") || rec.posted[1].Subtitle != "✗ échec" {
		t.Errorf("notifications: %+v", rec.posted)
	}
	// A due slot past grace is recorded missed with the French reason and line.
	r.SetExecutor(nil)
	var logb bytes.Buffer
	r.Log = log.New(&logb, "", 0)
	if err := r.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	runs, err := sd.ListRuns("status")
	if err != nil || len(runs) != 2 || runs[1].Status != state.StatusMissed || runs[1].Error != "manquée : 13 h de retard, délai 12 h" {
		t.Errorf("missed record = %+v, %v", runs, err)
	}
	if !strings.Contains(logb.String(), "manquée (") {
		t.Errorf("tick log: %q", logb.String())
	}
}

// frenchFixture builds the French test's setup: the command automation
// "status" due at 09:00 in Paris on 2026-12-03, its state pinned to that
// slot, and the clock fixed at 22:00 that day — 13 h past the slot, past
// the 12 h grace, so the tick records it missed.
func frenchFixture(t *testing.T) (registry.Store, state.Dir, fakeClock) {
	t.Helper()
	st := registry.Store{Dir: t.TempDir()}
	sd := state.Dir{Root: t.TempDir()}
	clk := fakeClock{t: time.Date(2026, 12, 3, 22, 0, 0, 0, paris)}
	a := dailyAt("status", clk.t)
	mustSave(t, st, a)
	mustSaveState(t, sd, a, time.Date(2026, 12, 3, 9, 0, 0, 0, paris))
	return st, sd, clk
}

// exitOne is the French test's fake executor: no report, exit code 1.
type exitOne struct{}

func (exitOne) Run(context.Context, agent.Plan, string, io.Writer, io.Writer) (int, error) {
	return 1, nil
}
