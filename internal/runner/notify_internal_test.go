package runner

import (
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

var paris, _ = time.LoadLocation("Europe/Paris")

// The start banner says what is launched and under which ceiling, at the
// automation's local time; the model shows between parentheses only when
// one is set.
func TestStartedNotification(t *testing.T) {
	r := New(registry.Store{}, state.Dir{}, nil)
	m := state.RunMeta{StartedAt: time.Date(2026, 12, 9, 9, 11, 0, 0, paris)}
	cases := map[string]struct{ agent, model, message string }{
		"pi with a model":   {registry.AgentPi, "zai/glm-5.3-flash", "pi agent (zai/glm-5.3-flash) · at most 60 min"},
		"pi":                {registry.AgentPi, "", "pi agent · at most 60 min"},
		"ante with a model": {registry.AgentAnte, "opus", "ante agent (opus) · at most 60 min"},
		"ante":              {registry.AgentAnte, "", "ante agent · at most 60 min"},
		"command":           {registry.AgentCommand, "", "shell command · at most 60 min"},
	}
	for name, tc := range cases {
		a := registry.Automation{Name: "Document backup", Agent: tc.agent, Model: tc.model, TimeoutMinutes: 60}
		want := notify.Notification{Title: "Document backup", Subtitle: "run started at 09:11", Message: tc.message}
		if got := r.startedNotification(a, m); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
}

// The end banner says the status and, when the run lasted, how long. Its
// message is the report's first non-empty line, else the reason; both when
// a partial report came before the failure.
func TestFinishedNotification(t *testing.T) {
	r := New(registry.Store{}, state.Dir{}, nil)
	a := registry.Automation{Name: "N"}
	cases := map[string]struct {
		m      state.RunMeta
		report string
		want   notify.Notification
	}{
		"completed": {
			m:      state.RunMeta{Status: state.StatusCompleted, DurationSeconds: 240},
			report: "\n   \n🟢 Backup — today, 9 h\n**Folders**: 18/18 copied\n",
			want:   notify.Notification{Title: "N", Subtitle: "✓ completed · 4 min", Message: "🟢 Backup — today, 9 h"},
		},
		"no length": {
			m:    state.RunMeta{Status: state.StatusCompleted},
			want: notify.Notification{Title: "N", Subtitle: "✓ completed"},
		},
		"failed, empty report": {
			m:    state.RunMeta{Status: state.StatusFailed, Error: "empty report", DurationSeconds: 1},
			want: notify.Notification{Title: "N", Subtitle: "✗ failed · 1 s", Message: "empty report"},
		},
		"failed, partial report": {
			m:      state.RunMeta{Status: state.StatusFailed, ExitCode: 3, Error: "exit code 3", DurationSeconds: 12 * 60},
			report: "partial",
			want:   notify.Notification{Title: "N", Subtitle: "✗ failed · 12 min", Message: "partial — exit code 3"},
		},
		// Delay rounds up to the hour: the ceiling of 60 min reads 1 h.
		"timeout": {
			m:    state.RunMeta{Status: state.StatusTimeout, Error: "cap of 60 min reached", DurationSeconds: 60 * 60},
			want: notify.Notification{Title: "N", Subtitle: "⏱ timed out · 1 h", Message: "cap of 60 min reached"},
		},
		"interrupted": {
			m:    state.RunMeta{Status: state.StatusInterrupted, Error: "cancelled"},
			want: notify.Notification{Title: "N", Subtitle: "⚠ interrupted", Message: "cancelled"},
		},
		"blank report": {
			m:      state.RunMeta{Status: state.StatusFailed, Error: "exit code 1"},
			report: " \n\t\n",
			want:   notify.Notification{Title: "N", Subtitle: "✗ failed", Message: "exit code 1"},
		},
	}
	for name, tc := range cases {
		if got := r.finishedNotification(a, tc.m, []byte(tc.report)); got != tc.want {
			t.Errorf("%s: %+v, want %+v", name, got, tc.want)
		}
	}
}

// The missed banner says when the slot was due, in the schedule's location,
// how late the clock is and the catch-up window it exceeded.
func TestMissedNotification(t *testing.T) {
	r := New(registry.Store{}, state.Dir{}, nil)
	slot := time.Date(2026, 12, 9, 9, 0, 0, 0, paris)
	cases := map[string]struct {
		late, grace time.Duration
		message     string
	}{
		"hours":    {13 * time.Hour, 12 * time.Hour, "scheduled on 12/09 at 09:00 · 13 h late, catch-up window 12 h"},
		"minutes":  {5*time.Hour + 5*time.Minute, time.Hour, "scheduled on 12/09 at 09:00 · 5 h 5 min late, catch-up window 1 h"},
		"no grace": {2 * time.Minute, 0, "scheduled on 12/09 at 09:00 · 2 min late"},
	}
	for name, tc := range cases {
		want := notify.Notification{Title: "N", Subtitle: "⊘ missed slot", Message: tc.message}
		if got := r.missedNotification(registry.Automation{Name: "N"}, slot, tc.late, tc.grace); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
}

// Every outcome of a launched run announces itself but a precheck that
// skipped it: nothing started, nothing to announce.
func TestNotifiable(t *testing.T) {
	cases := map[string]bool{state.StatusCompleted: true, state.StatusFailed: true, state.StatusTimeout: true, state.StatusInterrupted: true, state.StatusSkippedPrecheck: false, state.StatusMissed: false, state.StatusRunning: false}
	for status, want := range cases {
		if got := notifiable(status); got != want {
			t.Errorf("notifiable(%q) = %v", status, got)
		}
	}
}

// New builds a runner without a notifier: nothing posts until SetNotifier,
// so the runner the interface builds, bare, never notifies.
func TestNew_hasNoNotifier(t *testing.T) {
	if n := New(registry.Store{}, state.Dir{}, nil).Notifier(); n != nil {
		t.Errorf("Notifier() = %#v, want nil", n)
	}
}
