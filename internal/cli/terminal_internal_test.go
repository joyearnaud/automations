package cli

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/joyearnaud/automations/internal/state"
)

// characterDevice is a file open on a character device, what isTerminal
// takes for a terminal: /dev/null is one on macOS and Linux.
func characterDevice(t *testing.T) *os.File {
	t.Helper()
	f, err := os.OpenFile("/dev/null", os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("no character device to test with: %v", err)
	}
	t.Cleanup(func() { f.Close() })
	if info, err := f.Stat(); err != nil || info.Mode()&os.ModeCharDevice == 0 {
		t.Skip("/dev/null is not a character device here")
	}
	return f
}

// NO_COLOR switches the colours of list off on a terminal, set even empty;
// nothing but a terminal gets them.
func TestColorsOn_noColor(t *testing.T) {
	tty := characterDevice(t)
	if !colorsOn(tty) {
		t.Error("a terminal without NO_COLOR gets the colours")
	}
	t.Setenv("NO_COLOR", "")
	if colorsOn(tty) {
		t.Error("NO_COLOR set empty must switch the colours off")
	}
	t.Setenv("NO_COLOR", "1")
	if colorsOn(tty) {
		t.Error("NO_COLOR set must switch the colours off")
	}
	if colorsOn(&bytes.Buffer{}) {
		t.Error("a buffer never gets the colours")
	}
}

// With the colours on, the DERNIER cell colours its mark, and only it, as
// the interface does: the sign of the verdict for a completed run whose
// report opens with one of the three circles, the status glyph otherwise
// (✓ without a verdict line), in tui.RunColor's colour; a slug that never
// ran shows a dimmed ∅. The profile is forced and restored as in the tui
// tests.
func TestLastRun_colorsTheMarkOnly(t *testing.T) {
	sd := state.Dir{Root: t.TempDir()}
	started := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	for slug, report := range map[string]string{"backup": "", "nasj": "🟡 Nasj — dégradé\n– Conteneurs : 18/18\n", "panne": "🔴 Sauvegarde — en panne\n"} {
		run := state.RunMeta{Slug: slug, StartedAt: started, Status: state.StatusCompleted}
		id, err := sd.StartRun(run)
		if err != nil {
			t.Fatal(err)
		}
		if err := sd.FinishRun(slug, id, run); err != nil {
			t.Fatal(err)
		}
		if report != "" {
			if err := os.WriteFile(sd.RunDir(slug, id)+"/rapport.md", []byte(report), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	for _, tc := range []struct {
		slug string
		want string
	}{
		{"backup", "\x1b[92m✓\x1b[0m 03/12 09:00"}, // completed, no verdict line: the status glyph, green
		{"nasj", "\x1b[93m🟡\x1b[0m 03/12 09:00"},   // completed, 🟡 verdict: the sign, yellow
		{"panne", "\x1b[91m🔴\x1b[0m 03/12 09:00"},  // completed, 🔴 verdict: the sign, red
		{"jamais", "\x1b[38;5;241m∅\x1b[0m"},
	} {
		got, err := lastRun(sd, tc.slug, time.UTC, true)
		if err != nil || got != tc.want {
			t.Errorf("%s: lastRun = %q, %v; want %q", tc.slug, got, err, tc.want)
		}
	}
	if got, err := lastRun(sd, "nasj", time.UTC, false); err != nil || got != "🟡 03/12 09:00" {
		t.Errorf("without the colours: lastRun = %q, %v", got, err)
	}
}
