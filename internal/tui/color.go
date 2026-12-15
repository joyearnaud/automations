package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/state"
)

// ANSI 256 colour codes: one per status, and those of the signs a verdict
// opens with.
const (
	colorGreen  = "10"  // completed, a success
	colorRed    = "9"   // failed, a failure
	colorOrange = "214" // timeout
	colorYellow = "11"  // interrupted, a repair or a warning
	colorGrey   = "8"   // skipped by the precheck, missed
	colorBlue   = "12"  // running
	colorDimmed = "241" // never run, unknown
)

// StatusColor is the colour of a run status, the only table of them; no
// run (""), like an unknown status, is dimmed. RunColor picks from it for
// the marks of a run unless the verdict of a completed one says otherwise.
func StatusColor(status string) lipgloss.Color {
	switch status {
	case state.StatusCompleted:
		return lipgloss.Color(colorGreen)
	case state.StatusFailed:
		return lipgloss.Color(colorRed)
	case state.StatusTimeout:
		return lipgloss.Color(colorOrange)
	case state.StatusInterrupted:
		return lipgloss.Color(colorYellow)
	case state.StatusSkippedPrecheck, state.StatusMissed:
		return lipgloss.Color(colorGrey)
	case state.StatusRunning:
		return lipgloss.Color(colorBlue)
	}
	return lipgloss.Color(colorDimmed)
}

// RunColor is the colour of the marks of a run — the mark at the end of
// its row in the list, the glyph of the detail pane and of the history, the
// mark of `automation list` — so that a run reads the same everywhere: the
// colour of the sign its verdict opens with when it completed (🟢 green,
// 🟡 or ⚠️ yellow, 🔴 red), what its report says; the status colour
// otherwise. A run that failed, timed out or was interrupted keeps its own
// colour whatever its partial report says, and a completed one without a
// signed verdict — or whose report could not be read, verdict "" — is
// green.
func RunColor(status, verdict string) lipgloss.Color {
	if status == state.StatusCompleted {
		if _, c, ok := verdictSign(verdict); ok {
			return c
		}
	}
	return StatusColor(status)
}

// RunMark is the mark of a run where a line ends with it — the row of the
// list, `automation list`: the sign its verdict opens with, 🟢, 🟡 or 🔴,
// what the report says in its own colour, when it completed with one; the
// glyph of its status otherwise (state.Glyph): ✓ for a completed run whose
// verdict opens with ⚠️ — that sign is the glyph of an interrupted run — or
// with no sign; ✗, ⏱, ⚠, –, ⊘, … for the other statuses. The bullet of a
// row is not a mark of the run: it says whether the automation is enabled.
func RunMark(status, verdict string) string {
	if status == state.StatusCompleted {
		if sign, _, ok := verdictSign(verdict); ok && sign != "" {
			return sign
		}
	}
	return state.Glyph(status)
}

// glyphStyle colours the glyph or the mark of a run with RunColor.
func glyphStyle(status, verdict string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(RunColor(status, verdict))
}

// verdictSign is the sign a verdict opens with, its colour and whether it
// opens with one: 🟢 green, 🟡 yellow, 🔴 red; ⚠ (alone or with its
// variation selector) yellow, with no sign to show as a mark. ok is false
// without one.
func verdictSign(verdict string) (sign string, color lipgloss.Color, ok bool) {
	switch {
	case strings.HasPrefix(verdict, "🟢"):
		return "🟢", lipgloss.Color(colorGreen), true
	case strings.HasPrefix(verdict, "🟡"):
		return "🟡", lipgloss.Color(colorYellow), true
	case strings.HasPrefix(verdict, "⚠"):
		return "", lipgloss.Color(colorYellow), true
	case strings.HasPrefix(verdict, "🔴"):
		return "🔴", lipgloss.Color(colorRed), true
	}
	return "", "", false
}

// verdictStyle is the style of the verdict line: bold, in the colour of the
// sign it opens with (verdictSign), bold only without one.
func verdictStyle(verdict string) lipgloss.Style {
	style := lipgloss.NewStyle().Bold(true)
	if _, c, ok := verdictSign(verdict); ok {
		style = style.Foreground(c)
	}
	return style
}
