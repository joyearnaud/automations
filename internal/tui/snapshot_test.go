package tui

import (
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

var snapshotViews = []SnapshotView{ViewList, ViewHistory, ViewForm, ViewAgenda, ViewGraph}

// The main view lists the three examples with the first selected: its
// detail carries the schedule, the precheck, the latest run and its
// verdict, the report under them; no stopped-clock banner. The language is
// the zero value: the default, English.
func TestSnapshot_listShowsTheDemonstration(t *testing.T) {
	s := Strip(Snapshot(ViewList, "", 100, 24))
	for _, want := range []string{
		"Automations", "Nightly backup", "Old downloads inventory", "Morning status report",
		"agent command · daily 23:00 · Europe/Paris",
		"next: today 23:00",
		"precheck: test -d /Volumes/Backup",
		"caffeinate: yes",
		// The detail's text area is 48 columns at 100 wide: the line wraps before "scheduled".
		"last: ✓ completed · 12/09 23:00 · 4 min ·",
		"scheduled",
		"verdict: 🟢 Backup done",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("the list view lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "clock stopped?") {
		t.Errorf("the fixed clock is not used: a banner is shown\n%s", s)
	}
	// One line per automation: the cursor's column, the name, the agent, the time, the glyph of the latest run; no bullet.
	if !regexp.MustCompile(`▌ Nightly backup\s+command\s+23:00\s+✓`).MatchString(s) ||
		!regexp.MustCompile(`(?m)^\s*Old downloads inventory\s+pi\s+11:00\s+⊘`).MatchString(s) ||
		strings.Contains(s, "●") || strings.Contains(s, "○") {
		t.Errorf("rows:\n%s", s)
	}
	// The status report opens with 🟡 although its run completed: its ✓ is
	// yellow, the colour of the verdict, like the report's line in the detail.
	statusRow := rowLine(Snapshot(ViewList, "", 100, 24), "Morning status report")
	if !strings.HasPrefix(statusRow, "   Morning status report") || !strings.Contains(statusRow, "\x1b[93m✓\x1b[0m") {
		t.Errorf("the row of Morning status report lacks its yellow ✓:\n%s", statusRow)
	}
}

// The history of the selected automation lists its runs, newest first,
// one status of each kind, the newest selected.
func TestSnapshot_historyListsTheRunsOfTheSelectedAutomation(t *testing.T) {
	s := Strip(Snapshot(ViewHistory, "", 100, 24))
	for _, want := range []string{
		"History — Nightly backup",
		"20261209T230004", "✓ completed", "4 min", "scheduled",
		"20261208T230000", "✗ failed", "12 min",
		"20261207T230000", "⏱ timed out", "1 h",
		"20261206T230000", "– precheck negative",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("the history view lacks %q:\n%s", want, s)
		}
	}
	lines := strings.Split(s, "\n")
	if !strings.HasPrefix(lines[0], "History — Nightly backup") || !strings.Contains(lines[2], "› 20261209T230004") {
		t.Errorf("the title is not first or the newest run is not selected:\n%s", s)
	}
	// The selected run's identifier is styled: dimmed year, bold bright
	// yellow month, bold magenta day, dimmed T separator, blue time.
	if raw := Snapshot(ViewHistory, "", 100, 24); !strings.Contains(raw, "\x1b[38;5;241m2026\x1b[0m\x1b[1;93m12\x1b[0m\x1b[1m\x1b[38;5;212m09\x1b[0m\x1b[0m\x1b[38;5;241mT\x1b[0m\x1b[94m230004\x1b[0m") {
		t.Errorf("the selected run's ID is not styled:\n%s", raw)
	}
	// The header fits the narrowest probed terminal: the trigger column is
	// as wide as its widest cell, header or row, plus one column of gap, so
	// the header's duration label — longer in English than in French —
	// keeps the header inside 62 columns.
	header := strings.Split(Snapshot(ViewHistory, "", 62, 20), "\n")[1]
	if w := lipgloss.Width(header); w > 62 {
		t.Errorf("the history header is %d columns wide at 62: %q", w, header)
	}
}

// The agenda of the week of the demonstration's clock (ISO week 50, Monday
// 7 December 2026) on every machine: the title names the week, the columns
// the days, the rows their schedules and slugs, and the summary counts the
// due slots.
func TestSnapshot_agendaShowsWeek50OnEveryMachine(t *testing.T) {
	s := Strip(Snapshot(ViewAgenda, "", 100, 30))
	for _, want := range []string{"Agenda — week 50", "Mon 07", "09:00 (d) status", "23:00 backup", "11:00 inventory", "slots due"} {
		if !strings.Contains(s, want) {
			t.Errorf("agenda snapshot lacks %q:\n%s", want, s)
		}
	}
}

// The graph of the fourteen days ending on the demonstration's clock: the
// title spans 11/27 to 12/10, the selected automation's two charts count the
// window's outcomes and durations, the compact list names every slug and
// the detail panel names the selected day.
func TestSnapshot_graphShowsFourteenDays(t *testing.T) {
	s := Strip(Snapshot(ViewGraph, "", 100, 30))
	for _, want := range []string{
		"Graph — 11/27 → 12/10 · Europe/Paris",
		"success / failure · 14 d", "duration · 14 d",
		"success 69 % · 13 d · 9 ✓ · 1 ✗ · 1 ⏱ · 1 missed · 1 –",
		"longest 1 h · average 9 min · 11 runs",
		"backup", "inventory", "status",
		"Thu 10 · backup",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("graph snapshot lacks %q:\n%s", want, s)
		}
	}
}

// The creation form, as the n key shows it: empty of a name, the defaults
// in the other fields, pi chosen, the keys under.
func TestSnapshot_formIsTheCreationForm(t *testing.T) {
	s := Strip(Snapshot(ViewForm, "", 100, 24))
	for _, want := range []string{"New automation", "name", "[pi] ante command", "[daily]", "09:00", "Europe/Paris", "720", "caffeinate", "[yes] no", "prompt", "ctrl+s save", "esc back"} {
		if !strings.Contains(s, want) {
			t.Errorf("the form view lacks %q:\n%s", want, s)
		}
	}
}

// The French strings are asserted once, verbatim: what the committed French
// captures show, on every machine. The other tests assert the default, and
// the catalogue pairs English and French in internal/i18n.
func TestSnapshot_frenchIsVerbatim(t *testing.T) {
	s := Strip(Snapshot(ViewList, i18n.French, 100, 30))
	for _, want := range []string{
		"Automatisations", "Nightly backup", "Old downloads inventory", "Morning status report",
		"agent command · quotidien 23:00 · Europe/Paris",
		"prochaine : aujourd'hui 23:00",
		"pré-vérification : test -d /Volumes/Backup",
		"caffeinate : oui",
		// The detail's text area is 48 columns at 100 wide: the line wraps before "planifiée".
		"dernière : ✓ réussie · 09/12 23:00 · 4 min ·",
		"planifiée",
		"verdict : 🟢 Backup done",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("the list view lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "horloge arrêtée") {
		t.Errorf("the fixed clock is not used: a banner is shown\n%s", s)
	}

	s = Strip(Snapshot(ViewHistory, i18n.French, 100, 30))
	for _, want := range []string{
		"Historique — Nightly backup",
		"20261209T230004", "✓ réussie", "4 min", "planifiée",
		"20261208T230000", "✗ échec", "12 min",
		"20261207T230000", "⏱ délai dépassé", "1 h",
		"20261206T230000", "– pré-vérification négati…", // the status column is 26 wide: the view cuts with an ellipsis
	} {
		if !strings.Contains(s, want) {
			t.Errorf("the history view lacks %q:\n%s", want, s)
		}
	}

	s = Strip(Snapshot(ViewAgenda, i18n.French, 100, 30))
	for _, want := range []string{"Agenda — semaine 50", "lun. 07", "09:00 (j) status", "23:00 backup", "11:00 inventory", "slots dus"} {
		if !strings.Contains(s, want) {
			t.Errorf("agenda snapshot lacks %q:\n%s", want, s)
		}
	}

	s = Strip(Snapshot(ViewGraph, i18n.French, 100, 30))
	for _, want := range []string{
		"Graphe — 27/11 → 10/12 · Europe/Paris",
		"réussite / échec · 14 j", "durée · 14 j",
		"réussite 69 % · 13 j · 9 ✓ · 1 ✗ · 1 ⏱ · 1 manqué · 1 –",
		"durée max 1 h · moyenne 9 min · 11 exécutions",
		"backup", "inventory", "status",
		"jeu. 10 · backup",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("graph snapshot lacks %q:\n%s", want, s)
		}
	}

	s = Strip(Snapshot(ViewForm, i18n.French, 100, 30))
	for _, want := range []string{"Nouvelle automatisation", "nom", "[pi] ante command", "[quotidien]", "09:00", "Europe/Paris", "720", "caffeinate", "[oui] non", "prompt", "ctrl+s enregistrer", "échap retour"} {
		if !strings.Contains(s, want) {
			t.Errorf("the form view lacks %q:\n%s", want, s)
		}
	}
}

// English is the zero value: the empty language renders exactly what
// i18n.English renders, and the snapshots carry the English strings.
func TestSnapshot_englishIsTheDefault(t *testing.T) {
	for _, v := range snapshotViews {
		if Snapshot(v, "", 100, 30) != Snapshot(v, i18n.English, 100, 30) {
			t.Errorf("%s: zero language is not English", v)
		}
	}
	for view, wants := range map[SnapshotView][]string{
		ViewList:   {"Automations", "agent command · daily 23:00 · Europe/Paris", "next: today 23:00", "precheck: test -d /Volumes/Backup", "caffeinate: yes", "last: ✓ completed", "scheduled", "verdict: 🟢 Backup done"},
		ViewAgenda: {"Agenda — week 50", "Mon 07", "slots due"},
		ViewGraph:  {"Graph —", "success / failure · 14 d", "success 69 % · 13 d", "longest 1 h · average 9 min"},
	} {
		s := Strip(Snapshot(view, i18n.English, 100, 30))
		for _, want := range wants {
			if !strings.Contains(s, want) {
				t.Errorf("%s: English snapshot lacks %q", view, want)
			}
		}
	}
}

// Whatever the size asked, the view fits it; the view is coloured although
// the terminal's profile is none, and that profile is restored afterwards.
func TestSnapshot_fitsTheSizeAndKeepsTheProfile(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.Ascii)
	for _, view := range snapshotViews {
		// The form's longest line, the frequency choices, is 69 columns (the label column 19 + the choices 50): a form capture needs at least 70 columns, so it is measured from 100.
		sizes := [][2]int{{100, 24}, {120, 40}}
		if view != ViewForm {
			sizes = append(sizes, [2]int{62, 20})
		}
		for _, size := range sizes {
			v := Snapshot(view, "", size[0], size[1])
			if n := RenderedLines(v); n > size[1] {
				t.Errorf("%s %dx%d: %d lines", view, size[0], size[1], n)
			}
			for i, line := range strings.Split(v, "\n") {
				if w := lipgloss.Width(line); w > size[0] {
					t.Errorf("%s %dx%d: line %d is %d columns wide", view, size[0], size[1], i, w)
				}
			}
			if !strings.Contains(v, "\x1b[") {
				t.Errorf("%s %dx%d: no colour sequence", view, size[0], size[1])
			}
		}
	}
	if n := RenderedLines(Snapshot(ViewList, "", 20, 5)); n > 5 {
		t.Errorf("the list at 20x5: %d lines", n)
	}
	if lipgloss.ColorProfile() != termenv.Ascii {
		t.Errorf("profile after the snapshots = %v, want the one set before", lipgloss.ColorProfile())
	}
	// The size is held to its bounds and an unknown view is the list.
	if Snapshot(ViewList, "", 0, 0) != Snapshot(ViewList, "", 20, 5) || Snapshot(ViewList, "", 1000, 1000) != Snapshot(ViewList, "", 400, 200) || Snapshot("report", "", 100, 24) != Snapshot(ViewList, "", 100, 24) {
		t.Error("the size is not clamped or an unknown view is not the list")
	}
}

// The views emit SGR sequences only, and among them only the documented
// set: bold, reverse, reset; the bright colours 90–94 for the status
// colours 8–12 (lipgloss's form for the palette 0–15) and the run ID's
// time, alone or after bold — the verdict emits the bold-plus-bright form
// (1;92 … 1;94) — or after reverse — the agenda and graph reverse the
// glyph or "+N" of the selected cell while it keeps the colour of what it
// stands for
// (7;38;5;241, 7;90 … 7;94); 38;5;N for the rest — 78, 203, 212, 214, 238,
// 241 in the views, 59 for the three greys of the footer's key hints
// (bubbles' adaptive colours, once converted). The documentation's
// converter relies on this list.
func TestSnapshot_emitsOnlyTheDocumentedSequences(t *testing.T) {
	palette := map[string]bool{"59": true, "78": true, "203": true, "212": true, "214": true, "238": true, "241": true}
	bright := regexp.MustCompile(`^(1;|7;)?9[0-4]$`)
	for _, view := range snapshotViews {
		for _, size := range [][2]int{{100, 24}, {62, 20}} {
			v := Snapshot(view, "", size[0], size[1])
			for _, seq := range ansiSequence.FindAllString(v, -1) {
				params := strings.TrimSuffix(strings.TrimPrefix(seq, "\x1b["), "m")
				switch {
				case params == "0" || params == "1" || params == "7", bright.MatchString(params):
				case strings.HasPrefix(params, "38;5;") && palette[strings.TrimPrefix(params, "38;5;")]:
				case strings.HasPrefix(params, "1;38;5;") && palette[strings.TrimPrefix(params, "1;38;5;")]:
				case strings.HasPrefix(params, "7;38;5;") && palette[strings.TrimPrefix(params, "7;38;5;")]:
				default:
					t.Errorf("%s %dx%d: %q is outside the contract", view, size[0], size[1], seq)
				}
			}
		}
	}
}

// Two snapshots are alike, and neither the machine's clock nor its time
// zone plays a part: the demonstration has a clock of its own, in Paris,
// and moving the host's zone by fourteen hours leaves every view unchanged.
func TestSnapshot_isDeterministic(t *testing.T) {
	loc := time.Local
	defer func() { time.Local = loc }()
	time.Local = time.UTC
	utc := make([]string, len(snapshotViews))
	for i, view := range snapshotViews {
		utc[i] = Snapshot(view, "", 100, 24)
		if a := Snapshot(view, "", 100, 24); a != utc[i] {
			t.Errorf("%s: two snapshots differ", view)
		}
	}
	for _, zone := range []*time.Location{
		time.FixedZone("UTC+14", 14*3600),
		time.FixedZone("UTC-11", -11*3600),
	} {
		time.Local = zone
		for i, view := range snapshotViews {
			if got := Snapshot(view, "", 100, 24); got != utc[i] {
				t.Errorf("%s: the snapshot follows the machine's time zone %s", view, zone)
			}
		}
	}
}

// The demonstration registry is the three examples, field for field: what
// the captures show is what a reader copies.
func TestDemoRegistry_matchesTheExamples(t *testing.T) {
	list, err := (registry.Store{Dir: filepath.Join("..", "..", "examples")}).List()
	if err != nil || len(list) != 3 {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if got := demoAutomations(); !reflect.DeepEqual(got, list) {
		t.Errorf("the demonstration registry differs from the examples:\n%+v\n%+v", got, list)
	}
}
