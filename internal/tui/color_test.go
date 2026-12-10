package tui_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/joyearnaud/automations/internal/state"
	"github.com/joyearnaud/automations/internal/tui"
)

// The table is the design's: one ANSI 256 code per status, dimmed without a
// run or for an unknown one.
func TestStatusColor(t *testing.T) {
	cases := map[string]string{state.StatusCompleted: "10", state.StatusFailed: "9", state.StatusTimeout: "214", state.StatusInterrupted: "11", state.StatusSkippedPrecheck: "8", state.StatusMissed: "8", state.StatusRunning: "12", "": "241", "bogus": "241"}
	for status, want := range cases {
		if got := string(tui.StatusColor(status)); got != want {
			t.Errorf("StatusColor(%q) = %s, want %s", status, got, want)
		}
	}
}

// On a forced profile the colour reaches the terminal. lipgloss writes the
// palette entries 0-15 as the SGR 90-97 codes, so 10, the bright green of a
// completed run, is the sequence 92; 214 keeps its ANSI 256 form. The
// profile is restored, so the rest of the suite renders without a sequence.
func TestStatusColor_rendersEscapeOnForcedProfile(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	if got := lipgloss.NewStyle().Foreground(tui.StatusColor(state.StatusCompleted)).Render("●"); !strings.HasPrefix(got, "\x1b[92m") {
		t.Errorf("no bright-green sequence for completed: %q", got)
	}
	if got := lipgloss.NewStyle().Foreground(tui.StatusColor(state.StatusTimeout)).Render("⏱"); !strings.HasPrefix(got, "\x1b[38;5;214m") {
		t.Errorf("no ANSI 256 sequence for timeout: %q", got)
	}
}
