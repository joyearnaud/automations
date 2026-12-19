package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/state"
)

// run executes slug in the foreground as a manual run (no precheck,
// next_at untouched), then prints its report on stdout, what exists of it
// even after a failure; the run's error, when any, goes to stderr. ctrl+c
// interrupts the run, which exits 130. Exit: exitCode, or 1 for a refusal.
func run(slug string, stdout, stderr io.Writer) int {
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	m, err := e.runner().Execute(ctx, slug, state.TriggerManual)
	if m.ID != "" {
		// A run was claimed: show what it wrote. Nothing to read means
		// nothing to show.
		if data, err := e.sd.ReadReport(slug, m.ID); err == nil {
			stdout.Write(data)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if m.Status != state.StatusCompleted && m.Error != "" {
		fmt.Fprintln(stderr, m.Error)
	}
	return exitCode(m)
}

// runs prints the slug's runs, newest first, one line each: id, status,
// trigger, duration and the status mark, the status, the trigger and the
// duration in the user's language. A slug without a run prints nothing.
func runs(slug string, stdout, stderr io.Writer) int {
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	metas, err := e.sd.ListRuns(slug)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	for _, m := range metas {
		delay := i18n.Delay(current, time.Duration(m.DurationSeconds)*time.Second)
		cells := []string{m.ID, i18n.T(current, "status."+m.Status), triggerLabel(m.Trigger), delay, state.Glyph(m.Status)}
		fmt.Fprintln(stdout, strings.Join(cells, "  "))
	}
	return 0
}

// triggerLabel names a run's trigger in the user's language; an unknown one
// is shown as is.
func triggerLabel(trigger string) string {
	switch trigger {
	case state.TriggerSchedule:
		return i18n.T(current, "cli.runs.trigger.schedule")
	case state.TriggerManual:
		return i18n.T(current, "cli.runs.trigger.manual")
	}
	return trigger
}

// report prints the report.md of one run of slug, the latest when id is
// empty. Exit 1 when the slug has no run, the run does not exist or its
// report cannot be read (a missed run never wrote one).
func report(slug, id string, stdout, stderr io.Writer) int {
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if id == "" {
		latest, ok, err := e.sd.LatestRun(slug)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if !ok {
			fmt.Fprintln(stderr, i18n.T(current, "cli.report.noRun", slug))
			return 1
		}
		id = latest.ID
	}
	data, err := e.sd.ReadReport(slug, id)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	stdout.Write(data)
	return 0
}
