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

// StatusColor is the colour of a run status, the only table of them: the
// interface and `automation list` both colour their glyphs with it, so a
// status reads the same everywhere. No run (""), like an unknown status, is
// dimmed.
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

// bulletStyle colours the bullet of an enabled automation with the status
// of its latest run.
func bulletStyle(status string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(StatusColor(status))
}

// glyphStyle colours a status glyph with the colour of its status.
func glyphStyle(status string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(StatusColor(status))
}

// verdictStyle is the style of the verdict line: bold, in the colour of the
// sign it opens with (🟢 green, 🟡 or ⚠️ yellow, 🔴 red), bold only without
// one.
func verdictStyle(verdict string) lipgloss.Style {
	style := lipgloss.NewStyle().Bold(true)
	switch {
	case strings.HasPrefix(verdict, "🟢"):
		style = style.Foreground(lipgloss.Color(colorGreen))
	case strings.HasPrefix(verdict, "🟡"), strings.HasPrefix(verdict, "⚠"): // ⚠ alone or with its variation selector
		style = style.Foreground(lipgloss.Color(colorYellow))
	case strings.HasPrefix(verdict, "🔴"):
		style = style.Foreground(lipgloss.Color(colorRed))
	}
	return style
}
