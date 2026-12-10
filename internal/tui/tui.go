// Package tui is the terminal interface `automation` opens without an
// argument: two panes listing the automations next to the selected one's
// detail, a full-width report and the history of a slug's runs, a form to
// create or edit an automation and its help on ctrl+h, a confirmation to
// delete one, with keys to run now and to enable or disable. The model holds what the views show
// and reaches the registry, the state tree and the runner through Actions
// only, so views.go formats and nothing else, and the tests never need a
// terminal.
//
// Text shown to the user is in French.
package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
)

// launchdPlist is the daemon's plist, under ~/Library/LaunchAgents once
// `automation install` ran: present, the clock is expected to tick.
const launchdPlist = "fr.arnaudjoye.automations.plist"

// Clock supplies the current time; tests inject a fixed one. Same shape as
// runner.Clock.
type Clock interface {
	Now() time.Time
}

// SystemClock is the real clock.
func SystemClock() Clock { return systemClock{} }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// Run opens the interface over the registry st and the state tree sd until
// the user quits. A run still in flight when the program ends is cancelled
// and waited for, so its agent dies with the interface and the run is
// recorded as interrupted. The error is non-nil when the interface could not
// run.
func Run(ctx context.Context, st registry.Store, sd state.Dir) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	act := newActions(st, sd, runner.New(st, sd, runner.SystemClock()))
	m := newModel(act, ctx, SystemClock().Now, clockInstalled())
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx))
	_, err := p.Run()
	// bubbletea returns without waiting for a command still running: the
	// cancellation reaches the run through the model's context, and the
	// process stays until the runner wrote the run's outcome.
	cancel()
	m.waitRun()
	if err != nil {
		return fmt.Errorf("ouverture de l'interface impossible (%w)", err)
	}
	return nil
}

// clockInstalled reports whether the daemon's plist is in ~/Library/LaunchAgents.
func clockInstalled() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(home, "Library", "LaunchAgents", launchdPlist))
	return err == nil
}
