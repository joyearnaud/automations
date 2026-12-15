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

// RunColor gives a completed run the colour of the sign its verdict opens
// with; a completed one without a signed verdict, or without a readable
// report, keeps green, and a run that did not complete keeps the colour of
// its status whatever its report says.
func TestRunColor(t *testing.T) {
	green, red, orange := tui.StatusColor(state.StatusCompleted), tui.StatusColor(state.StatusFailed), tui.StatusColor(state.StatusTimeout)
	for _, tc := range []struct {
		status, verdict string
		want            lipgloss.Color
	}{
		{state.StatusCompleted, "🟢 done", green},
		{state.StatusCompleted, "🟡 partly done", lipgloss.Color("11")},
		{state.StatusCompleted, "⚠️ partly done", lipgloss.Color("11")},
		{state.StatusCompleted, "🔴 failed", red},
		{state.StatusCompleted, "done, no sign", green},
		{state.StatusCompleted, "", green},
		{state.StatusTimeout, "🔴 failed", orange},
		{state.StatusFailed, "🟢 done", red},
		{"", "", lipgloss.Color("241")},
	} {
		if got := tui.RunColor(tc.status, tc.verdict); got != tc.want {
			t.Errorf("RunColor(%q, %q) = %s, want %s", tc.status, tc.verdict, got, tc.want)
		}
	}
}

// RunMark is the sign of the verdict for a completed run whose report
// opens with one of the three circles, in its own colour on the terminal;
// the status glyph otherwise — ✓ for a completed run without such a sign,
// ⚠️ being the glyph of an interrupted run.
func TestRunMark(t *testing.T) {
	for _, tc := range []struct{ status, verdict, want string }{
		{state.StatusCompleted, "🟢 done", "🟢"},
		{state.StatusCompleted, "🟡 partly done", "🟡"},
		{state.StatusCompleted, "🔴 failed", "🔴"},
		{state.StatusCompleted, "⚠️ partly done", "✓"},
		{state.StatusCompleted, "done, no sign", "✓"},
		{state.StatusCompleted, "", "✓"},
		{state.StatusFailed, "🔴 failed", "✗"},
		{state.StatusTimeout, "🟢 done", "⏱"},
		{"", "", "?"},
	} {
		if got := tui.RunMark(tc.status, tc.verdict); got != tc.want {
			t.Errorf("RunMark(%q, %q) = %q, want %q", tc.status, tc.verdict, got, tc.want)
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
