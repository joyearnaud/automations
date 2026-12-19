package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

// SnapshotView names one of the five screens Snapshot renders.
type SnapshotView string

const (
	ViewList    SnapshotView = "list"    // the two panes, the first automation selected
	ViewHistory SnapshotView = "history" // the runs of the selected automation
	ViewForm    SnapshotView = "form"    // the creation form, empty, as the `n` key shows it
	ViewAgenda  SnapshotView = "agenda"  // the ISO week of now, today's column selected
	ViewGraph   SnapshotView = "graph"   // the fourteen days ending today, today's column selected
)

// Snapshot renders one view of the demonstration interface at width x
// height, in ANSI 256 colours whatever the terminal, in lang: a zero
// language renders English. The registry is the
// three examples of the repository with a state, a clock and reports of
// their own (demo.go), so nothing is read and nothing runs. The renderer
// is forced for the call — profile ANSI 256, dark background — and the
// profile is restored on return (lipgloss's background flag has no undo).
// width is held to 20..400 and height to 5..200; a view that is not one
// of the five renders the list. The result is what the interface would
// show, without a final newline, carrying SGR sequences only.
func Snapshot(view SnapshotView, lang i18n.Language, width, height int) string {
	width = min(max(width, 20), 400)
	height = min(max(height, 5), 200)

	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)
	lipgloss.SetHasDarkBackground(true)

	m := newSnapshotModel(width, height, lang)
	switch view {
	case ViewHistory:
		m.openHistory()
	case ViewForm:
		m.openForm(registry.Automation{}, true)
	case ViewAgenda:
		// The demo actions read the range synchronously and answer no error:
		// the command carries nothing to run.
		m.openAgenda()
	case ViewGraph:
		m.openGraph()
	}
	return m.View()
}
