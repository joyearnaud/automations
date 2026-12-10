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
	m := state.RunMeta{StartedAt: time.Date(2026, 12, 9, 9, 11, 0, 0, paris)}
	cases := map[string]struct{ agent, model, message string }{
		"pi with a model":   {registry.AgentPi, "zai/glm-5.3-flash", "agent pi (zai/glm-5.3-flash) · au plus 60 min"},
		"pi":                {registry.AgentPi, "", "agent pi · au plus 60 min"},
		"ante with a model": {registry.AgentAnte, "opus", "agent ante (opus) · au plus 60 min"},
		"ante":              {registry.AgentAnte, "", "agent ante · au plus 60 min"},
		"command":           {registry.AgentCommand, "", "commande shell · au plus 60 min"},
	}
	for name, tc := range cases {
		a := registry.Automation{Name: "Sauvegarde de documents", Agent: tc.agent, Model: tc.model, TimeoutMinutes: 60}
		want := notify.Notification{Title: "Sauvegarde de documents", Subtitle: "exécution lancée à 09:11", Message: tc.message}
		if got := startedNotification(a, m); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
}

// The end banner says the status and, when the run lasted, how long. Its
// message is the report's first non-empty line, else the reason; both when
// a partial report came before the failure.
func TestFinishedNotification(t *testing.T) {
	a := registry.Automation{Name: "N"}
	cases := map[string]struct {
		m      state.RunMeta
		report string
		want   notify.Notification
	}{
		"completed": {
			m:      state.RunMeta{Status: state.StatusCompleted, DurationSeconds: 240},
			report: "\n   \n🟢 Sauvegarde — aujourd'hui, 9 h\n**Dossiers** : 18/18 copiés\n",
			want:   notify.Notification{Title: "N", Subtitle: "✓ réussie · 4 min", Message: "🟢 Sauvegarde — aujourd'hui, 9 h"},
		},
		"no length": {
			m:    state.RunMeta{Status: state.StatusCompleted},
			want: notify.Notification{Title: "N", Subtitle: "✓ réussie"},
		},
		"failed, empty report": {
			m:    state.RunMeta{Status: state.StatusFailed, Error: "rapport vide", DurationSeconds: 1},
			want: notify.Notification{Title: "N", Subtitle: "✗ échec · 1 s", Message: "rapport vide"},
		},
		"failed, partial report": {
			m:      state.RunMeta{Status: state.StatusFailed, ExitCode: 3, Error: "code de sortie 3", DurationSeconds: 12 * 60},
			report: "partiel",
			want:   notify.Notification{Title: "N", Subtitle: "✗ échec · 12 min", Message: "partiel — code de sortie 3"},
		},
		// Delay rounds up to the hour: the ceiling of 60 min reads 1 h.
		"timeout": {
			m:    state.RunMeta{Status: state.StatusTimeout, Error: "plafond de 60 min atteint", DurationSeconds: 60 * 60},
			want: notify.Notification{Title: "N", Subtitle: "⏱ délai dépassé · 1 h", Message: "plafond de 60 min atteint"},
		},
		"interrupted": {
			m:    state.RunMeta{Status: state.StatusInterrupted, Error: "annulée"},
			want: notify.Notification{Title: "N", Subtitle: "⚠ interrompue", Message: "annulée"},
		},
		"blank report": {
			m:      state.RunMeta{Status: state.StatusFailed, Error: "code de sortie 1"},
			report: " \n\t\n",
			want:   notify.Notification{Title: "N", Subtitle: "✗ échec", Message: "code de sortie 1"},
		},
	}
	for name, tc := range cases {
		if got := finishedNotification(a, tc.m, []byte(tc.report)); got != tc.want {
			t.Errorf("%s: %+v, want %+v", name, got, tc.want)
		}
	}
}

// The missed banner says when the slot was due, in the schedule's location,
// how late the clock is and the catch-up window it exceeded.
func TestMissedNotification(t *testing.T) {
	slot := time.Date(2026, 12, 9, 9, 0, 0, 0, paris)
	cases := map[string]struct {
		late, grace time.Duration
		message     string
	}{
		"hours":    {13 * time.Hour, 12 * time.Hour, "prévue le 09/12 à 09:00 · 13 h de retard, délai de rattrapage 12 h"},
		"minutes":  {5*time.Hour + 5*time.Minute, time.Hour, "prévue le 09/12 à 09:00 · 5 h 5 min de retard, délai de rattrapage 1 h"},
		"no grace": {2 * time.Minute, 0, "prévue le 09/12 à 09:00 · 2 min de retard"},
	}
	for name, tc := range cases {
		want := notify.Notification{Title: "N", Subtitle: "⊘ créneau manqué", Message: tc.message}
		if got := missedNotification(registry.Automation{Name: "N"}, slot, tc.late, tc.grace); got != want {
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
