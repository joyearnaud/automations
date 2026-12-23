package tui

import (
	"context"
	"errors"
	"io/fs"
	"time"

	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
)

// Actions is what the model does to the registry, the state tree and the
// runner: the production implementation is below, the tests a fake. Errors
// are in the user's language: the registry's and the state tree's through
// the process default, the runner's through its own language.
type Actions interface {
	// Items lists the valid automations, sorted by slug. A broken registry
	// file leaves the others listed and is named by the returned error and
	// by Warning.
	Items() ([]registry.Automation, error)
	// RunNow runs slug once in the foreground as a manual run under ctx and
	// returns its meta; it may take minutes. Cancelling ctx kills the run,
	// which is then recorded as interrupted.
	RunNow(ctx context.Context, slug string) (state.RunMeta, error)
	// SetEnabled rewrites slug with the flag; enabling resets its next slot.
	SetEnabled(slug string, enabled bool) error
	// Runs returns the slug's runs, newest first.
	Runs(slug string) ([]state.RunMeta, error)
	// RunsBetween returns the slug's runs whose StartedAt falls in [from, to]
	// (inclusive, instant comparison), newest first.
	RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error)
	// Report returns the report.md of one run; a missing report wraps
	// fs.ErrNotExist.
	Report(slug, id string) (string, error)
	// Journal returns the journal.log of one run; a missing journal wraps
	// fs.ErrNotExist.
	Journal(slug, id string) (string, error)
	// NextAt returns the slug's next slot: zero, and no error, without a
	// state file.
	NextAt(slug string) (time.Time, error)
	// TickState returns the daemon's last tick; a missing file wraps
	// fs.ErrNotExist.
	TickState() (state.TickState, error)
	// Save writes a to the registry and realigns the state of a slug that
	// already existed.
	Save(a registry.Automation) error
	// Delete removes slug from the registry.
	Delete(slug string) error
	// DeleteState removes the slug's state directory, runs included.
	DeleteState(slug string) error
	// RenameState moves the old slug's state directory to the new slug.
	RenameState(oldSlug, newSlug string) error
	// Warning is the registry's List error text, "" when every file is valid.
	Warning() string
}

// actions is the production implementation over the registry, the state
// tree and the runner.
type actions struct {
	st      registry.Store
	sd      state.Dir
	r       *runner.Runner
	warning string // the List error of the last Items, shown by the list view
}

func newActions(st registry.Store, sd state.Dir, r *runner.Runner) *actions {
	return &actions{st: st, sd: sd, r: r}
}

// Items lists the registry and keeps its error as the warning.
func (a *actions) Items() ([]registry.Automation, error) {
	items, err := a.st.List()
	a.warning = ""
	if err != nil {
		a.warning = err.Error()
	}
	return items, err
}

// RunNow runs slug as a manual run under ctx. The interface cancels ctx
// when it closes (ctrl+c while a run is in flight): the runner kills the
// agent's process group and records the run as interrupted, so nothing
// outlives the interface. A run that ends on its own is left alone, and the
// clock's next pass reconciles what is left on disk.
func (a *actions) RunNow(ctx context.Context, slug string) (state.RunMeta, error) {
	return a.r.Execute(ctx, slug, state.TriggerManual)
}

// SetEnabled rewrites slug with enabled, then lets the state follow through
// runner.AfterSave: a re-enabled automation starts from now, disabling
// leaves its next slot alone.
func (a *actions) SetEnabled(slug string, enabled bool) error {
	old, err := a.st.Load(slug)
	if err != nil {
		return err
	}
	updated := old
	updated.Enabled = enabled
	return a.save(old, updated)
}

func (a *actions) Runs(slug string) ([]state.RunMeta, error) {
	return a.sd.ListRuns(slug)
}

// RunsBetween delegates to the state tree: it compares the stored instants,
// so a run whose directory name is written in the automation's timezone
// still comes back for a viewer-zone window.
func (a *actions) RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error) {
	return a.sd.ListRunsBetween(slug, from, to)
}

func (a *actions) Report(slug, id string) (string, error) {
	data, err := a.sd.ReadReport(slug, id)
	return string(data), err
}

func (a *actions) Journal(slug, id string) (string, error) {
	data, err := a.sd.ReadJournal(slug, id)
	return string(data), err
}

func (a *actions) NextAt(slug string) (time.Time, error) {
	st, err := a.sd.LoadAutomationState(slug)
	if errors.Is(err, fs.ErrNotExist) {
		return time.Time{}, nil
	}
	return st.NextAt, err
}

func (a *actions) TickState() (state.TickState, error) {
	return a.sd.LoadTickState()
}

// Save writes a to the registry: when its slug already existed, the state
// follows through runner.AfterSave (a new schedule or timezone, a
// re-enabling); a new slug gets no state until the clock's first pass.
func (a *actions) Save(a2 registry.Automation) error {
	old, err := a.st.Load(a2.Slug)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		return a.st.Save(a2)
	default:
		return err
	}
	return a.save(old, a2)
}

// save writes updated over old, then realigns the state.
func (a *actions) save(old, updated registry.Automation) error {
	if err := a.st.Save(updated); err != nil {
		return err
	}
	return a.r.AfterSave(old, updated)
}

func (a *actions) Delete(slug string) error {
	return a.st.Delete(slug)
}

func (a *actions) DeleteState(slug string) error {
	return a.sd.DeleteAutomationState(slug)
}

func (a *actions) RenameState(oldSlug, newSlug string) error {
	return a.sd.RenameAutomationState(oldSlug, newSlug)
}

func (a *actions) Warning() string {
	return a.warning
}
