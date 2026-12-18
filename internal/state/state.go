// Package state records what the automations did and what they plan to do
// next: run metadata and reports under <root>/<slug>/runs/<id>/, the
// automation state (<slug>/state.json) and the daemon tick state
// (tick.state). DefaultRoot lays this under ~/.local/state/automations
// (AUTOMATIONS_STATE_DIR otherwise).
//
// Error strings produced by this package are in the user's language through
// internal/i18n, the language being i18n.Default(). Wrapped errors from os
// keep the translated sentence first, with the original detail in
// parentheses.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
)

// Launchd agent label and plist filename under ~/Library/LaunchAgents.
const (
	LaunchdLabel     = "io.github.joyearnaud.automations"
	LaunchdPlistName = LaunchdLabel + ".plist"
)

// Trigger of a run: fired by the scheduler or launched by hand.
const (
	TriggerSchedule = "schedule"
	TriggerManual   = "manual"
)

// Terminal or transient status stored in meta.json.
const (
	StatusRunning         = "running"
	StatusCompleted       = "completed"
	StatusFailed          = "failed"
	StatusTimeout         = "timeout"
	StatusSkippedPrecheck = "skipped_precheck"
	StatusMissed          = "missed"
	StatusInterrupted     = "interrupted"
)

// Glyph is the mark of a run status, as the commands and the interface
// render it: ✓ completed, ✗ failed, ⏱ timeout, ⚠ interrupted, –
// skipped_precheck, ⊘ missed, … running, ? anything else.
func Glyph(status string) string {
	switch status {
	case StatusCompleted:
		return "✓"
	case StatusFailed:
		return "✗"
	case StatusTimeout:
		return "⏱"
	case StatusInterrupted:
		return "⚠"
	case StatusSkippedPrecheck:
		return "–"
	case StatusMissed:
		return "⊘"
	case StatusRunning:
		return "…"
	}
	return "?"
}

// StatusLabel names a run status in French — réussie, échec, délai
// dépassé, interrompue, pré-vérification négative, manquée, en cours — as
// the interface and the end notification of a scheduled run show it; an
// unknown one is shown as is. The single table: nothing keeps a copy.
func StatusLabel(status string) string {
	switch status {
	case StatusCompleted:
		return "réussie"
	case StatusFailed:
		return "échec"
	case StatusTimeout:
		return "délai dépassé"
	case StatusInterrupted:
		return "interrompue"
	case StatusSkippedPrecheck:
		return "pré-vérification négative"
	case StatusMissed:
		return "manquée"
	case StatusRunning:
		return "en cours"
	}
	return status
}

// Verdict is the verdict of a report: its first non-empty line, trimmed —
// what the interface shows under "verdict :" in the detail pane, what the
// end notification of a scheduled run says, and what the list reads to
// colour the bullet of a completed run. "" without a line.
func Verdict(report []byte) string {
	for _, line := range strings.Split(string(report), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

// weekdayAbbr are the French abbreviations of the weekdays, in time.Weekday
// order.
var weekdayAbbr = [...]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}

// WeekdayAbbr is the French abbreviation of a weekday ("jeu." for a
// Thursday); the commands and the interface date with it.
func WeekdayAbbr(d time.Weekday) string {
	return weekdayAbbr[d]
}

// DefaultRoot returns the state root: AUTOMATIONS_STATE_DIR when set,
// otherwise $HOME/.local/state/automations.
func DefaultRoot() (string, error) {
	if d := os.Getenv("AUTOMATIONS_STATE_DIR"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.homeDir"), err)
	}
	return filepath.Join(home, ".local", "state", "automations"), nil
}

// Dir addresses the state tree rooted at Root.
type Dir struct {
	Root string
}

// RunMeta is the meta.json of one run; ID is the run directory name, filled
// when reading and returned by StartRun, never serialized.
type RunMeta struct {
	Slug            string    `json:"slug"`
	Name            string    `json:"name"`
	Agent           string    `json:"agent"`
	Model           string    `json:"model"`
	Trigger         string    `json:"trigger"`
	StartedAt       time.Time `json:"started_at"`
	FinishedAt      time.Time `json:"finished_at"`
	DurationSeconds int       `json:"duration_seconds"`
	Status          string    `json:"status"`
	Error           string    `json:"error"`
	ExitCode        int       `json:"exit_code"`
	PID             int       `json:"pid"`

	ID string `json:"-"`
}

// RunID is the run directory name for a start time: one second of
// resolution, e.g. 20261203T090005.
func RunID(t time.Time) string {
	return t.Format("20060102T150405")
}

// RunDir is the directory holding one run's meta.json and report.md.
func (d Dir) RunDir(slug, id string) string {
	return filepath.Join(d.Root, slug, "runs", id)
}

// StartRun creates runs/<id>/ for m (suffixed -2, -3… when the id already
// exists) and writes its meta.json with the running status. It returns the
// id actually used.
func (d Dir) StartRun(m RunMeta) (string, error) {
	base := RunID(m.StartedAt)
	if err := os.MkdirAll(filepath.Dir(d.RunDir(m.Slug, base)), 0o755); err != nil {
		return "", fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.runDirCreate", m.Slug), err)
	}
	id := base
	for i := 2; ; i++ {
		dir := d.RunDir(m.Slug, id)
		// os.Mkdir, not MkdirAll: creating the directory is the claim, so two
		// writers in the same second cannot share one run directory; the loser
		// gets fs.ErrExist and takes the next suffix.
		if err := os.Mkdir(dir, 0o755); err != nil {
			if !errors.Is(err, fs.ErrExist) {
				return "", fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.runDirClaim", id), err)
			}
			id = fmt.Sprintf("%s-%d", base, i)
			continue
		}
		m.Status = StatusRunning
		if err := writeJSON(filepath.Join(dir, "meta.json"), m); err != nil {
			return "", err
		}
		return id, nil
	}
}

// FinishRun rewrites the run's meta.json with the final meta supplied by the
// caller.
func (d Dir) FinishRun(slug, id string, m RunMeta) error {
	return d.writeMeta(slug, id, m)
}

// ListRuns returns the slug's runs, newest StartedAt first, ties broken by
// id ascending. A slug with no runs yields an empty list, not an error.
func (d Dir) ListRuns(slug string) ([]RunMeta, error) {
	entries, err := d.runEntries(slug)
	if err != nil {
		return nil, err
	}
	metas := make([]RunMeta, 0, len(entries))
	for _, e := range entries {
		metas = append(metas, e.meta)
	}
	sort.Slice(metas, func(i, j int) bool {
		if !metas[i].StartedAt.Equal(metas[j].StartedAt) {
			return metas[i].StartedAt.After(metas[j].StartedAt)
		}
		return metas[i].ID < metas[j].ID
	})
	return metas, nil
}

// ListRunsBetween returns the slug's runs whose StartedAt falls in
// [from, to] (inclusive, instant comparison), newest StartedAt first, ties
// broken by id ascending — the same order as ListRuns. Directory names are
// written in the automation's timezone, not the viewer's, so entries are
// prefiltered on a ±26h-widened window parsed in the local zone before the
// exact check on the stored instants: the widest gap between two UTC offsets
// is 25 h (UTC−11 against UTC+14), so 26 h covers every zone pair. A missing
// runs/ directory yields nil, nil and a corrupted meta.json is skipped as in
// ListRuns.
func (d Dir) ListRunsBetween(slug string, from, to time.Time) ([]RunMeta, error) {
	entries, err := os.ReadDir(filepath.Join(d.Root, slug, "runs"))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.runsRead", slug), err)
	}
	// Parse the base before the first "-" suffix: a -2/-3 collision id
	// carries the same start second as the unsuffixed one.
	lo := from.Add(-26 * time.Hour)
	hi := to.Add(26 * time.Hour)
	var metas []RunMeta
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		base, _, _ := strings.Cut(name, "-")
		t, err := time.ParseInLocation("20060102T150405", base, time.Local)
		if err != nil || t.Before(lo) || t.After(hi) {
			continue
		}
		m, err := d.ReadMeta(slug, name)
		if err != nil {
			continue
		}
		if m.StartedAt.Before(from) || m.StartedAt.After(to) {
			continue
		}
		metas = append(metas, m)
	}
	sort.Slice(metas, func(i, j int) bool {
		if !metas[i].StartedAt.Equal(metas[j].StartedAt) {
			return metas[i].StartedAt.After(metas[j].StartedAt)
		}
		return metas[i].ID < metas[j].ID
	})
	return metas, nil
}

// ReadMeta reads one run's meta.json and fills ID with the run id.
func (d Dir) ReadMeta(slug, id string) (RunMeta, error) {
	var m RunMeta
	b, err := os.ReadFile(filepath.Join(d.RunDir(slug, id), "meta.json"))
	if err != nil {
		return m, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.metaRead", id, slug), err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.metaCorrupt", id, slug), err)
	}
	m.ID = id
	return m, nil
}

// ReadReport reads the report.md written by a run, rapport.md for the
// runs recorded before the English name.
func (d Dir) ReadReport(slug, id string) ([]byte, error) {
	b, err := d.readArtifact(d.RunDir(slug, id), "report.md", "rapport.md")
	if err != nil {
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.reportRead", id), err)
	}
	return b, nil
}

// ReadJournal reads the journal.log written by a run, the precheck's output
// and the agent's stderr; a missed run has none, which wraps fs.ErrNotExist.
func (d Dir) ReadJournal(slug, id string) ([]byte, error) {
	b, err := d.readArtifact(d.RunDir(slug, id), "journal.log", "journal.log")
	if err != nil {
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.journalRead", id), err)
	}
	return b, nil
}

// readArtifact reads one artifact of a run directory under its English
// name, then under the French name the runs recorded before it carry.
// The returned error is the read's own, of the file it concerns:
// fs.ErrNotExist only when both names are missing. ReadReport and
// ReadJournal wrap it in the sentence the interface shows.
func (d Dir) readArtifact(runDir, english, french string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(runDir, english))
	if errors.Is(err, fs.ErrNotExist) {
		b, err = os.ReadFile(filepath.Join(runDir, french))
	}
	return b, err
}

// LatestRun returns the slug's most recent run (same order as ListRuns);
// ok is false when the slug has no run yet.
func (d Dir) LatestRun(slug string) (RunMeta, bool, error) {
	runs, err := d.ListRuns(slug)
	if err != nil {
		return RunMeta{}, false, err
	}
	if len(runs) == 0 {
		return RunMeta{}, false, nil
	}
	return runs[0], true, nil
}

// HasRunningRun reports whether the slug has a running meta whose process is
// still alive.
func (d Dir) HasRunningRun(slug string) bool {
	entries, err := d.runEntries(slug)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.meta.Status == StatusRunning && pidAlive(e.meta.PID) {
			return true
		}
	}
	return false
}

// Reconcile rewrites every running meta whose pid is dead to interrupted,
// with FinishedAt set to StartedAt, and returns how many were rewritten.
func (d Dir) Reconcile(slug string) (int, error) {
	entries, err := d.runEntries(slug)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if e.meta.Status != StatusRunning || pidAlive(e.meta.PID) {
			continue
		}
		e.meta.Status = StatusInterrupted
		e.meta.Error = i18n.T(i18n.Default(), "error.state.deadPid")
		e.meta.FinishedAt = e.meta.StartedAt
		if err := d.writeMeta(slug, e.id, e.meta); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// TickState is the daemon's last tick, persisted as tick.state.
type TickState struct {
	LastTickAt time.Time `json:"last_tick_at"`
}

// LoadTickState reads tick.state; a missing file wraps fs.ErrNotExist so the
// daemon can treat a fresh install as "never ticked".
func (d Dir) LoadTickState() (TickState, error) {
	var ts TickState
	b, err := os.ReadFile(filepath.Join(d.Root, "tick.state"))
	if err != nil {
		return ts, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.tickStateRead"), err)
	}
	if err := json.Unmarshal(b, &ts); err != nil {
		return ts, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.tickStateCorrupt"), err)
	}
	return ts, nil
}

// SaveTickState writes tick.state.
func (d Dir) SaveTickState(ts TickState) error {
	if err := os.MkdirAll(d.Root, 0o755); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.stateDirCreate"), err)
	}
	return writeJSON(filepath.Join(d.Root, "tick.state"), ts)
}

// AutomationState is the per-automation scheduling state, persisted as
// <slug>/state.json. Schedule and Timezone are the automation's values that
// next_at was computed for: a hand edit of the registry that changes either
// makes the stored next_at stale, so the tick starts the state afresh. Both
// are empty in a file written before them existed: unknown, treated the
// same as a stale state.
type AutomationState struct {
	NextAt   time.Time `json:"next_at"`
	Schedule string    `json:"schedule"`
	Timezone string    `json:"timezone"`
}

// LoadAutomationState reads <slug>/state.json; a missing file wraps
// fs.ErrNotExist.
func (d Dir) LoadAutomationState(slug string) (AutomationState, error) {
	var st AutomationState
	b, err := os.ReadFile(filepath.Join(d.Root, slug, "state.json"))
	if err != nil {
		return st, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.automationStateRead", slug), err)
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.automationStateCorrupt", slug), err)
	}
	return st, nil
}

// SaveAutomationState writes <slug>/state.json.
func (d Dir) SaveAutomationState(slug string, st AutomationState) error {
	if err := os.MkdirAll(filepath.Join(d.Root, slug), 0o755); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.automationDirCreate", slug), err)
	}
	return writeJSON(filepath.Join(d.Root, slug, "state.json"), st)
}

// RenameAutomationState renames the whole <oldSlug>/ directory (state file
// and runs included) to <newSlug>/.
func (d Dir) RenameAutomationState(oldSlug, newSlug string) error {
	if err := os.Rename(filepath.Join(d.Root, oldSlug), filepath.Join(d.Root, newSlug)); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.rename", oldSlug, newSlug), err)
	}
	return nil
}

// DeleteAutomationState removes the whole <slug>/ directory, runs included.
func (d Dir) DeleteAutomationState(slug string) error {
	if err := os.RemoveAll(filepath.Join(d.Root, slug)); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.delete", slug), err)
	}
	return nil
}

// runEntry pairs a run id with its meta.
type runEntry struct {
	id   string
	meta RunMeta
}

// runEntries reads every runs/*/meta.json, filling ID; unreadable run
// directories are skipped so one corrupted run cannot hide the others.
func (d Dir) runEntries(slug string) ([]runEntry, error) {
	entries, err := os.ReadDir(filepath.Join(d.Root, slug, "runs"))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.runsRead", slug), err)
	}
	var out []runEntry
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		m, err := d.ReadMeta(slug, e.Name())
		if err != nil {
			continue
		}
		out = append(out, runEntry{id: e.Name(), meta: m})
	}
	return out, nil
}

// writeMeta writes one run's meta.json.
func (d Dir) writeMeta(slug, id string, m RunMeta) error {
	return writeJSON(filepath.Join(d.RunDir(slug, id), "meta.json"), m)
}

// pidAlive reports whether the process is running: a nil kill signal probe,
// or EPERM when the process exists but is not ours. A non-positive pid is
// never alive: kill(0, 0) targets the caller's own process group, so a meta
// left with the zero-value PID would otherwise count as running forever.
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// writeJSON serializes v with a 2-space indent and a trailing newline, and
// puts it in place atomically: a temp file in the same directory, renamed
// over path. A crash midway leaves the previous file whole, never a torn
// state.json, which would silence an automation until hand-fixed.
func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.serialize", filepath.Base(path)), err)
	}
	b = append(b, '\n')
	tmp := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.write", filepath.Base(path)), err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.renameIntoPlace", filepath.Base(path)), err)
	}
	return nil
}

// DeleteRun removes one run's directory with its files.
func (d Dir) DeleteRun(slug, id string) error {
	if err := os.RemoveAll(d.RunDir(slug, id)); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.state.deleteRun", id, slug), err)
	}
	return nil
}
