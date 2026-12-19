package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/joyearnaud/automations/internal/registry"
)

// setField replaces the content of the field of label with value, as if the
// user had typed it; a choice must be one of its options.
func setField(t *testing.T, f *form, label, value string) {
	t.Helper()
	for i := range f.fields {
		if f.fields[i].label != label {
			continue
		}
		if value != "" && f.fields[i].kind == fieldChoice && !f.fields[i].offers(value) {
			t.Fatalf("%q is not an option of the %s field", value, label)
		}
		f.fields[i].value, f.fields[i].cursor = value, len([]rune(value))
		return
	}
	t.Fatalf("no %q field", label)
}

// sampleAutomation is a valid automation as the registry lists it, a sample
// after the help's examples.
func sampleAutomation(slug string) registry.Automation {
	return registry.Automation{
		Slug:                   slug,
		Name:                   "Sauvegarde de documents",
		Enabled:                true,
		Agent:                  registry.AgentPi,
		Cwd:                    "~/.local/share/automations/" + slug,
		Schedule:               "daily 09:00",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "Vérifie la sauvegarde de la nuit.",
	}
}

func TestForm_createComposesSchedule(t *testing.T) {
	cases := []struct{ freq, heure, jour, cron, want string }{
		{"quotidien", "09:00", "", "", "daily 09:00"},
		{"jours ouvrés", "09:00", "", "", "weekdays 09:00"},
		{"hebdomadaire", "09:00", "mon", "", "weekly mon 09:00"},
		{"horaire", "", "", "", "hourly"},
		{"cron", "", "", "0 9 * * 1-5", "cron 0 9 * * 1-5"},
	}
	for _, tc := range cases {
		f := newForm(registry.Automation{}, true, nil)
		setField(t, f, "nom", "Sauvegarde de documents")
		setField(t, f, "dossier", "/tmp")
		setField(t, f, "prompt", "fais")
		setField(t, f, "fréquence", tc.freq)
		setField(t, f, "heure", tc.heure)
		setField(t, f, "jour", tc.jour)
		setField(t, f, "cron", tc.cron)
		a, err := f.value()
		if err != nil {
			t.Errorf("%s: %v", tc.want, err)
			continue
		}
		if a.Schedule != tc.want || a.Slug != "sauvegarde-de-documents" || a.Name != "Sauvegarde de documents" {
			t.Errorf("got %+v", a)
		}
	}
}

func TestForm_validationErrorsNameTheField(t *testing.T) {
	f := newForm(registry.Automation{}, true, []string{"pris"})
	setField(t, f, "nom", "Pris")
	setField(t, f, "dossier", "/tmp")
	setField(t, f, "prompt", "x")
	setField(t, f, "fréquence", "quotidien")
	setField(t, f, "heure", "09:00")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), "slug") {
		t.Errorf("dup slug err = %v", err)
	}
	setField(t, f, "nom", "Libre")
	setField(t, f, "heure", "9:00")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), "heure") {
		t.Errorf("heure err = %v", err)
	}
	setField(t, f, "heure", "09:00")
	setField(t, f, "fuseau", "Mars/Olympos")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), "fuseau") {
		t.Errorf("fuseau err = %v", err)
	}
	setField(t, f, "fuseau", "Europe/Paris")
	setField(t, f, "agent", "command")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), "commande") {
		t.Errorf("commande err = %v", err)
	}
	setField(t, f, "commande", "echo ok")
	setField(t, f, "dossier", "relatif")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), "dossier") {
		t.Errorf("dossier err = %v", err)
	}
	setField(t, f, "dossier", "~/x")
	if _, err := f.value(); err != nil {
		t.Errorf("valid form rejected: %v", err)
	}
	// A number field that is not a number is named before anything else.
	setField(t, f, "rattrapage (min)", "beaucoup")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), "rattrapage") {
		t.Errorf("rattrapage err = %v", err)
	}
}

func TestForm_editKeepsSlugAndDefaults(t *testing.T) {
	f := newForm(sampleAutomation("backup"), false, []string{"backup"})
	setField(t, f, "nom", "Autre nom")
	a, err := f.value()
	if err != nil || a.Slug != "backup" || a.Name != "Autre nom" || a.Schedule != "daily 09:00" || a.Timezone != "Europe/Paris" || a.GraceMinutes != 720 {
		t.Errorf("a = %+v, err = %v", a, err)
	}
}

func TestForm_editFillsTheStructuredFields(t *testing.T) {
	cases := []struct{ schedule, freq, heure, jour, cron string }{
		{"daily 09:00", "quotidien", "09:00", "mon", ""},
		{"weekdays 17:30", "jours ouvrés", "17:30", "mon", ""},
		{"weekly sun 09:00", "hebdomadaire", "09:00", "sun", ""},
		{"hourly", "horaire", "", "mon", ""},
		{"cron 0 9 * * 1-5", "cron", "", "mon", "0 9 * * 1-5"},
		{"chaque mardi", "cron", "", "mon", "chaque mardi"}, // an unknown shape stays as written
	}
	for _, tc := range cases {
		a := sampleAutomation("backup")
		a.Schedule = tc.schedule
		f := newForm(a, false, []string{"backup"})
		for label, want := range map[string]string{"fréquence": tc.freq, "heure": tc.heure, "jour": tc.jour, "cron": tc.cron} {
			if got := f.field(label).value; got != want {
				t.Errorf("%s: %s = %q, want %q", tc.schedule, label, got, want)
			}
		}
		// The other values come from the automation, not from the defaults.
		if got := f.field("modèle").value; got != "" || f.field("prompt").value != a.Prompt || f.field("plafond (min)").value != "60" {
			t.Errorf("%s: modèle %q, prompt %q, plafond %q", tc.schedule, got, f.field("prompt").value, f.field("plafond (min)").value)
		}
	}
}

func TestForm_valueKeepsOnlyWhatTheAgentUses(t *testing.T) {
	a := sampleAutomation("backup")
	a.Model, a.Command = "zai/glm-5.3-flash", "echo ok"
	f := newForm(a, false, []string{"backup"})
	got, err := f.value()
	if err != nil || got.Model != "zai/glm-5.3-flash" || got.Command != "" {
		t.Errorf("pi keeps its model only: %+v, %v", got, err)
	}
	setField(t, f, "agent", "command")
	if got, err := f.value(); err != nil || got.Model != "" || got.Command != "echo ok" {
		t.Errorf("command keeps its command only: %+v, %v", got, err)
	}
	// Enabled and the precheck timeout are not on the form: they carry over.
	if !got.Enabled || got.PrecheckTimeoutSeconds != 60 {
		t.Errorf("carried over: %+v", got)
	}
}

func TestForm_keys(t *testing.T) {
	f := newForm(registry.Automation{}, true, nil)
	if f.focusLabel() != "nom" {
		t.Errorf("first focus = %s", f.focusLabel())
	}
	f.Update(key(tea.KeyTab))
	if f.focusLabel() != "agent" {
		t.Errorf("after tab = %s", f.focusLabel())
	}
	f.Update(key(tea.KeyShiftTab))
	if f.focusLabel() != "nom" {
		t.Errorf("after shift+tab = %s", f.focusLabel())
	}
	// ctrl+s submits what validates; a form that does not keeps its error.
	if _, cmd := f.Update(key(tea.KeyCtrlS)); cmd != nil || !strings.Contains(f.err, "slug") {
		t.Errorf("ctrl+s on an empty form: cmd %v, err %q", cmd, f.err)
	}
	setField(t, f, "nom", "Test")
	setField(t, f, "dossier", "/tmp")
	setField(t, f, "prompt", "x")
	if _, cmd := f.Update(key(tea.KeyCtrlS)); cmd == nil {
		t.Error("ctrl+s does not submit")
	}
	if _, cmd := f.Update(key(tea.KeyEscape)); cmd == nil {
		t.Error("esc does not cancel")
	}
}

func TestForm_typingAndChoices(t *testing.T) {
	f := newForm(registry.Automation{}, true, nil)
	// Typing inserts at the cursor; ← and backspace edit behind it, delete
	// ahead of it.
	for _, r := range "Sauvegarde" {
		f.Update(press(r))
	}
	f.Update(key(tea.KeyLeft))
	f.Update(press('J'))
	if got := f.field("nom").value; got != "SauvegardJe" {
		t.Errorf("nom = %q", got)
	}
	f.Update(key(tea.KeyBackspace))
	f.Update(key(tea.KeyDelete))
	f.Update(press('q'))
	if got := f.field("nom").value; got != "Sauvegardq" {
		t.Errorf("nom = %q", got)
	}
	// A choice follows its arrows; a letter jumps to the next option shown
	// with it; ↓ reaches the next field that applies.
	f.Update(key(tea.KeyTab))
	if f.focusLabel() != "agent" {
		t.Fatalf("focus = %s", f.focusLabel())
	}
	f.Update(press('c'))
	if got := f.field("agent").value; got != registry.AgentCommand {
		t.Errorf("agent = %q", got)
	}
	f.Update(key(tea.KeyRight))
	if got := f.field("agent").value; got != registry.AgentPi {
		t.Errorf("agent after → = %q", got)
	}
	f.Update(key(tea.KeyDown)) // modèle
	f.Update(key(tea.KeyDown)) // the command does not apply to pi: fréquence
	f.Update(press('h'))
	f.Update(press('e')) // no frequency starts with e
	f.Update(key(tea.KeyDown))
	if f.focusLabel() != "heure" || f.field("fréquence").value != "hebdomadaire" {
		t.Fatalf("focus = %s, fréquence = %q", f.focusLabel(), f.field("fréquence").value)
	}
	f.Update(key(tea.KeyTab))
	if f.focusLabel() != "jour" {
		t.Fatalf("the weekly form skips the weekday: focus = %s", f.focusLabel())
	}
	f.Update(press('d'))
	if got := f.field("jour").value; got != "sun" {
		t.Errorf("jour = %q, want the next one shown with d (dim.)", got)
	}
	// With the command agent, tab reaches the command and skips the model.
	setField(t, f, "agent", "command")
	for range 3 {
		f.Update(key(tea.KeyShiftTab)) // heure, fréquence, commande
	}
	if f.focusLabel() != "commande" {
		t.Fatalf("focus = %s, want commande", f.focusLabel())
	}
	f.Update(press('a'))
	f.Update(press('5'))
	if got := f.field("commande").value; got != "a5" {
		t.Errorf("commande = %q", got)
	}
	f.Update(key(tea.KeyShiftTab))
	if f.focusLabel() != "agent" {
		t.Fatalf("focus = %s, want agent", f.focusLabel())
	}
	// The prompt takes several lines: enter splits, ↑ and ↓ move inside it,
	// end goes to the end of the line, backspace at the start of a line
	// joins it to the previous one.
	setField(t, f, "agent", "pi")
	for f.focusLabel() != "prompt" {
		f.Update(key(tea.KeyTab))
	}
	f.Update(key(tea.KeyCtrlA))
	f.Update(press('l'))
	f.Update(key(tea.KeyEnter))
	f.Update(press('b'))
	if got := f.field("prompt").value; got != "l\nb" {
		t.Fatalf("prompt = %q", got)
	}
	f.Update(key(tea.KeyUp))
	f.Update(key(tea.KeyEnd))
	f.Update(press('a'))
	f.Update(key(tea.KeyHome))
	f.Update(key(tea.KeyDown)) // the start of the second line
	f.Update(key(tea.KeyBackspace))
	if got := f.field("prompt").value; got != "lab" {
		t.Fatalf("prompt = %q", got)
	}
	f.Update(key(tea.KeyUp)) // one line left: the focus moves up a field
	if f.focusLabel() != labelCaffeinate {
		t.Errorf("↑ on the first prompt line: focus = %s", f.focusLabel())
	}
	v := newForm(registry.Automation{}, true, nil).View()
	for _, want := range []string{"Nouvelle automatisation", "nom", "agent", "fréquence", "rattrapage (min)", "pré-vérification", "caffeinate", "prompt"} {
		if !strings.Contains(v, want) {
			t.Errorf("form view lacks %q:\n%s", want, v)
		}
	}
	if !strings.Contains(v, "lun.") || !strings.Contains(v, "jours ouvrés") {
		t.Errorf("choices are not shown:\n%s", v)
	}
}

func TestForm_caffeinateDefaultAndEditRoundTrip(t *testing.T) {
	// Creation defaults to true ([oui] non).
	f := newForm(registry.Automation{}, true, nil)
	if got := f.field(labelCaffeinate).value; got != "true" {
		t.Fatalf("creation default = %q, want true", got)
	}
	if v := Strip(f.View()); !strings.Contains(v, "[oui] non") {
		t.Errorf("creation form lacks [oui] non:\n%s", v)
	}
	setField(t, f, labelNom, "Test")
	setField(t, f, labelDossier, "/tmp")
	setField(t, f, labelPrompt, "bonjour")
	a, err := f.value()
	if err != nil || !a.Caffeinate {
		t.Fatalf("creation submit = (%+v, %v), want Caffeinate=true", a, err)
	}

	// Toggling via keyboard ('n') produces false.
	for f.focusLabel() != labelCaffeinate {
		f.Update(key(tea.KeyTab))
	}
	f.Update(press('n'))
	if v := Strip(f.View()); !strings.Contains(v, "oui [non]") {
		t.Errorf("toggled form lacks oui [non]:\n%s", v)
	}
	a, err = f.value()
	if err != nil || a.Caffeinate {
		t.Fatalf("toggled submit = (%+v, %v), want Caffeinate=false", a, err)
	}

	// Editing an existing automation with Caffeinate=false opens as [non] and preserves false.
	existing := sampleAutomation("nocaf")
	existing.Caffeinate = false
	ef := newForm(existing, false, nil)
	if got := ef.field(labelCaffeinate).value; got != "false" {
		t.Fatalf("edit initial = %q, want false", got)
	}
	if v := Strip(ef.View()); !strings.Contains(v, "oui [non]") {
		t.Errorf("edit form lacks oui [non]:\n%s", v)
	}
	got, err := ef.value()
	if err != nil || got.Caffeinate {
		t.Fatalf("edit untouched submit = (%+v, %v), want Caffeinate=false", got, err)
	}
}

// The cursor highlights the character under it once, never draws it twice:
// the text around the cursor stays exactly the field's value.
func TestForm_cursorDoesNotDuplicateTheCharacter(t *testing.T) {
	for _, tc := range []struct {
		line string
		col  int
	}{
		{"Logseq", 1}, {"Logseq", 0}, {"Logseq", 5}, {"Logseq", 6}, {"", 0}, {"a", 0},
	} {
		got := Strip(cursorText(tc.line, tc.col))
		want := tc.line
		if tc.col == len([]rune(tc.line)) {
			want += " "
		}
		if got != want {
			t.Errorf("cursorText(%q, %d) = %q, want %q", tc.line, tc.col, got, want)
		}
	}
}
