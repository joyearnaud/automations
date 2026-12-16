package tui

import bkey "github.com/charmbracelet/bubbles/key"

// keyMap holds the keys of the views with their French help text; a letter
// also matches its uppercase form. ctrl+c quits from every view and is not
// listed. Help is the form's help, bound to ctrl+h alone: bubbletea reads
// that key's byte (0x08) as ctrl+h and backspace as the other one (0x7f).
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
}

var keys = keyMap{
	Up:         bkey.NewBinding(bkey.WithKeys("up"), bkey.WithHelp("↑", "monter")),
	Down:       bkey.NewBinding(bkey.WithKeys("down"), bkey.WithHelp("↓", "descendre")),
	Left:       bkey.NewBinding(bkey.WithKeys("left"), bkey.WithHelp("←", "jour préc.")),
	Right:      bkey.NewBinding(bkey.WithKeys("right"), bkey.WithHelp("→", "jour suiv.")),
	Open:       bkey.NewBinding(bkey.WithKeys("enter"), bkey.WithHelp("entrée", "rapport")),
	Run:        bkey.NewBinding(bkey.WithKeys("r", "R"), bkey.WithHelp("r", "lancer")),
	Toggle:     bkey.NewBinding(bkey.WithKeys("e", "E"), bkey.WithHelp("e", "(dés)activer")),
	History:    bkey.NewBinding(bkey.WithKeys("h", "H"), bkey.WithHelp("h", "historique")),
	Agenda:     bkey.NewBinding(bkey.WithKeys("a", "A"), bkey.WithHelp("a", "agenda")),
	Graph:      bkey.NewBinding(bkey.WithKeys("g", "G"), bkey.WithHelp("g", "graphe")),
	Today:      bkey.NewBinding(bkey.WithKeys("t", "T"), bkey.WithHelp("t", "aujourd'hui")),
	New:        bkey.NewBinding(bkey.WithKeys("n", "N"), bkey.WithHelp("n", "nouveau")),
	Edit:       bkey.NewBinding(bkey.WithKeys("m", "M"), bkey.WithHelp("m", "modifier")),
	Delete:     bkey.NewBinding(bkey.WithKeys("d", "D"), bkey.WithHelp("d", "supprimer")),
	Focus:      bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", "défiler")),
	Panel:      bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", "détail")),
	PageUp:     bkey.NewBinding(bkey.WithKeys("pgup")),
	PageDown:   bkey.NewBinding(bkey.WithKeys("pgdown")),
	PrevWeek:   bkey.NewBinding(bkey.WithKeys("pgup"), bkey.WithHelp("pgup", "semaine préc.")),
	NextWeek:   bkey.NewBinding(bkey.WithKeys("pgdown"), bkey.WithHelp("pgdown", "semaine suiv.")),
	PrevWindow: bkey.NewBinding(bkey.WithKeys("pgup"), bkey.WithHelp("pgup", "fenêtre préc.")),
	NextWindow: bkey.NewBinding(bkey.WithKeys("pgdown"), bkey.WithHelp("pgdown", "fenêtre suiv.")),
	Back:       bkey.NewBinding(bkey.WithKeys("esc"), bkey.WithHelp("échap", "retour")),
	Quit:       bkey.NewBinding(bkey.WithKeys("q", "Q"), bkey.WithHelp("q", "quitter")),
	Field:      bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", "champ suivant")),
	Save:       bkey.NewBinding(bkey.WithKeys("ctrl+s"), bkey.WithHelp("ctrl+s", "enregistrer")),
	Help:       bkey.NewBinding(bkey.WithKeys("ctrl+h"), bkey.WithHelp("ctrl+h", "aide")),
	Confirm:    bkey.NewBinding(bkey.WithKeys("y", "Y"), bkey.WithHelp("y", "supprimer")),
	Refuse:     bkey.NewBinding(bkey.WithKeys("n", "N"), bkey.WithHelp("n", "conserver")),
}

// formHelpLine is the line of hints while the form's help is open: it takes
// the arrows and the pages to scroll, ctrl+h or esc to come back; the
// bindings are the footer's text, the help's keys are matched in form.go.
var formHelpLine = []bkey.Binding{
	bkey.NewBinding(bkey.WithKeys("up", "down", "pgup", "pgdown"), bkey.WithHelp("↑↓", "défiler")),
	bkey.NewBinding(bkey.WithKeys("ctrl+h", "esc"), bkey.WithHelp("ctrl+h ou échap", "retour au formulaire")),
}

// agendaPanelHelpLine is the line of hints while the agenda's detail panel
// has focus: the arrows choose an entry, enter opens its report, tab and esc
// return to the grid.
var agendaPanelHelpLine = []bkey.Binding{
	bkey.NewBinding(bkey.WithKeys("up", "down"), bkey.WithHelp("↑↓", "entrée")),
	keys.Open,
	bkey.NewBinding(bkey.WithKeys("tab", "shift+tab"), bkey.WithHelp("tab", "grille")),
	bkey.NewBinding(bkey.WithKeys("esc"), bkey.WithHelp("échap", "grille")),
	keys.Quit,
}

// helpLines are the lines of key hints under each view, in order. The list
// splits them in three: what is consulted (browse, scroll, report, history),
// the two activity views with the actions they carry, then what is done
// (create, modify, delete, quit); the agenda and the graph take three lines
// too — the arrows and today, the pages and the report, then the actions —
// so that every hint stays visible at 80 columns, the form's four hints
// taking two; the other views fit on one line. formHelpLine replaces the
// form's lines while its help is open.
var helpLines = map[viewMode][][]bkey.Binding{
	modeList: {
		{keys.Up, keys.Down, keys.Focus, keys.Open, keys.History},
		{keys.Agenda, keys.Graph, keys.Run, keys.Toggle},
		{keys.New, keys.Edit, keys.Delete, keys.Quit},
	},
	modeAgenda: {
		{keys.Up, keys.Down, keys.Left, keys.Right, keys.Today, keys.Quit},
		{keys.PrevWeek, keys.NextWeek, keys.Open, keys.History},
		{keys.Run, keys.Toggle, keys.Edit, keys.Delete, keys.Back, keys.Panel},
	},
	modeGraph: {
		{keys.Up, keys.Down, keys.Left, keys.Right, keys.Today},
		{keys.PrevWindow, keys.NextWindow, keys.Open, keys.History},
		{keys.Run, keys.Toggle, keys.Edit, keys.Delete, keys.Back, keys.Quit},
	},
	modeHistory: {{keys.Up, keys.Down, keys.Open, keys.Back}},
	modeReport:  {{keys.Up, keys.Down, keys.Back}},
	modeForm:    {{keys.Field, keys.Save}, {keys.Help, keys.Back}},
	modeConfirm: {{keys.Confirm, keys.Refuse}},
}
