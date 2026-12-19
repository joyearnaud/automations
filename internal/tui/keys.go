package tui

import (
	bkey "github.com/charmbracelet/bubbles/key"

	"github.com/joyearnaud/automations/internal/i18n"
)

// keyMap holds the keys of the views with the text of their hints in one
// language; a letter also matches its uppercase form. ctrl+c quits from
// every view and is not listed. Help is the form's help, bound to ctrl+h
// alone: bubbletea reads that key's byte (0x08) as ctrl+h and backspace as
// the other one (0x7f).
type keyMap struct {
	Up         bkey.Binding
	Down       bkey.Binding
	Left       bkey.Binding
	Right      bkey.Binding
	Open       bkey.Binding
	Run        bkey.Binding
	Toggle     bkey.Binding
	History    bkey.Binding
	Agenda     bkey.Binding
	Graph      bkey.Binding
	Today      bkey.Binding
	New        bkey.Binding
	Edit       bkey.Binding
	Delete     bkey.Binding
	Focus      bkey.Binding
	Panel      bkey.Binding
	PageUp     bkey.Binding
	PageDown   bkey.Binding
	PrevWeek   bkey.Binding
	NextWeek   bkey.Binding
	PrevWindow bkey.Binding
	NextWindow bkey.Binding
	Back       bkey.Binding
	Quit       bkey.Binding
	Field      bkey.Binding
	Save       bkey.Binding
	Help       bkey.Binding
	Confirm    bkey.Binding
	Refuse     bkey.Binding

	// formHelpLine is the line of hints while the form's help is open: it
	// takes the arrows and the pages to scroll, ctrl+h or esc to come back;
	// the bindings are the footer's text, the help's keys are matched in
	// form.go.
	formHelpLine []bkey.Binding
	// agendaPanelHelpLine is the line of hints while the agenda's detail
	// panel has focus: the arrows choose an entry, enter opens its report,
	// tab and esc return to the grid.
	agendaPanelHelpLine []bkey.Binding
}

// keys is the key map in English: what every view matches its keys against.
// The footer never shows it — it builds its hints in the model's language
// (newKeyMap, helpLines).
var keys = newKeyMap(i18n.English)

// newKeyMap builds the key map with its hints in lang: the text of each hint
// is a tui.key.* message of the catalogue.
func newKeyMap(lang i18n.Language) keyMap {
	hint := func(key string) string { return i18n.T(lang, key) }
	k := keyMap{
		Up:         bkey.NewBinding(bkey.WithKeys("up"), bkey.WithHelp("↑", hint("tui.key.up"))),
		Down:       bkey.NewBinding(bkey.WithKeys("down"), bkey.WithHelp("↓", hint("tui.key.down"))),
		Left:       bkey.NewBinding(bkey.WithKeys("left"), bkey.WithHelp("←", hint("tui.key.left"))),
		Right:      bkey.NewBinding(bkey.WithKeys("right"), bkey.WithHelp("→", hint("tui.key.right"))),
		Open:       bkey.NewBinding(bkey.WithKeys("enter"), bkey.WithHelp(hint("tui.key.enter"), hint("tui.key.report"))),
		Run:        bkey.NewBinding(bkey.WithKeys("r", "R"), bkey.WithHelp("r", hint("tui.key.run"))),
		Toggle:     bkey.NewBinding(bkey.WithKeys("e", "E"), bkey.WithHelp("e", hint("tui.key.toggle"))),
		History:    bkey.NewBinding(bkey.WithKeys("h", "H"), bkey.WithHelp("h", hint("tui.key.history"))),
		Agenda:     bkey.NewBinding(bkey.WithKeys("a", "A"), bkey.WithHelp("a", hint("tui.key.agenda"))),
		Graph:      bkey.NewBinding(bkey.WithKeys("g", "G"), bkey.WithHelp("g", hint("tui.key.graph"))),
		Today:      bkey.NewBinding(bkey.WithKeys("t", "T"), bkey.WithHelp("t", hint("tui.key.today"))),
		New:        bkey.NewBinding(bkey.WithKeys("n", "N"), bkey.WithHelp("n", hint("tui.key.new"))),
		Edit:       bkey.NewBinding(bkey.WithKeys("m", "M"), bkey.WithHelp("m", hint("tui.key.edit"))),
		Delete:     bkey.NewBinding(bkey.WithKeys("d", "D"), bkey.WithHelp("d", hint("tui.key.delete"))),
		Focus:      bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", hint("tui.key.scroll"))),
		Panel:      bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", hint("tui.key.detail"))),
		PageUp:     bkey.NewBinding(bkey.WithKeys("pgup")),
		PageDown:   bkey.NewBinding(bkey.WithKeys("pgdown")),
		PrevWeek:   bkey.NewBinding(bkey.WithKeys("pgup"), bkey.WithHelp("pgup", hint("tui.key.prevWeek"))),
		NextWeek:   bkey.NewBinding(bkey.WithKeys("pgdown"), bkey.WithHelp("pgdown", hint("tui.key.nextWeek"))),
		PrevWindow: bkey.NewBinding(bkey.WithKeys("pgup"), bkey.WithHelp("pgup", hint("tui.key.prevWindow"))),
		NextWindow: bkey.NewBinding(bkey.WithKeys("pgdown"), bkey.WithHelp("pgdown", hint("tui.key.nextWindow"))),
		Back:       bkey.NewBinding(bkey.WithKeys("esc"), bkey.WithHelp(hint("tui.key.esc"), hint("tui.key.back"))),
		Quit:       bkey.NewBinding(bkey.WithKeys("q", "Q"), bkey.WithHelp("q", hint("tui.key.quit"))),
		Field:      bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", hint("tui.key.nextField"))),
		Save:       bkey.NewBinding(bkey.WithKeys("ctrl+s"), bkey.WithHelp("ctrl+s", hint("tui.key.save"))),
		Help:       bkey.NewBinding(bkey.WithKeys("ctrl+h"), bkey.WithHelp("ctrl+h", hint("tui.key.help"))),
		Confirm:    bkey.NewBinding(bkey.WithKeys("y", "Y"), bkey.WithHelp("y", hint("tui.key.delete"))),
		Refuse:     bkey.NewBinding(bkey.WithKeys("n", "N"), bkey.WithHelp("n", hint("tui.key.keep"))),
	}
	k.formHelpLine = []bkey.Binding{
		bkey.NewBinding(bkey.WithKeys("up", "down", "pgup", "pgdown"), bkey.WithHelp("↑↓", hint("tui.key.scroll"))),
		bkey.NewBinding(bkey.WithKeys("ctrl+h", "esc"), bkey.WithHelp(hint("tui.key.helpOrEsc"), hint("tui.key.backToForm"))),
	}
	k.agendaPanelHelpLine = []bkey.Binding{
		bkey.NewBinding(bkey.WithKeys("up", "down"), bkey.WithHelp("↑↓", hint("tui.key.entry"))),
		k.Open,
		bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", hint("tui.key.grid"))),
		bkey.NewBinding(bkey.WithKeys("esc"), bkey.WithHelp(hint("tui.key.esc"), hint("tui.key.grid"))),
		k.Quit,
	}
	return k
}

// helpLines returns the lines of key hints under each view, in order, with
// the hints of k. The list splits them in three: what is consulted (browse,
// scroll, report, history), the two activity views with the actions they
// carry, then what is done (create, modify, delete, quit); the agenda and the
// graph take three lines too — the arrows and today, the pages and the
// report, then the actions — so that every hint stays visible at 80 columns,
// the form's four hints taking two; the other views fit on one line.
func helpLines(k keyMap) map[viewMode][][]bkey.Binding {
	return map[viewMode][][]bkey.Binding{
		modeList: {
			{k.Up, k.Down, k.Focus, k.Open, k.History},
			{k.Agenda, k.Graph, k.Run, k.Toggle},
			{k.New, k.Edit, k.Delete, k.Quit},
		},
		modeAgenda: {
			{k.Up, k.Down, k.Left, k.Right, k.Today, k.Quit},
			{k.PrevWeek, k.NextWeek, k.Open, k.History},
			{k.Run, k.Toggle, k.Edit, k.Delete, k.Back, k.Panel},
		},
		modeGraph: {
			{k.Up, k.Down, k.Left, k.Right, k.Today},
			{k.PrevWindow, k.NextWindow, k.Open, k.History},
			{k.Run, k.Toggle, k.Edit, k.Delete, k.Back, k.Quit},
		},
		modeHistory: {{k.Up, k.Down, k.Open, k.Back}},
		modeReport:  {{k.Up, k.Down, k.Back}},
		modeForm:    {{k.Field, k.Save}, {k.Help, k.Back}},
		modeConfirm: {{k.Confirm, k.Refuse}},
	}
}
