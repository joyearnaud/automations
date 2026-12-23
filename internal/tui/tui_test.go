package tui

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

func TestClockInstalled(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		if clockInstalled() {
			t.Fatal("clockInstalled() = true, want false when LaunchAgents is absent")
		}
	})

	t.Run("unrelated_plist_only", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		dir := filepath.Join(home, "Library", "LaunchAgents")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "com.example.other.plist"), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if clockInstalled() {
			t.Fatal("clockInstalled() = true, want false when only an unrelated plist is present")
		}
	})

	t.Run("new_label_present", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		dir := filepath.Join(home, "Library", "LaunchAgents")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, state.LaunchdPlistName), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if !clockInstalled() {
			t.Fatalf("clockInstalled() = false, want true when %s is present", state.LaunchdPlistName)
		}
	})
}

type failingInhibitor struct{ err error }

func (f failingInhibitor) Acquire(context.Context, int) (func(), error) { return nil, f.err }

func TestNewTUIRunner_discardsLogsAndWiresCaffeinate(t *testing.T) {
	st := registry.Store{Dir: t.TempDir()}
	sd := state.Dir{Root: t.TempDir()}
	r := newTUIRunner(st, sd, i18n.English)
	if r.Inhibitor() == nil {
		t.Fatal("newTUIRunner did not wire a sleep inhibitor")
	}

	// Replace with a failing inhibitor so no host binary runs, and verify
	// warnings go to journal.log without leaking to log.Default() (os.Stderr),
	// which would corrupt the Bubble Tea alternate screen.
	r.SetInhibitor(failingInhibitor{err: errors.New("cannot run caffeinate (stub)")})
	var defaultLog bytes.Buffer
	prevOut := log.Writer()
	log.SetOutput(&defaultLog)
	defer log.SetOutput(prevOut)

	a := registry.Automation{
		Slug:                   "demo",
		Name:                   "Demo",
		Enabled:                true,
		Agent:                  registry.AgentCommand,
		Command:                "printf 'ok'",
		Cwd:                    t.TempDir(),
		Schedule:               "hourly",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Caffeinate:             true,
		Prompt:                 "p",
	}
	if err := st.Save(a); err != nil {
		t.Fatal(err)
	}
	m, err := r.Execute(context.Background(), "demo", state.TriggerManual)
	if err != nil || m.Status != state.StatusCompleted {
		t.Fatalf("Execute = (%+v, %v), want completed", m, err)
	}
	if defaultLog.Len() != 0 {
		t.Errorf("TUI runner wrote to log.Default(): %q, want empty", defaultLog.String())
	}
	journal, err := os.ReadFile(filepath.Join(sd.RunDir("demo", m.ID), "journal.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(journal), "warning: cannot run caffeinate (stub)") {
		t.Errorf("journal.log = %q, want caffeinate warning", string(journal))
	}
}
