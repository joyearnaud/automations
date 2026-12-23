package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// cell cuts a name wider than its column on display width, never inside a
// rune, and pads a shorter one; a name that fits exactly is not changed.
func TestCell_truncatesOnDisplayWidth(t *testing.T) {
	if got := Cell("Nightly document backup", 12); lipgloss.Width(got) != 12 || !strings.HasPrefix(got, "Nightly") || !strings.HasSuffix(Strip(got), "…") {
		t.Errorf("Cell = %q", got)
	}
	if got := Cell("🟢 ok", 6); lipgloss.Width(got) != 6 {
		t.Errorf("emoji width: %q = %d", got, lipgloss.Width(got))
	}
	if got := Cell("ab", 4); got != "ab  " {
		t.Errorf("short name padded: %q", got)
	}
	if got := Cell("abc", 3); got != "abc" {
		t.Errorf("exact fit must not change: %q", got)
	}
	// A wide grapheme that does not fit the cut leaves a column: padded like a short name.
	if got := Cell("a🟢c", 3); got != "a… " {
		t.Errorf("wide grapheme at the cut must still fill the column: %q", got)
	}
}

// Under 100 columns the panes are stacked and the list takes all; from
// there the list pane takes two fifths of the terminal, or what the longest
// name needs to show whole, from 30 to 48 columns. The rows are for the
// names of twoAutomations, the longest of which is 23 signs.
func TestLayout_widths(t *testing.T) {
	longest := longestName(twoAutomations())
	for _, tc := range []struct {
		w, list int
		stacked bool
	}{
		{120, 48, false}, {100, 48, false}, {99, 0, true}, {69, 0, true}, {62, 0, true},
	} {
		if Stacked(tc.w) != tc.stacked {
			t.Errorf("Stacked(%d) = %v", tc.w, !tc.stacked)
		}
		if !tc.stacked && ListWidth(tc.w, longest) != tc.list {
			t.Errorf("ListWidth(%d) = %d, want %d", tc.w, ListWidth(tc.w, longest), tc.list)
		}
	}
	// The longest name widens the list up to its cap; a short one leaves
	// the list at two fifths.
	for _, tc := range []struct{ w, longest, list int }{
		{110, 23, 48}, {110, 10, 44}, {100, 10, 40}, {100, 0, 40}, {130, 10, 48},
	} {
		if got := ListWidth(tc.w, tc.longest); got != tc.list {
			t.Errorf("ListWidth(%d, %d) = %d, want %d", tc.w, tc.longest, got, tc.list)
		}
	}
	if longest != 23 {
		t.Errorf("longestName(twoAutomations()) = %d, want 23", longest)
	}
}

// Whatever the terminal's size, the list view stays inside it: no line is
// wider than the terminal and nothing is drawn under its last line, the
// stacked list showing fewer rows and the detail's report shrinking first.
// The report shows as text, without its Markdown.
func TestModel_viewFitsTheTerminal(t *testing.T) {
	act := &fakeActions{reports: map[string]string{"backup/20261203T090005": strings.Repeat("🟢 **Backup — today** `fileCount = 0` lorem ipsum dolor sit amet ", 8)}}
	for _, size := range [][2]int{{120, 40}, {100, 24}, {80, 24}, {62, 20}, {69, 20}, {40, 12}, {20, 5}} {
		m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
		m.act = act
		m.Update(key(tea.KeyDown)) // backup is selected second; its report loads as the selection moves
		m.width, m.height = size[0], size[1]
		m.resize()
		v := m.View()
		if n := RenderedLines(v); n > size[1] {
			t.Errorf("%dx%d: %d lines rendered", size[0], size[1], n)
		}
		for i, line := range strings.Split(v, "\n") {
			if w := lipgloss.Width(line); w > size[0] {
				t.Errorf("%dx%d: line %d is %d columns wide: %q", size[0], size[1], i, w, Strip(line))
			}
		}
		if size[0] >= 70 && strings.Contains(Strip(v), "backuppi") {
			t.Errorf("%dx%d: name runs into the agent column", size[0], size[1])
		}
		if strings.Contains(v, "**") || strings.Contains(v, "`") {
			t.Errorf("%dx%d: raw markdown in the view:\n%s", size[0], size[1], Strip(v))
		}
	}
}

// The list's width follows the names, so a reload that brings a longer one
// moves the detail's edge: its report is wrapped again there, not left at
// the old width where it would overflow the pane's height.
func TestModel_reloadWrapsTheDetailAtItsNewWidth(t *testing.T) {
	short := []registry.Automation{
		{Slug: "inventory", Name: "Leo", Enabled: true, Agent: "pi", Schedule: "daily 09:00"},
		{Slug: "backup", Name: "BACKUP", Enabled: true, Agent: "pi", Schedule: "daily 09:00"},
	}
	act := &fakeActions{items: short, runs: map[string][]state.RunMeta{"backup": {backupRun()}}, reports: map[string]string{"backup/20261203T090005": strings.Repeat("lorem ipsum dolor sit amet ", 20)}}
	m := newModelWith(short, latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown)) // backup is selected second; its report loads as the selection moves
	m.width, m.height = 110, 24
	m.resize()
	if m.detail.Width != 62 { // two fifths of 110 is 44 for the list
		t.Fatalf("detail width %d before the reload, want 62", m.detail.Width)
	}
	act.items = twoAutomations() // the longest name is 23 signs: the list widens to 48
	m.reload()
	if m.detail.Width != 58 {
		t.Errorf("detail width %d after the reload, want 58", m.detail.Width)
	}
	for i, line := range strings.Split(m.detail.View(), "\n") {
		if w := lipgloss.Width(line); w > m.detail.Width {
			t.Errorf("detail line %d is %d columns wide, viewport %d", i, w, m.detail.Width)
		}
	}
	if n := RenderedLines(m.View()); n > m.height {
		t.Errorf("%d lines rendered after the reload, terminal %d", n, m.height)
	}
}

// A report hidden for lack of room does not scroll: ↓ with the focus leaves
// it at its top, so that a taller terminal shows its first line.
func TestModel_hiddenReportDoesNotScroll(t *testing.T) {
	act := &fakeActions{reports: map[string]string{"backup/20261203T090005": "🟢 Backup — today\n" + strings.Repeat("lorem\n", 30)}}
	m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.act = act
	m.Update(key(tea.KeyDown)) // backup is selected second; its report loads as the selection moves
	m.width, m.height = 62, 9  // the list, the blank line, then the detail's first two lines only
	m.resize()
	if v := m.View(); strings.Contains(v, "lorem") || m.detail.Height != 0 {
		t.Fatalf("the report must be hidden at 62x9 (viewport height %d):\n%s", m.detail.Height, Strip(v))
	}
	m.Update(key(tea.KeyTab))
	m.Update(key(tea.KeyDown))
	if m.detail.YOffset != 0 {
		t.Errorf("↓ ran through the hidden report: offset %d", m.detail.YOffset)
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if v := m.View(); m.detail.YOffset != 0 || !strings.Contains(Strip(v), "🟢 Backup — today") {
		t.Errorf("the report does not show its first line once there is room (offset %d):\n%s", m.detail.YOffset, Strip(v))
	}
}

// From 100 columns the panes are side by side and the list is as wide as
// the longest name needs: at 100 and at 120 columns the 23-sign name shows
// whole, the detail keeping the rest of the width.
func TestModel_twoPanesShowTheLongestNameWhole(t *testing.T) {
	for _, size := range [][2]int{{100, 24}, {120, 40}} {
		m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
		m.act = &fakeActions{reports: map[string]string{"backup/20261203T090005": "🟢 Backup — today\nFolders: 18/18"}}
		m.Update(key(tea.KeyDown)) // backup is selected second; its report loads as the selection moves
		m.width, m.height = size[0], size[1]
		m.resize()
		v := Strip(m.View())
		row := rowLine(v, "Nightly document backup")
		if !strings.Contains(row, "▌ Nightly document backup  pi") || strings.Contains(row, "…") {
			t.Errorf("%dx%d: the name is cut in its row %q:\n%s", size[0], size[1], row, v)
		}
	}
}

// The agenda stays inside the terminal at each size the captures use —
// with the grid focused and with the detail panel focused: no line is
// wider than the terminal and nothing is drawn under its last line.
func TestViewAgenda_fitsTheTerminal(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 24}, {100, 30}, {120, 40}, {20, 5}} {
		m := newAgendaTestModel(t)
		m.openAgenda()
		m.width, m.height = size[0], size[1]
		m.resize()
		views := []string{viewAgenda(m)}
		m.Update(key(tea.KeyTab)) // backup's Thursday cell holds its pending slot
		if !m.agendaPanelFocus {
			t.Fatalf("%dx%d: tab does not focus the panel", size[0], size[1])
		}
		views = append(views, viewAgenda(m))
		for _, v := range views {
			if n := RenderedLines(v); n > size[1] {
				t.Errorf("%dx%d: %d lines rendered", size[0], size[1], n)
			}
			for i, line := range strings.Split(v, "\n") {
				if w := lipgloss.Width(line); w > size[0] {
					t.Errorf("%dx%d: line %d is %d columns wide: %q", size[0], size[1], i, w, Strip(line))
				}
			}
		}
	}
}

// The graph stays inside the terminal at each size the captures use: no
// line is wider than it and nothing is drawn under its last line.
func TestViewGraph_fitsTheTerminal(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 24}, {100, 30}, {120, 40}, {62, 20}, {20, 5}} {
		m := newAgendaTestModel(t)
		m.Update(press('g'))
		m.width, m.height = size[0], size[1]
		m.resize()
		v := viewGraph(m)
		if n := RenderedLines(v); n > size[1] {
			t.Errorf("%dx%d: %d lines rendered", size[0], size[1], n)
		}
		for i, line := range strings.Split(v, "\n") {
			if w := lipgloss.Width(line); w > size[0] {
				t.Errorf("%dx%d: line %d is %d columns wide: %q", size[0], size[1], i, w, Strip(line))
			}
		}
	}
}

// Under 100 columns the panes are stacked: the list on top, then the detail,
// whose title stays on screen; the report shows as text.
func TestModel_stackedLayoutKeepsTheDetailTitle(t *testing.T) {
	m := newModelWith(twoAutomations(), latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.act = &fakeActions{reports: map[string]string{"backup/20261203T090005": "🟢 Backup — today\nFolders: 18/18"}}
	m.Update(key(tea.KeyDown)) // backup is selected second; its report loads as the selection moves
	m.width, m.height = 62, 20
	m.resize()
	v := Strip(m.View())
	lines := strings.Split(v, "\n")
	if !strings.Contains(lines[len(lines)-1-4], "Nightly document backup") && !strings.Contains(v, "Nightly document backup") {
		t.Errorf("detail title missing:\n%s", v)
	}
	// The list keeps two rows here (title, two rows), then the blank line:
	// the detail's title is the fifth line.
	if len(lines) < 5 || !strings.Contains(lines[4], "Nightly document backup ─") {
		t.Errorf("the detail's title is not under the list:\n%s", v)
	}
	if strings.Contains(v, "**") || strings.Contains(v, "`") {
		t.Errorf("raw markdown in the view:\n%s", v)
	}
}

// A form whose fields are taller than the terminal scrolls with the focus:
// the focused field stays inside the height left by the footer, the top
// fields stay reachable from the prompt and the error line is kept in view.
func TestForm_scrollsToTheFocusedField(t *testing.T) {
	items := twoAutomations()
	items[0].Prompt = strings.Repeat("ligne de prompt\n", 30)
	m := newModelWith(items, latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.width, m.height = 100, 24
	m.resize()
	m.openForm(items[0], false)
	v := m.View()
	if n := RenderedLines(v); n > m.height {
		t.Fatalf("edit form renders %d lines at height %d:\n%s", n, m.height, Strip(v))
	}
	if s := Strip(v); !strings.Contains(s, "Edit — ") || !strings.Contains(s, "name") {
		t.Errorf("the top fields must show when the form opens:\n%s", s)
	}
	for m.form.focusLabel() != fieldPrompt {
		m.Update(key(tea.KeyTab))
	}
	v = m.View()
	if n := RenderedLines(v); n > m.height {
		t.Errorf("prompt focused: %d lines at height %d", n, m.height)
	}
	if s := Strip(v); strings.Contains(s, "Edit — ") || !strings.Contains(s, "ligne de prompt") {
		t.Errorf("the prompt must be in view, its top fields scrolled away:\n%s", s)
	}
	for m.form.focusLabel() != fieldName {
		m.Update(key(tea.KeyShiftTab))
	}
	v = m.View()
	if n := RenderedLines(v); n > m.height {
		t.Errorf("top field focused: %d lines at height %d", n, m.height)
	}
	if s := Strip(v); !strings.Contains(s, "Edit — ") || !strings.Contains(s, "name") {
		t.Errorf("the top fields must come back with shift+tab:\n%s", s)
	}
}

// A prompt may carry tabs and very long lines read from the TOML file: the
// view replaces tabs with spaces so the terminal never wraps a line Bubble
// Tea measured at the width, which would shift every line under it.
func TestForm_tabsInPromptAreExpanded(t *testing.T) {
	items := twoAutomations()
	items[0].Prompt = "avant\tapres\n" + strings.Repeat("x", 300)
	m := newModelWith(items, latestOf("backup", backupRun()), tickFresh(), false, i18n.English)
	m.width, m.height = 80, 20
	m.resize()
	m.openForm(items[0], false)
	for m.form.focusLabel() != fieldPrompt {
		m.Update(key(tea.KeyTab))
	}
	v := Strip(m.View())
	if strings.Contains(v, "\t") {
		t.Errorf("the view keeps a raw tab:\n%s", v)
	}
	if !strings.Contains(v, "avant    apres") {
		t.Errorf("the tab is not expanded to its stop:\n%s", v)
	}
}
