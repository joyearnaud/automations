package tui

import (
	"context"
	"errors"
	"io/fs"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// errDemoReadOnly is answered by every write and RunNow on the demonstration.
var errDemoReadOnly = errors.New("la démonstration n'agit pas")

// demoParis is the demonstration's timezone, Europe/Paris; the fallback
// matches CET (UTC+1) in December if the zoneinfo database is absent.
func demoParis() *time.Location {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return time.FixedZone("Europe/Paris", 3600)
	}
	return loc
}

// demoNow is the demonstration's clock: Thursday 2026-12-10 10:07:00 Europe/Paris.
func demoNow() time.Time {
	return time.Date(2026, time.December, 10, 10, 7, 0, 0, demoParis())
}

// demoAutomations returns the three examples of the repository, sorted by
// slug, as registry.Decode reads them (TestDemoRegistry_matchesTheExamples).
func demoAutomations() []registry.Automation {
	return []registry.Automation{
		{
			Slug:                   "backup",
			Name:                   "Nightly backup",
			Enabled:                true,
			Agent:                  registry.AgentCommand,
			Model:                  "",
			Command:                "rsync -a --delete ~/Documents/ /Volumes/Backup/Documents/",
			Cwd:                    "~",
			Schedule:               "daily 23:00",
			Timezone:               "Europe/Paris",
			GraceMinutes:           720,
			TimeoutMinutes:         60,
			Precheck:               "test -d /Volumes/Backup",
			PrecheckTimeoutSeconds: 60,
			Caffeinate:             true,
			Prompt:                 "Copies Documents to the backup drive with rsync. The report lists the\ntransferred files.\n",
		},
		{
			Slug:                   "inventory",
			Name:                   "Old downloads inventory",
			Enabled:                true,
			Agent:                  registry.AgentPi,
			Model:                  "",
			Command:                "",
			Cwd:                    "~/Downloads",
			Schedule:               "weekly mon 11:00",
			Timezone:               "Europe/Paris",
			GraceMinutes:           720,
			TimeoutMinutes:         60,
			Precheck:               "",
			PrecheckTimeoutSeconds: 60,
			Caffeinate:             true,
			Prompt:                 "List the files of this folder older than one year, grouped by type, largest first.\nFor each group, propose what to archive or delete. Change nothing.\nStart your answer with one line: 🟢 done, 🟡 partly done, or 🔴 failed.\n",
		},
		{
			Slug:                   "status",
			Name:                   "Morning status report",
			Enabled:                true,
			Agent:                  registry.AgentCommand,
			Model:                  "",
			Command:                "uptime; df -h / | tail -1",
			Cwd:                    "~",
			Schedule:               "weekdays 09:00",
			Timezone:               "Europe/Paris",
			GraceMinutes:           720,
			TimeoutMinutes:         60,
			Precheck:               "",
			PrecheckTimeoutSeconds: 60,
			Caffeinate:             true,
			Prompt:                 "Runs `uptime` and `df -h /`: the report is their output, kept as is.\n",
		},
	}
}

// demoActions is Actions over the demonstration, in memory: the runs and the
// reports below; every write and RunNow answer errors.New("la démonstration n'agit pas").
type demoActions struct{}

func (demoActions) Items() ([]registry.Automation, error) {
	return demoAutomations(), nil
}

func (demoActions) RunNow(context.Context, string) (state.RunMeta, error) {
	return state.RunMeta{}, errDemoReadOnly
}

func (demoActions) SetEnabled(string, bool) error    { return errDemoReadOnly }
func (demoActions) Save(registry.Automation) error   { return errDemoReadOnly }
func (demoActions) Delete(string) error              { return errDemoReadOnly }
func (demoActions) DeleteState(string) error         { return errDemoReadOnly }
func (demoActions) RenameState(string, string) error { return errDemoReadOnly }

func (demoActions) Runs(slug string) ([]state.RunMeta, error) {
	paris := demoParis()
	autos := demoAutomations()
	switch slug {
	case "backup":
		a := autos[0]
		return []state.RunMeta{
			demoRun(a, time.Date(2026, time.December, 9, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 8, 23, 0, 0, 0, paris), 738, state.StatusFailed, 23, "code de sortie 23"),
			demoRun(a, time.Date(2026, time.December, 7, 23, 0, 0, 0, paris), 3600, state.StatusTimeout, 0, "plafond de 60 min atteint"),
			demoRun(a, time.Date(2026, time.December, 6, 23, 0, 0, 0, paris), 0, state.StatusSkippedPrecheck, 0, "pré-vérification: code de sortie 1"),
			demoRun(a, time.Date(2026, time.December, 5, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 4, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 3, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 2, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 1, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.November, 30, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.November, 29, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.November, 28, 23, 0, 4, 0, paris), 246, state.StatusCompleted, 0, ""),
		}, nil
	case "inventory":
		a := autos[1]
		return []state.RunMeta{
			demoRun(a, time.Date(2026, time.December, 7, 11, 0, 0, 0, paris), 0, state.StatusMissed, 0, "manquée : 13 h de retard, délai 12 h"),
			demoRun(a, time.Date(2026, time.November, 30, 11, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		}, nil
	case "status":
		a := autos[2]
		return []state.RunMeta{
			demoRun(a, time.Date(2026, time.December, 10, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 4, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 3, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 2, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.December, 1, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.November, 30, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
			demoRun(a, time.Date(2026, time.November, 27, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		}, nil
	}
	return nil, nil
}

func (demoActions) Report(slug, id string) (string, error) {
	switch slug + "/" + id {
	case "backup/20261209T230004":
		return `🟢 Backup done — 3 files transferred

Documents/
├── notes.md      updated
├── budget.ods    updated
└── invoices/     new`, nil
	case "backup/20261208T230000":
		return "🟡 Partial transfer — some files vanished before the copy", nil
	case "status/20261210T090000":
		// Opens with 🟡: in the captures, the ✓ at the end of the row is yellow.
		return `🟡 Machine up 9 days — disk 81 % used
10:09:01 up 9 days,  4:12,  2 users,  load averages: 1.02 1.18 1.05
/dev/disk3s1s1  410Gi  331Gi  77Gi   81%   /`, nil
	}
	return "", fs.ErrNotExist
}

func (demoActions) Journal(string, string) (string, error) {
	return "", fs.ErrNotExist
}

// RunsBetween filters Runs, kept newest first, on StartedAt in [from, to]
// (inclusive).
func (demo demoActions) RunsBetween(slug string, from, to time.Time) ([]state.RunMeta, error) {
	runs, err := demo.Runs(slug)
	if err != nil {
		return nil, err
	}
	var got []state.RunMeta
	for _, r := range runs {
		if !r.StartedAt.Before(from) && !r.StartedAt.After(to) {
			got = append(got, r)
		}
	}
	return got, nil
}

func (demoActions) NextAt(slug string) (time.Time, error) {
	paris := demoParis()
	switch slug {
	case "backup":
		return time.Date(2026, time.December, 10, 23, 0, 0, 0, paris), nil
	case "inventory":
		return time.Date(2026, time.December, 14, 11, 0, 0, 0, paris), nil
	case "status":
		return time.Date(2026, time.December, 11, 9, 0, 0, 0, paris), nil
	}
	return time.Time{}, nil
}

func (demoActions) TickState() (state.TickState, error) {
	return state.TickState{LastTickAt: time.Date(2026, time.December, 10, 10, 6, 20, 0, demoParis())}, nil
}

func (demoActions) Warning() string { return "" }

func demoRun(a registry.Automation, started time.Time, seconds int, status string, exitCode int, errMsg string) state.RunMeta {
	return state.RunMeta{
		Slug:            a.Slug,
		Name:            a.Name,
		Agent:           a.Agent,
		Model:           a.Model,
		Trigger:         state.TriggerSchedule,
		StartedAt:       started,
		FinishedAt:      started.Add(time.Duration(seconds) * time.Second),
		DurationSeconds: seconds,
		Status:          status,
		Error:           errMsg,
		ExitCode:        exitCode,
		PID:             0,
		ID:              state.RunID(started),
	}
}

// newSnapshotModel builds the model over demoActions and demoNow, pins the
// demonstration's timezone so the captures never follow the machine's, loads
// it (reload) and sizes it. Its messages are the language given: a zero
// language renders English, the committed French captures pass French.
func newSnapshotModel(width, height int, lang i18n.Language) *model {
	m := newModelWith(nil, state.RunMeta{}, TickInfo{}, true, lang)
	m.act = demoActions{}
	m.now = demoNow
	m.loc = demoParis()
	m.reload()
	m.width, m.height = width, height
	m.resize()
	return m
}
