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

	"github.com/joyearnaud/automations/internal/registry"
)

var snapshotViews = []SnapshotView{ViewList, ViewHistory, ViewForm}

// The main view lists the three examples with the first selected: its
// detail carries the schedule, the precheck, the latest run and its
// verdict, the report under them; no stopped-clock banner.
func TestSnapshot_listShowsTheDemonstration(t *testing.T) {
	s := Strip(Snapshot(ViewList, 100, 24))
	for _, want := range []string{
		"Automatisations", "● Nightly backup", "● Old downloads inventory", "● Morning status report",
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
	// One line per automation: the bullet, the name, the agent, the time, the mark of the latest run.
	if !regexp.MustCompile(`▌● Nightly backup\s+command\s+23:00\s+✓`).MatchString(s) ||
		!regexp.MustCompile(`● Old downloads inventory\s+pi\s+11:00\s+⊘`).MatchString(s) {
		t.Errorf("rows:\n%s", s)
	}
	// The status report opens with 🟡 although its run completed: its bullet
	// and its glyph are yellow, the colour of the verdict.
	statusRow := rowLine(Snapshot(ViewList, 100, 24), "Morning status report")
	if before, _, _ := strings.Cut(statusRow, "Morning status report"); !strings.HasSuffix(strings.TrimRight(before, " "), "\x1b[93m●\x1b[0m") || !strings.Contains(statusRow, "\x1b[93m✓\x1b[0m") {
		t.Errorf("the bullet and the glyph of Morning status report do not take the colour of its 🟡 verdict:\n%s", statusRow)
	}
}

// The history of the selected automation lists its runs, newest first,
// one status of each kind, the newest selected.
func TestSnapshot_historyListsTheRunsOfTheSelectedAutomation(t *testing.T) {
	s := Strip(Snapshot(ViewHistory, 100, 24))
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
	lines := strings.Split(s, "\n")
	if !strings.HasPrefix(lines[0], "Historique — Nightly backup") || !strings.Contains(lines[2], "› 20261209T230004") {
		t.Errorf("the title is not first or the newest run is not selected:\n%s", s)
	}
}

// The creation form, as the n key shows it: empty of a name, the defaults
// in the other fields, pi chosen, the keys under.
func TestSnapshot_formIsTheCreationForm(t *testing.T) {
	s := Strip(Snapshot(ViewForm, 100, 24))
	for _, want := range []string{"Nouvelle automatisation", "nom", "[pi] ante command", "[quotidien]", "09:00", "Europe/Paris", "720", "caffeinate", "[oui] non", "prompt", "ctrl+s enregistrer", "échap retour"} {
		if !strings.Contains(s, want) {
			t.Errorf("the form view lacks %q:\n%s", want, s)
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
			v := Snapshot(view, size[0], size[1])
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
	if n := RenderedLines(Snapshot(ViewList, 20, 5)); n > 5 {
		t.Errorf("the list at 20x5: %d lines", n)
	}
	if lipgloss.ColorProfile() != termenv.Ascii {
		t.Errorf("profile after the snapshots = %v, want the one set before", lipgloss.ColorProfile())
	}
	// The size is held to its bounds and an unknown view is the list.
	if Snapshot(ViewList, 0, 0) != Snapshot(ViewList, 20, 5) || Snapshot(ViewList, 1000, 1000) != Snapshot(ViewList, 400, 200) || Snapshot("report", 100, 24) != Snapshot(ViewList, 100, 24) {
		t.Error("the size is not clamped or an unknown view is not the list")
	}
}

// The views emit SGR sequences only, and among them only the documented
// set: bold, reverse, reset; the bright colours 90–94 for the status
// colours 8–12 (lipgloss's form for the palette 0–15), alone or after
// bold — the verdict emits the bold-plus-bright form (1;92 … 1;94);
// 38;5;N for the
// rest — 78, 203, 212, 214, 238, 241 in the views, 59 for the three greys
// of the footer's key hints (bubbles' adaptive colours, once converted).
// The documentation's converter relies on this list.
func TestSnapshot_emitsOnlyTheDocumentedSequences(t *testing.T) {
	palette := map[string]bool{"59": true, "78": true, "203": true, "212": true, "214": true, "238": true, "241": true}
	bright := regexp.MustCompile(`^(1;)?9[0-4]$`)
	for _, view := range snapshotViews {
		for _, size := range [][2]int{{100, 24}, {62, 20}} {
			v := Snapshot(view, size[0], size[1])
			for _, seq := range ansiSequence.FindAllString(v, -1) {
				params := strings.TrimSuffix(strings.TrimPrefix(seq, "\x1b["), "m")
				switch {
				case params == "0" || params == "1" || params == "7", bright.MatchString(params):
				case strings.HasPrefix(params, "38;5;") && palette[strings.TrimPrefix(params, "38;5;")]:
				case strings.HasPrefix(params, "1;38;5;") && palette[strings.TrimPrefix(params, "1;38;5;")]:
				default:
					t.Errorf("%s %dx%d: %q is outside the contract", view, size[0], size[1], seq)
				}
			}
		}
	}
}

// Two snapshots are alike, and neither the machine's clock nor its time
// zone plays a part: the demonstration has a clock of its own.
func TestSnapshot_isDeterministic(t *testing.T) {
	loc := time.Local
	time.Local = time.UTC
	defer func() { time.Local = loc }()
	for _, view := range snapshotViews {
		if a, b := Snapshot(view, 100, 24), Snapshot(view, 100, 24); a != b {
			t.Errorf("%s: two snapshots differ", view)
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
