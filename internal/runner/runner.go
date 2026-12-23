// Package runner executes one automation headlessly (Execute: precheck,
// agent, timeout, one run at a time per slug, the run's files on disk next
// to meta.json) and runs the clock (Tick: the launchd minute that decides
// what is due, records the missed slots and spawns the runs detached), and,
// given a Notifier, announces the scheduled runs by macOS notifications
// (start, end, missed slot; never a manual run).
//
// Error strings and tick log lines produced by this package are in the
// runner's language (SetLanguage, English when unset): they reach the user
// through the CLI and the TUI, or launchd.log. Wrapped errors from os or
// exec keep the sentence first, with the original detail in parentheses.
package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joyearnaud/automations/internal/agent"
	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/power"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// Files of a run directory, next to meta.json.
const (
	promptFile  = "prompt.txt"
	reportFile  = "report.md"
	journalFile = "journal.log"
)

// Clock supplies the current time; tests inject a fixed one.
type Clock interface {
	Now() time.Time
}

// SystemClock is the real clock.
func SystemClock() Clock { return systemClock{} }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// Executor runs one plan in cwd. It returns the exit code, or -1 when the
// plan could not run or was cut short (err then says why: the context
// expiry, a start failure, a signal). A plan that exits with a non-zero
// code is reported through the code with a nil error.
type Executor interface {
	Run(ctx context.Context, plan agent.Plan, cwd string, stdout, stderr io.Writer) (int, error)
}

// Runner executes automations of a registry into a state tree.
type Runner struct {
	st           registry.Store
	sd           state.Dir
	clk          Clock
	exec         Executor        // nil means the system executor
	timeoutUnit  time.Duration   // length of one timeout_minutes unit
	spawn        Spawner         // nil means the production spawner
	self         string          // executable the production spawner re-execs; empty means the current one
	notifier     notify.Notifier // nil: the runs post no notification
	inhibitor    power.Inhibitor // nil: runs hold no sleep assertion
	powerChecker power.Checker   // nil: ticks never defer for closed-lid battery
	lang         i18n.Language   // language of every message; the zero value is English

	// Log receives the lines of a tick and the failures to post a
	// notification; New sets it to log.Default().
	Log *log.Logger
}

// New returns a Runner over the registry st and the state tree sd, reading
// time from clk, running plans with the production executor and logging its
// ticks on the standard logger.
func New(st registry.Store, sd state.Dir, clk Clock) *Runner {
	return &Runner{st: st, sd: sd, clk: clk, timeoutUnit: time.Minute, Log: log.Default()}
}

// SetExecutor replaces the production executor; nil restores it.
func (r *Runner) SetExecutor(x Executor) { r.exec = x }

// SetTimeoutUnit sets the duration of one timeout_minutes unit (one minute
// by default; tests shrink it). The precheck cap stays in real seconds.
func (r *Runner) SetTimeoutUnit(d time.Duration) { r.timeoutUnit = d }

// SetInhibitor sets what holds a sleep-prevention assertion during runs with
// caffeinate = true; nil disables inhibition.
func (r *Runner) SetInhibitor(i power.Inhibitor) { r.inhibitor = i }

// Inhibitor returns the configured sleep inhibitor, or nil when unset.
func (r *Runner) Inhibitor() power.Inhibitor { return r.inhibitor }

// SetPowerChecker sets what probes whether the MacBook lid is closed on
// battery during scheduled ticks; nil disables deferral.
func (r *Runner) SetPowerChecker(c power.Checker) { r.powerChecker = c }

// PowerChecker returns the configured power checker, or nil when unset.
func (r *Runner) PowerChecker() power.Checker { return r.powerChecker }

// SetLanguage sets the language of every message the runner produces —
// errors, tick log lines, notifications. The zero value, the default, is
// English.
func (r *Runner) SetLanguage(lang i18n.Language) { r.lang = lang }

// language returns the language of the runner's messages; the zero
// language is English, which every i18n function maps it to.
func (r *Runner) language() i18n.Language { return r.lang }

// T returns the message of key in the runner's language, formatted with
// args when there are any.
func (r *Runner) T(key string, args ...any) string {
	return i18n.T(r.language(), key, args...)
}

func (r *Runner) executor() Executor {
	if r.exec != nil {
		return r.exec
	}
	return systemExecutor{}
}

// Execute runs slug once and returns the finished meta. At most one run
// executes at a time per slug: Execute reconciles any stale running state,
// writes the run's files on disk, runs the optional precheck and the agent
// under its timeout, and records the outcome in meta.json. A trigger other
// than state.TriggerSchedule behaves as manual: no precheck. Cancelling ctx
// kills the agent's process group and records the run as interrupted,
// whatever is left of the timeout.
//
// The error is non-nil only for refusals before a run is claimed (unknown
// slug, run already in progress, unusable automation, I/O failure), or when
// the run's files could not be written — that run is still finished as
// failed before the error is returned — or when its final meta.json cannot
// be written back.
func (r *Runner) Execute(ctx context.Context, slug, trigger string) (state.RunMeta, error) {
	a, err := r.st.Load(slug)
	if err != nil {
		return state.RunMeta{}, err
	}
	if _, err := r.sd.Reconcile(slug); err != nil {
		return state.RunMeta{}, err
	}
	if r.sd.HasRunningRun(slug) {
		return state.RunMeta{}, errors.New(r.T("runner.alreadyRunning", slug))
	}
	loc, err := a.Location()
	if err != nil {
		return state.RunMeta{}, err
	}
	cwd, err := registry.ExpandPath(a.Cwd)
	if err != nil {
		return state.RunMeta{}, err
	}
	if trigger != state.TriggerSchedule {
		trigger = state.TriggerManual
	}

	// Keep the monotonic reading: In strips it, and the duration must count
	// the time the process was actually running, not the wall time spent
	// asleep with the Mac (a run frozen by sleep lasted seconds, not hours).
	startedMono := r.clk.Now()
	started := startedMono.In(loc)
	m := state.RunMeta{
		Slug:      a.Slug,
		Name:      a.Name,
		Agent:     a.Agent,
		Model:     a.Model,
		Trigger:   trigger,
		StartedAt: started,
		PID:       os.Getpid(),
	}
	id, err := r.sd.StartRun(m)
	if err != nil {
		return state.RunMeta{}, err
	}
	m.ID = id
	m, runErr := r.run(ctx, a, cwd, m)
	finishedMono := r.clk.Now()
	m.FinishedAt = finishedMono.In(loc)
	m.DurationSeconds = int(finishedMono.Sub(startedMono).Seconds())
	if err := r.sd.FinishRun(a.Slug, id, m); err != nil {
		return m, err
	}
	if m.Trigger == state.TriggerSchedule && notifiable(m.Status) {
		// Like the start, the end is posted with a context of its own: ctrl+c
		// cancelled ctx to interrupt the run, and the banner that says so
		// must not be silenced by it. The notifier's guard delay bounds the
		// post.
		report, _ := r.sd.ReadReport(a.Slug, id)
		r.post(context.WithoutCancel(ctx), a.Slug, r.finishedNotification(a, m, report))
	}
	return m, runErr
}

// run performs everything after the run is claimed and returns the meta
// carrying the outcome. The error is non-nil only for an I/O failure, which
// is recorded in the meta as well.
func (r *Runner) run(ctx context.Context, a registry.Automation, cwd string, m state.RunMeta) (state.RunMeta, error) {
	dir := r.sd.RunDir(a.Slug, m.ID)
	prompt := filepath.Join(dir, promptFile)
	report := filepath.Join(dir, reportFile)
	if err := os.WriteFile(prompt, []byte(a.Prompt), 0o644); err != nil {
		return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.write", promptFile), err))
	}
	// Empty from the start, so every run has a report whatever happens next.
	if err := os.WriteFile(report, nil, 0o644); err != nil {
		return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.write", reportFile), err))
	}
	// Before the precheck, which runs in cwd too.
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.mkdir", cwd), err))
	}
	journal, err := os.OpenFile(filepath.Join(dir, journalFile), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.open", journalFile), err))
	}
	defer journal.Close()

	if a.Caffeinate && r.inhibitor != nil {
		release, err := r.inhibitor.Acquire(ctx, os.Getpid())
		if err != nil {
			fmt.Fprintf(journal, "%s\n", r.T("runner.warning", err))
			r.logf("%s: %v", a.Slug, err)
		} else {
			defer release()
		}
	}

	x := r.executor()
	if m.Trigger == state.TriggerSchedule && a.Precheck != "" {
		if code, reason := r.precheck(ctx, x, a, cwd, journal); reason != "" {
			return outcome(m, state.StatusSkippedPrecheck, code, reason), nil
		}
	}

	plan, err := agent.Build(a, prompt)
	if err != nil {
		return outcome(m, state.StatusFailed, -1, err.Error()), nil
	}
	// Launch through the path found in the plan's PATH: exec looks a bare
	// name up in the parent's PATH, which lacks the user directories under
	// launchd, and never consults plan.Env for that. Fails fast when the
	// agent is nowhere. sh is left to exec itself: a command
	// automation must not depend on PATH.
	if plan.Argv[0] != "sh" {
		plan.Argv[0], err = agent.Resolve(plan.Argv[0], plan.Env)
		if err != nil {
			return outcome(m, state.StatusFailed, -1, err.Error()), nil
		}
	}
	stdout, err := os.OpenFile(filepath.Join(dir, plan.StdoutFile), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.open", plan.StdoutFile), err))
	}
	defer stdout.Close()

	if m.Trigger == state.TriggerSchedule {
		// A post never depends on the run's context, which ctrl+c may have
		// ended already; the notifier's guard delay bounds it. Posted before
		// the run's timeout starts: the delay of a post is the notifier's,
		// not the agent's.
		r.post(context.WithoutCancel(ctx), a.Slug, r.startedNotification(a, m))
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(a.TimeoutMinutes)*r.timeoutUnit)
	defer cancel()
	code, runErr := x.Run(runCtx, plan, cwd, stdout, journal)

	// ante writes JSON events: the report is the last assistant message.
	if plan.StdoutFile != reportFile {
		raw, err := os.ReadFile(filepath.Join(dir, plan.StdoutFile))
		if err != nil {
			return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.read", plan.StdoutFile), err))
		}
		if err := os.WriteFile(report, agent.ExtractReport(a.Agent, raw), 0o644); err != nil {
			return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.write", reportFile), err))
		}
	}

	// runCtx's own deadline is the timeout; any other context error is the
	// caller's cancellation (ctrl+c), the executor having killed the group.
	switch {
	case errors.Is(runCtx.Err(), context.DeadlineExceeded):
		return outcome(m, state.StatusTimeout, -1, r.T("runner.timeout", a.TimeoutMinutes)), nil
	case runCtx.Err() != nil:
		return outcome(m, state.StatusInterrupted, -1, r.T("runner.cancelled")), nil
	case runErr != nil:
		return outcome(m, state.StatusFailed, -1, runErr.Error()), nil
	case code != 0:
		return outcome(m, state.StatusFailed, code, r.T("runner.exitCode", code)), nil
	}
	info, err := os.Stat(report)
	if err != nil {
		return ioFailure(m, fmt.Errorf("%s (%w)", r.T("io.read", reportFile), err))
	}
	if info.Size() == 0 {
		return outcome(m, state.StatusFailed, code, r.T("runner.emptyReport")), nil
	}
	return outcome(m, state.StatusCompleted, code, ""), nil
}

// precheck runs `sh -c <precheck>` in cwd with the launchd-safe
// environment, its output going to journal, under a cap of
// precheck_timeout_seconds real seconds. A non-empty reason means the run
// is skipped; code is the precheck's exit code, -1 when the cap was hit or
// the shell could not run.
func (r *Runner) precheck(ctx context.Context, x Executor, a registry.Automation, cwd string, journal io.Writer) (code int, reason string) {
	preCtx, cancel := context.WithTimeout(ctx, time.Duration(a.PrecheckTimeoutSeconds)*time.Second)
	defer cancel()
	plan := agent.Plan{Argv: []string{"sh", "-c", a.Precheck}, Env: agent.PrepareEnv(os.Environ())}
	code, err := x.Run(preCtx, plan, cwd, journal, journal)
	switch {
	case preCtx.Err() != nil:
		return -1, r.T("runner.precheckTimeout", a.PrecheckTimeoutSeconds)
	case err != nil:
		return -1, r.T("runner.precheckFailed", err)
	case code != 0:
		return code, r.T("runner.precheckExit", code)
	}
	return 0, ""
}

// outcome returns m finished with the given status, exit code and error.
func outcome(m state.RunMeta, status string, code int, msg string) state.RunMeta {
	m.Status, m.ExitCode, m.Error = status, code, msg
	return m
}

// ioFailure records err as the run's failure and returns it to the caller.
func ioFailure(m state.RunMeta, err error) (state.RunMeta, error) {
	return outcome(m, state.StatusFailed, -1, err.Error()), err
}

// systemExecutor runs plans as child processes of the current process.
type systemExecutor struct{}

// Run spawns the plan in cwd with the plan's environment, in a process
// group of its own so that the whole tree dies with it: when ctx expires,
// Cancel sends SIGKILL to the group (negative pid), not only to the child.
// Argv[0] is used as is: the runner already replaced the agent's name with
// the path resolved in the plan's PATH. Stdin is left nil, which exec
// connects to the null device (/dev/null). When ctx is done the result is
// (-1, ctx.Err()) whatever Wait reported.
func (systemExecutor) Run(ctx context.Context, plan agent.Plan, cwd string, stdout, stderr io.Writer) (int, error) {
	cmd := exec.CommandContext(ctx, plan.Argv[0], plan.Argv[1:]...)
	cmd.Dir = cwd
	cmd.Env = plan.Env
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

	err := cmd.Run()
	if ctx.Err() != nil {
		return -1, ctx.Err()
	}
	if err == nil {
		return 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if code := exitErr.ExitCode(); code >= 0 {
			return code, nil
		}
	}
	return -1, err
}
