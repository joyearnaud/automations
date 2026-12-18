package runner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// launchdLogFile receives the output of the runs a tick spawns; it sits next
// to tick.state, under the state root.
const launchdLogFile = "launchd.log"

// Spawner launches one automation for the clock. A tick never waits on what
// it spawns: the production spawner starts the run detached and returns.
type Spawner interface {
	Spawn(slug string) error
}

// SetSpawner replaces the production spawner; nil restores it.
func (r *Runner) SetSpawner(s Spawner) { r.spawn = s }

// SetSelf sets the executable the production spawner re-execs (the current
// binary by default). Tests point it at /bin/sh: re-executing the test
// binary would run the whole suite again.
func (r *Runner) SetSelf(path string) { r.self = path }

func (r *Runner) spawner() Spawner {
	if r.spawn != nil {
		return r.spawn
	}
	return systemSpawner{self: r.self, log: filepath.Join(r.sd.Root, launchdLogFile), lang: r.lang}
}

// Tick runs one pass of the clock, what launchd starts every minute. It
// saves tick.state first, then evaluates every automation of the registry in
// turn: reconciling stale runs, recording overdue slots as missed, and
// launching due ones. What concerns one automation, or one registry file, is
// logged and never stops the loop: the error is non-nil only when the
// registry itself cannot be read. Due runs are spawned detached, so the pass
// never blocks, and a spawned run must outlive the pass: ctx cancels
// nothing of it, ctx only bounds the notification posts, those of the
// missed slots.
func (r *Runner) Tick(ctx context.Context) error {
	now := r.clk.Now()
	// First, so the interface can tell a live clock from a stopped one
	// whatever the rest of the pass does. A missing file is the normal case
	// of the first tick: saving creates it.
	if err := r.sd.SaveTickState(state.TickState{LastTickAt: now}); err != nil {
		r.logf("%v", err)
	}
	autos, err := r.st.List()
	if err != nil {
		files, ok := brokenFiles(err)
		if !ok {
			return err
		}
		for _, e := range files {
			r.logf("%s", r.T("tick.invalidFile", e))
		}
	}
	var pcache powerCache
	for _, a := range autos {
		r.tickAutomation(ctx, a, now, &pcache)
	}
	return nil
}

// powerCache memoizes the closed-lid battery probe across one Tick pass so
// multiple due automations query power state at most once per minute.
type powerCache struct {
	checked   bool
	lidClosed bool
}

func (r *Runner) isLidClosedOnBattery(ctx context.Context, cache *powerCache) bool {
	if r.powerChecker == nil {
		return false
	}
	if !cache.checked {
		cache.checked = true
		closed, err := r.powerChecker.LidClosedOnBattery(ctx)
		if err != nil {
			r.logf("%s", r.T("tick.powerCheck", err))
			return false
		}
		cache.lidClosed = closed
	}
	return cache.lidClosed
}

// ResetState recalculates the automation's next_at as the first occurrence
// from now and writes it, with the schedule and timezone it was computed
// for.
func (r *Runner) ResetState(a registry.Automation) error {
	sched, err := a.ParsedSchedule()
	if err != nil {
		return err
	}
	return r.sd.SaveAutomationState(a.Slug, state.AutomationState{NextAt: sched.Next(r.clk.Now()), Schedule: a.Schedule, Timezone: a.Timezone})
}

// AfterSave runs after the registry saved new in place of old: the state
// follows a new schedule or timezone, and a re-enabled automation starts
// from now, so neither produces a missed record nor an immediate launch.
// Anything else — disabling, a new name or prompt — leaves next_at alone.
func (r *Runner) AfterSave(old, new registry.Automation) error {
	if old.Schedule != new.Schedule || old.Timezone != new.Timezone || (!old.Enabled && new.Enabled) {
		return r.ResetState(new)
	}
	return nil
}

// brokenFiles splits the error of registry.Store.List into one entry per
// broken registry file. ok is false when the error is about the directory
// itself: List joins the file errors, and returns that one unjoined.
func brokenFiles(err error) (files []error, ok bool) {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return nil, false
	}
	return joined.Unwrap(), true
}

// tickAutomation advances one automation at now: it reconciles stale runs,
// sets a fresh next_at without launching, and when an enabled automation's
// slot is due, consumes next_at first before either recording the slot as
// missed (past grace plus one minute) or spawning a run if none is already
// in progress. Every refusal and every decision is logged with the slug
// first. ctx is the tick's: it only bounds the notification a missed slot
// posts.
func (r *Runner) tickAutomation(ctx context.Context, a registry.Automation, now time.Time, pcache *powerCache) {
	slug := a.Slug
	// A running meta whose pid is dead is an interrupted run, whatever the
	// rest decides.
	if _, err := r.sd.Reconcile(slug); err != nil {
		r.logf("%s: %v", slug, err)
		return
	}
	sched, err := a.ParsedSchedule()
	if err != nil {
		r.logf("%s: %s", slug, r.T("tick.invalidFile", err))
		return
	}
	// The first occurrence from now is the next_at of a fresh state, and
	// the one a due slot advances to. A spec with no occurrence left has
	// none: no next_at to keep, nothing to do and no state to write.
	next := sched.Next(now)
	if next.IsZero() {
		r.logf("%s: %s", slug, r.T("tick.noOccurrence"))
		return
	}
	st, err := r.sd.LoadAutomationState(slug)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		r.logf("%s: %v", slug, err)
		return
	}
	// A state is fresh when there is none, when it holds no next_at, or when
	// it was computed for another schedule or timezone: a hand edit of the
	// file, which nothing realigned (AfterSave only follows the interface
	// and enable/disable), must not keep the old next_at until it passes.
	// Fresh, the clock starts at the first occurrence from now, which this
	// pass neither launches nor records as missed.
	fresh := errors.Is(err, fs.ErrNotExist) || st.NextAt.IsZero() || st.Schedule != a.Schedule || st.Timezone != a.Timezone
	if fresh {
		st = state.AutomationState{NextAt: next, Schedule: a.Schedule, Timezone: a.Timezone}
		if err := r.sd.SaveAutomationState(slug, st); err != nil {
			r.logf("%s: %v", slug, err)
			return
		}
	}
	if !a.Enabled || now.Before(st.NextAt) {
		return
	}
	slot := st.NextAt
	grace := time.Duration(a.GraceMinutes) * time.Minute
	late := now.Sub(slot)
	// The minute of tolerance covers the clock's interval: with no grace,
	// only the minute of the slot counts.
	if late > grace+time.Minute {
		st.NextAt = next
		if err := r.sd.SaveAutomationState(slug, st); err != nil {
			r.logf("%s: %v", slug, err)
			return
		}
		detail := r.T("tick.missedDetail", i18n.Delay(r.language(), late), i18n.Delay(r.language(), grace))
		if err := r.recordMissed(a, slot.In(sched.Loc), r.T("tick.missedReason", detail)); err != nil {
			r.logf("%s: %v", slug, err)
			return
		}
		r.post(ctx, slug, r.missedNotification(a, slot.In(sched.Loc), late, grace))
		r.logf("%s: %s", slug, r.T("tick.missed", detail))
		return
	}
	if r.sd.HasRunningRun(slug) {
		st.NextAt = next
		if err := r.sd.SaveAutomationState(slug, st); err != nil {
			r.logf("%s: %v", slug, err)
			return
		}
		r.logf("%s: %s", slug, r.T("tick.alreadyRunning"))
		return
	}
	if a.Caffeinate && r.isLidClosedOnBattery(ctx, pcache) {
		_, _, clock := i18n.DateFormat(r.language())
		r.logf("%s: %s", slug, r.T("tick.deferred", slot.In(sched.Loc).Format(clock)))
		return
	}
	// Due and eligible: consume next_at before spawning so a launch failure
	// further down never repeats the slot.
	st.NextAt = next
	if err := r.sd.SaveAutomationState(slug, st); err != nil {
		r.logf("%s: %v", slug, err)
		return
	}
	if err := r.spawner().Spawn(slug); err != nil {
		r.logf("%s: %v", slug, err)
		return
	}
	_, _, clock := i18n.DateFormat(r.language())
	r.logf("%s: %s", slug, r.T("tick.launched", slot.In(sched.Loc).Format(clock), i18n.Delay(r.language(), late)))
}

// recordMissed writes the run that was not launched: the missed slot is its
// start and end, reason says how late it was. No process ever ran, so the
// pid stays empty.
func (r *Runner) recordMissed(a registry.Automation, slot time.Time, reason string) error {
	m := state.RunMeta{
		Slug:       a.Slug,
		Name:       a.Name,
		Agent:      a.Agent,
		Model:      a.Model,
		Trigger:    state.TriggerSchedule,
		StartedAt:  slot,
		FinishedAt: slot,
		Status:     state.StatusMissed,
		Error:      reason,
	}
	id, err := r.sd.StartRun(m)
	if err != nil {
		return err
	}
	m.ID = id
	return r.sd.FinishRun(a.Slug, id, m)
}

// Delay renders d as a short French duration, kept for the cli and the
// tui until they carry a language (the runner itself uses i18n.Delay with
// its own): "30 s", "2 min", "13 h", "5 h 5 min", "4 j", "4 j 3 h" (days and
// hours past a day).
func Delay(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d s", d/time.Second)
	case d < time.Hour:
		return fmt.Sprintf("%d min", d/time.Minute)
	case d < 24*time.Hour:
		if m := d % time.Hour / time.Minute; m != 0 {
			return fmt.Sprintf("%d h %d min", d/time.Hour, m)
		}
		return fmt.Sprintf("%d h", d/time.Hour)
	default:
		if h := d % (24 * time.Hour) / time.Hour; h != 0 {
			return fmt.Sprintf("%d j %d h", d/(24*time.Hour), h)
		}
		return fmt.Sprintf("%d j", d/(24*time.Hour))
	}
}

// logf writes one line of the tick to r.Log, the standard logger when unset.
func (r *Runner) logf(format string, args ...any) {
	lg := r.Log
	if lg == nil {
		lg = log.Default()
	}
	lg.Printf(format, args...)
}

// systemSpawner is the production Spawner: it re-execs this program on
// `execute <slug> --trigger schedule` in a session of its own, so that
// launchd, which kills the tick's process group when the tick exits, leaves
// the run alone. Stdin is the null device; stdout and stderr append to
// <state root>/launchd.log. Nothing waits on the child.
type systemSpawner struct {
	self string        // the executable to re-exec; empty means the current one
	log  string        // the launchd.log path
	lang i18n.Language // the language of its errors; the zero value is English
}

func (s systemSpawner) Spawn(slug string) error {
	self := s.self
	if self == "" {
		var err error
		if self, err = os.Executable(); err != nil {
			return fmt.Errorf("%s (%w)", i18n.T(s.lang, "runner.executableNotFound"), err)
		}
	}
	out, err := os.OpenFile(s.log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(s.lang, "io.open", launchdLogFile), err)
	}
	defer out.Close()
	in, err := os.Open(os.DevNull)
	if err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(s.lang, "io.open", os.DevNull), err)
	}
	defer in.Close()

	cmd := exec.Command(self, "execute", slug, "--trigger", state.TriggerSchedule)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(s.lang, "runner.launch", self), err)
	}
	// Nobody waits on the run: release it.
	return cmd.Process.Release()
}
