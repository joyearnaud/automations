package runner_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/agent"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
)

// fakeNotifier records what it is asked to post, and whether the context
// of each post was still alive; err makes every post fail.
type fakeNotifier struct {
	posted []notify.Notification
	live   []bool
	err    error
}

func (f *fakeNotifier) Notify(ctx context.Context, n notify.Notification) error {
	f.posted = append(f.posted, n)
	f.live = append(f.live, ctx.Err() == nil)
	return f.err
}

// steppingClock advances by step at every reading: Execute reads it twice,
// so every run lasts step.
type steppingClock struct {
	start time.Time
	step  time.Duration
	calls int
}

func (c *steppingClock) Now() time.Time {
	c.calls++
	return c.start.Add(time.Duration(c.calls-1) * c.step)
}

// notifiedRunner is newTestRunner whose clock gives every run a length of
// length (0: a run that ends as soon as it starts) and whose notifier
// records what is posted.
func notifiedRunner(t *testing.T, length time.Duration) (*runner.Runner, registry.Store, *fakeNotifier) {
	t.Helper()
	r, st, sd := newTestRunner(t)
	if length > 0 {
		r = runner.New(st, sd, &steppingClock{start: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC), step: length})
		r.SetTimeoutUnit(20 * time.Millisecond)
	}
	nf := &fakeNotifier{}
	r.SetNotifier(nf)
	return r, st, nf
}

// execSeen is fakeExec, which remembers how many notifications had been
// posted when the agent was launched.
type execSeen struct {
	fakeExec
	nf         *fakeNotifier
	postsAtRun int
}

func (e *execSeen) Run(ctx context.Context, plan agent.Plan, cwd string, so, se io.Writer) (int, error) {
	e.postsAtRun = len(e.nf.posted)
	return e.fakeExec.Run(ctx, plan, cwd, so, se)
}

// A scheduled run posts its start before the agent is launched, and its
// end once recorded: the status with the length of the run, and the first
// non-empty line of the report, the verdict.
func TestExecute_scheduledRunNotifiesStartAndEnd(t *testing.T) {
	r, st, nf := notifiedRunner(t, 4*time.Minute)
	x := &execSeen{fakeExec: fakeExec{stdout: []byte("\n   \n🟢 Sauvegarde — aujourd'hui, 9 h\n**Dossiers** : 18/18 copiés\n"), code: 0}, nf: nf}
	r.SetExecutor(x)
	mustSave(t, st, commandAutomation(t, "backup", "x"))
	m, err := r.Execute(context.Background(), "backup", state.TriggerSchedule)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	if x.postsAtRun != 1 {
		t.Errorf("%d notifications posted when the agent was launched, want the start one alone", x.postsAtRun)
	}
	want := []notify.Notification{
		{Title: "Faux backup", Subtitle: "exécution lancée à 10:00", Message: "commande shell · au plus 60 min"},
		{Title: "Faux backup", Subtitle: "✓ réussie · 4 min", Message: "🟢 Sauvegarde — aujourd'hui, 9 h"},
	}
	if !reflect.DeepEqual(nf.posted, want) {
		t.Errorf("posted =\n%+v\nwant\n%+v", nf.posted, want)
	}
}

// A manual run posts nothing: whoever launched it is watching it. Any
// trigger but schedule is manual, as Execute normalises it.
func TestExecute_manualRunPostsNothing(t *testing.T) {
	for _, trigger := range []string{state.TriggerManual, "bogus"} {
		r, st, nf := notifiedRunner(t, 4*time.Minute)
		mustSave(t, st, commandAutomation(t, "backup", "printf 'rapport ok'"))
		m, err := r.Execute(context.Background(), "backup", trigger)
		if err != nil || m.Status != state.StatusCompleted {
			t.Fatalf("trigger %q: meta = %+v, err = %v", trigger, m, err)
		}
		if len(nf.posted) != 0 {
			t.Errorf("trigger %q posted %+v", trigger, nf.posted)
		}
	}
}

// A run the precheck skips never launches an agent, and says nothing.
func TestExecute_precheckSkipPostsNothing(t *testing.T) {
	r, st, nf := notifiedRunner(t, 0)
	a := commandAutomation(t, "backup", "printf 'rapport'")
	a.Precheck = "exit 1"
	mustSave(t, st, a)
	m, err := r.Execute(context.Background(), "backup", state.TriggerSchedule)
	if err != nil || m.Status != state.StatusSkippedPrecheck {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	if len(nf.posted) != 0 {
		t.Errorf("a skipped run posted %+v", nf.posted)
	}
}

// Without a verdict to show, the end banner gives the reason of the
// failure; with a partial report, the line, then the reason.
func TestExecute_failedRunTellsWhy(t *testing.T) {
	cases := map[string]struct{ command, message string }{
		"empty report":   {"true", "rapport vide"},
		"partial report": {"printf 'partiel'; exit 3", "partiel — code de sortie 3"},
	}
	for name, tc := range cases {
		r, st, nf := notifiedRunner(t, 0)
		mustSave(t, st, commandAutomation(t, "backup", tc.command))
		m, err := r.Execute(context.Background(), "backup", state.TriggerSchedule)
		if err != nil || m.Status != state.StatusFailed {
			t.Fatalf("%s: meta = %+v, err = %v", name, m, err)
		}
		want := []notify.Notification{
			{Title: "Faux backup", Subtitle: "exécution lancée à 10:00", Message: "commande shell · au plus 60 min"},
			{Title: "Faux backup", Subtitle: "✗ échec", Message: tc.message},
		}
		if !reflect.DeepEqual(nf.posted, want) {
			t.Errorf("%s: posted =\n%+v\nwant\n%+v", name, nf.posted, want)
		}
	}
}

// A run that ctrl+c interrupts announces its end like the others. The
// interruption cancelled the run's context: both banners are posted with a
// context of their own, or they could never leave. (`sleep 300`, never
// `sleep 30`: runner_test.go skips one of its tests while a process of
// that name runs.)
func TestExecute_interruptedRunStillNotifies(t *testing.T) {
	r, st, nf := notifiedRunner(t, 0)
	mustSave(t, st, commandAutomation(t, "annulee", "sleep 300"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m, err := r.Execute(ctx, "annulee", state.TriggerSchedule)
	if err != nil || m.Status != state.StatusInterrupted || m.Error != "annulée" {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	want := notify.Notification{Title: "Faux annulee", Subtitle: "⚠ interrompue", Message: "annulée"}
	if len(nf.posted) != 2 || nf.posted[1] != want {
		t.Errorf("posted =\n%+v\nwant the end %+v", nf.posted, want)
	}
	if !nf.live[0] || !nf.live[1] {
		t.Errorf("posted with a dead context: live = %v, want both alive", nf.live)
	}
}

// A notifier that fails changes nothing: the run is completed and Execute
// returns no error. Each failure is one log line, the slug first.
func TestExecute_notifierFailureChangesNothing(t *testing.T) {
	r, st, nf := notifiedRunner(t, 0)
	nf.err = errors.New("osascript a échoué (execution error: Not authorized to send Apple events to System Events. (-1743))")
	var buf bytes.Buffer
	r.Log = log.New(&buf, "", 0)
	mustSave(t, st, commandAutomation(t, "backup", "printf 'rapport ok'"))
	m, err := r.Execute(context.Background(), "backup", state.TriggerSchedule)
	if err != nil || m.Status != state.StatusCompleted || m.ExitCode != 0 {
		t.Errorf("meta = %+v, err = %v", m, err)
	}
	if n := strings.Count(buf.String(), "backup: notification impossible ("+nf.err.Error()+")\n"); n != 2 {
		t.Errorf("log = %q, want the two failures", buf.String())
	}
}

// The agent is nowhere in the PATH — a fresh machine without pi: the run
// is recorded failed with the reason, and the only banner is the end one,
// which carries it: nothing was launched, so there is no start banner.
func TestExecute_missingAgentNotifiesTheFailureOnly(t *testing.T) {
	r, st, nf := notifiedRunner(t, 0)
	a := commandAutomation(t, "sans-agent", "x")
	a.Agent, a.Command = "pi", ""
	mustSave(t, st, a)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", "/nonexistent")
	r.SetExecutor(nil) // the production executor, as a scheduled run has it
	m, err := r.Execute(context.Background(), "sans-agent", state.TriggerSchedule)
	if err != nil || m.Status != state.StatusFailed || !strings.Contains(m.Error, "« pi » introuvable") {
		t.Fatalf("meta = %+v, err = %v", m, err)
	}
	want := []notify.Notification{{Title: "Faux sans-agent", Subtitle: "✗ échec", Message: m.Error}}
	if !reflect.DeepEqual(nf.posted, want) {
		t.Errorf("posted =\n%+v\nwant\n%+v", nf.posted, want)
	}
}
