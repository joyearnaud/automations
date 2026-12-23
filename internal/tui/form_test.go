package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

// setField replaces the content of the field of name with value, as if the
// user had typed it; a choice must be one of its options.
func setField(t *testing.T, f *form, name, value string) {
	t.Helper()
	for i := range f.fields {
		if f.fields[i].name != name {
			continue
		}
		if value != "" && f.fields[i].kind == kindChoice && !f.fields[i].offers(value) {
			t.Fatalf("%q is not an option of the %s field", value, name)
		}
		f.fields[i].value, f.fields[i].cursor = value, len([]rune(value))
		return
	}
	t.Fatalf("no %q field", name)
}

// sampleAutomation is a valid automation as the registry lists it, a sample
// after the help's examples.
func sampleAutomation(slug string) registry.Automation {
	return registry.Automation{
		Slug:                   slug,
		Name:                   "Nightly document backup",
		Enabled:                true,
		Agent:                  registry.AgentPi,
		Cwd:                    "~/.local/share/automations/" + slug,
		Schedule:               "daily 09:00",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "Check last night's backup.",
	}
}

func TestForm_createComposesSchedule(t *testing.T) {
	cases := []struct{ freq, clock, day, cron, want string }{
		{freqDaily, "09:00", "", "", "daily 09:00"},
		{freqWeekdays, "09:00", "", "", "weekdays 09:00"},
		{freqWeekly, "09:00", "mon", "", "weekly mon 09:00"},
		{freqHourly, "", "", "", "hourly"},
		{freqCron, "", "", "0 9 * * 1-5", "cron 0 9 * * 1-5"},
	}
	for _, tc := range cases {
		f := newForm(registry.Automation{}, true, nil, i18n.English)
		setField(t, f, fieldName, "Nightly document backup")
		setField(t, f, fieldFolder, "/tmp")
		setField(t, f, fieldPrompt, "do")
		setField(t, f, fieldFrequency, tc.freq)
		setField(t, f, fieldTime, tc.clock)
		setField(t, f, fieldWeekday, tc.day)
		setField(t, f, fieldCron, tc.cron)
		a, err := f.value()
		if err != nil {
			t.Errorf("%s: %v", tc.want, err)
			continue
		}
		if a.Schedule != tc.want || a.Slug != "nightly-document-backup" || a.Name != "Nightly document backup" {
			t.Errorf("got %+v", a)
		}
	}
}

// A validation error is prefixed with the label of the field that caused
// it: the registry's message is recognised in either language, whatever the
// process default, so the field is named in the form's own language.
func TestForm_validationErrorsNameTheField(t *testing.T) {
	f := newForm(registry.Automation{}, true, []string{"taken"}, i18n.English)
	setField(t, f, fieldName, "Taken")
	setField(t, f, fieldFolder, "/tmp")
	setField(t, f, fieldPrompt, "x")
	setField(t, f, fieldFrequency, freqDaily)
	setField(t, f, fieldTime, "09:00")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), `name: the slug "taken" is already taken, change the name`) {
		t.Errorf("duplicate slug err = %v", err)
	}
	setField(t, f, fieldName, "Free")
	setField(t, f, fieldTime, "9:00")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), `time: schedule "daily 9:00" invalid`) {
		t.Errorf("time err = %v", err)
	}
	// A spec that does not parse names the cron field under the cron
	// frequency, the time field otherwise.
	setField(t, f, fieldFrequency, freqCron)
	setField(t, f, fieldCron, "nope")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), `cron: schedule "cron nope" invalid`) {
		t.Errorf("cron err = %v", err)
	}
	setField(t, f, fieldFrequency, freqDaily)
	setField(t, f, fieldTime, "09:00")
	setField(t, f, fieldTimezone, "Mars/Olympus")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), `timezone: unknown timezone "Mars/Olympus"`) {
		t.Errorf("timezone err = %v", err)
	}
	setField(t, f, fieldTimezone, "Europe/Paris")
	setField(t, f, fieldAgent, "command")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), `command: the command is required for the "command" agent`) {
		t.Errorf("command err = %v", err)
	}
	setField(t, f, fieldCommand, "echo ok")
	setField(t, f, fieldFolder, "relative")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), `folder: path "relative" is relative`) {
		t.Errorf("folder err = %v", err)
	}
	setField(t, f, fieldFolder, "~/x")
	if _, err := f.value(); err != nil {
		t.Errorf("valid form rejected: %v", err)
	}
	// A number field that is not a number is named before anything else.
	setField(t, f, fieldGrace, "a lot")
	if _, err := f.value(); err == nil || !strings.Contains(err.Error(), `grace (min): "a lot" is not a whole number`) {
		t.Errorf("grace err = %v", err)
	}
}

// locate recognises the registry's message in either language: the registry
// builds its errors with the process default, which may differ from the
// form's language, and the field is named in the form's.
func TestForm_locateNamesTheFieldWhateverTheRegistryLanguage(t *testing.T) {
	for _, tc := range []struct {
		name               string
		form, registryLang i18n.Language
	}{
		{"English message, French form", i18n.French, i18n.English},
		{"French message, English form", i18n.English, i18n.French},
	} {
		f := newForm(registry.Automation{}, true, nil, tc.form)
		msg := i18n.T(tc.registryLang, "error.registry.timezoneUnknown", "Mars/Olympus")
		err := f.locate(errors.New(msg))
		if want := i18n.T(tc.form, "form.error.field", i18n.T(tc.form, "form.label.timezone"), msg); err == nil || err.Error() != want {
			t.Errorf("%s: locate = %v, want %q", tc.name, err, want)
		}
	}
	// A message that names no field is returned as is.
	f := newForm(registry.Automation{}, true, nil, i18n.English)
	if err := f.locate(errors.New("something else")); err == nil || err.Error() != "something else" {
		t.Errorf("a message that names no field must stay as it is: %v", err)
	}
}

// Every message locate matches is in the catalogue, in both languages: a
// key the catalogue dropped would silently stop naming its field.
func TestForm_locateMatchesCatalogueMessages(t *testing.T) {
	var keys []string
	for _, v := range validationFields {
		keys = append(keys, v.key)
	}
	keys = append(keys, scheduleMessages...)
	for _, key := range keys {
		for _, lang := range i18n.Supported {
			if got := i18n.T(lang, key); got == key {
				t.Errorf("%s has no message for %q", lang, key)
			}
		}
	}
}

func TestForm_editKeepsSlugAndDefaults(t *testing.T) {
	f := newForm(sampleAutomation("backup"), false, []string{"backup"}, i18n.English)
	setField(t, f, fieldName, "Other name")
	a, err := f.value()
	if err != nil || a.Slug != "backup" || a.Name != "Other name" || a.Schedule != "daily 09:00" || a.Timezone != "Europe/Paris" || a.GraceMinutes != 720 {
		t.Errorf("a = %+v, err = %v", a, err)
	}
}

func TestForm_editFillsTheStructuredFields(t *testing.T) {
	cases := []struct{ schedule, freq, clock, day, cron string }{
		{"daily 09:00", freqDaily, "09:00", "mon", ""},
		{"weekdays 17:30", freqWeekdays, "17:30", "mon", ""},
		{"weekly sun 09:00", freqWeekly, "09:00", "sun", ""},
		{"hourly", freqHourly, "", "mon", ""},
		{"cron 0 9 * * 1-5", freqCron, "", "mon", "0 9 * * 1-5"},
		{"every tuesday", freqCron, "", "mon", "every tuesday"}, // an unknown shape stays as written
	}
	for _, tc := range cases {
		a := sampleAutomation("backup")
		a.Schedule = tc.schedule
		f := newForm(a, false, []string{"backup"}, i18n.English)
		for name, want := range map[string]string{fieldFrequency: tc.freq, fieldTime: tc.clock, fieldWeekday: tc.day, fieldCron: tc.cron} {
			if got := f.field(name).value; got != want {
				t.Errorf("%s: %s = %q, want %q", tc.schedule, name, got, want)
			}
		}
		// The other values come from the automation, not from the defaults.
		if got := f.field(fieldModel).value; got != "" || f.field(fieldPrompt).value != a.Prompt || f.field(fieldTimeout).value != "60" {
			t.Errorf("%s: model %q, prompt %q, timeout %q", tc.schedule, got, f.field(fieldPrompt).value, f.field(fieldTimeout).value)
		}
	}
}

func TestForm_valueKeepsOnlyWhatTheAgentUses(t *testing.T) {
	a := sampleAutomation("backup")
	a.Model, a.Command = "zai/glm-5.3-flash", "echo ok"
	f := newForm(a, false, []string{"backup"}, i18n.English)
	got, err := f.value()
	if err != nil || got.Model != "zai/glm-5.3-flash" || got.Command != "" {
		t.Errorf("pi keeps its model only: %+v, %v", got, err)
	}
	setField(t, f, fieldAgent, "command")
	if got, err := f.value(); err != nil || got.Model != "" || got.Command != "echo ok" {
		t.Errorf("command keeps its command only: %+v, %v", got, err)
	}
	// Enabled and the precheck timeout are not on the form: they carry over.
	if !got.Enabled || got.PrecheckTimeoutSeconds != 60 {
		t.Errorf("carried over: %+v", got)
	}
}

func TestForm_keys(t *testing.T) {
	f := newForm(registry.Automation{}, true, nil, i18n.English)
	if f.focusName() != fieldName {
		t.Errorf("first focus = %s", f.focusName())
	}
	f.Update(key(tea.KeyTab))
	if f.focusName() != fieldAgent {
		t.Errorf("after tab = %s", f.focusName())
	}
	f.Update(key(tea.KeyShiftTab))
	if f.focusName() != fieldName {
		t.Errorf("after shift+tab = %s", f.focusName())
	}
	// ctrl+s submits what validates; a form that does not keeps its error.
	if _, cmd := f.Update(key(tea.KeyCtrlS)); cmd != nil || !strings.Contains(f.err, "slug") {
		t.Errorf("ctrl+s on an empty form: cmd %v, err %q", cmd, f.err)
	}
	setField(t, f, fieldName, "Test")
	setField(t, f, fieldFolder, "/tmp")
	setField(t, f, fieldPrompt, "x")
	if _, cmd := f.Update(key(tea.KeyCtrlS)); cmd == nil {
		t.Error("ctrl+s does not submit")
	}
	if _, cmd := f.Update(key(tea.KeyEscape)); cmd == nil {
		t.Error("esc does not cancel")
	}
}

func TestForm_typingAndChoices(t *testing.T) {
	f := newForm(registry.Automation{}, true, nil, i18n.English)
	// Typing inserts at the cursor; ← and backspace edit behind it, delete
	// ahead of it.
	for _, r := range "Backup" {
		f.Update(press(r))
	}
	f.Update(key(tea.KeyLeft))
	f.Update(press('J'))
	if got := f.field(fieldName).value; got != "BackuJp" {
		t.Errorf("name = %q", got)
	}
	f.Update(key(tea.KeyBackspace))
	f.Update(key(tea.KeyDelete))
	f.Update(press('q'))
	if got := f.field(fieldName).value; got != "Backuq" {
		t.Errorf("name = %q", got)
	}
	// A choice follows its arrows; a letter jumps to the next option shown
	// with it; ↓ reaches the next field that applies.
	f.Update(key(tea.KeyTab))
	if f.focusName() != fieldAgent {
		t.Fatalf("focus = %s", f.focusName())
	}
	f.Update(press('c'))
	if got := f.field(fieldAgent).value; got != registry.AgentCommand {
		t.Errorf("agent = %q", got)
	}
	f.Update(key(tea.KeyRight))
	if got := f.field(fieldAgent).value; got != registry.AgentPi {
		t.Errorf("agent after → = %q", got)
	}
	f.Update(key(tea.KeyDown)) // model
	f.Update(key(tea.KeyDown)) // the command does not apply to pi: frequency
	f.Update(press('w'))
	f.Update(press('w')) // weekdays, then weekly
	f.Update(press('e')) // no frequency starts with e
	f.Update(key(tea.KeyDown))
	if f.focusName() != fieldTime || f.field(fieldFrequency).value != freqWeekly {
		t.Fatalf("focus = %s, frequency = %q", f.focusName(), f.field(fieldFrequency).value)
	}
	f.Update(key(tea.KeyTab))
	if f.focusName() != fieldWeekday {
		t.Fatalf("the weekly form skips the weekday: focus = %s", f.focusName())
	}
	f.Update(press('s'))
	f.Update(press('s')) // the next ones shown with s: Sat, then Sun
	if got := f.field(fieldWeekday).value; got != "sun" {
		t.Errorf("weekday = %q, want the second one shown with s (Sat, Sun)", got)
	}
	// With the command agent, tab reaches the command and skips the model.
	setField(t, f, fieldAgent, "command")
	for range 3 {
		f.Update(key(tea.KeyShiftTab)) // time, frequency, command
	}
	if f.focusName() != fieldCommand {
		t.Fatalf("focus = %s, want command", f.focusName())
	}
	f.Update(press('a'))
	f.Update(press('5'))
	if got := f.field(fieldCommand).value; got != "a5" {
		t.Errorf("command = %q", got)
	}
	f.Update(key(tea.KeyShiftTab))
	if f.focusName() != fieldAgent {
		t.Fatalf("focus = %s, want agent", f.focusName())
	}
	// The prompt takes several lines: enter splits, ↑ and ↓ move inside it,
	// end goes to the end of the line, backspace at the start of a line
	// joins it to the previous one.
	setField(t, f, fieldAgent, "pi")
	for f.focusName() != fieldPrompt {
		f.Update(key(tea.KeyTab))
	}
	f.Update(key(tea.KeyCtrlA))
	f.Update(press('l'))
	f.Update(key(tea.KeyEnter))
	f.Update(press('b'))
	if got := f.field(fieldPrompt).value; got != "l\nb" {
		t.Fatalf("prompt = %q", got)
	}
	f.Update(key(tea.KeyUp))
	f.Update(key(tea.KeyEnd))
	f.Update(press('a'))
	f.Update(key(tea.KeyHome))
	f.Update(key(tea.KeyDown)) // the start of the second line
	f.Update(key(tea.KeyBackspace))
	if got := f.field(fieldPrompt).value; got != "lab" {
		t.Fatalf("prompt = %q", got)
	}
	f.Update(key(tea.KeyUp)) // one line left: the focus moves up a field
	if f.focusName() != fieldCaffeinate {
		t.Errorf("↑ on the first prompt line: focus = %s", f.focusName())
	}
	v := newForm(registry.Automation{}, true, nil, i18n.English).View()
	for _, want := range []string{"New automation", fieldName, fieldAgent, fieldFrequency, "grace (min)", fieldPrecheck, fieldCaffeinate, fieldPrompt} {
		if !strings.Contains(v, want) {
			t.Errorf("form view lacks %q:\n%s", want, v)
		}
	}
	if !strings.Contains(v, "Mon") || !strings.Contains(v, "weekdays") {
		t.Errorf("choices are not shown:\n%s", v)
	}
}

func TestForm_caffeinateDefaultAndEditRoundTrip(t *testing.T) {
	// Creation defaults to true ([yes] no).
	f := newForm(registry.Automation{}, true, nil, i18n.English)
	if got := f.field(fieldCaffeinate).value; got != "true" {
		t.Fatalf("creation default = %q, want true", got)
	}
	if v := Strip(f.View()); !strings.Contains(v, "[yes] no") {
		t.Errorf("creation form lacks [yes] no:\n%s", v)
	}
	setField(t, f, fieldName, "Test")
	setField(t, f, fieldFolder, "/tmp")
	setField(t, f, fieldPrompt, "hello")
	a, err := f.value()
	if err != nil || !a.Caffeinate {
		t.Fatalf("creation submit = (%+v, %v), want Caffeinate=true", a, err)
	}

	// Toggling via keyboard ('n') produces false.
	for f.focusName() != fieldCaffeinate {
		f.Update(key(tea.KeyTab))
	}
	f.Update(press('n'))
	if v := Strip(f.View()); !strings.Contains(v, "yes [no]") {
		t.Errorf("toggled form lacks yes [no]:\n%s", v)
	}
	a, err = f.value()
	if err != nil || a.Caffeinate {
		t.Fatalf("toggled submit = (%+v, %v), want Caffeinate=false", a, err)
	}

	// Editing an existing automation with Caffeinate=false opens as [no] and preserves false.
	existing := sampleAutomation("nocaf")
	existing.Caffeinate = false
	ef := newForm(existing, false, nil, i18n.English)
	if got := ef.field(fieldCaffeinate).value; got != "false" {
		t.Fatalf("edit initial = %q, want false", got)
	}
	if v := Strip(ef.View()); !strings.Contains(v, "yes [no]") {
		t.Errorf("edit form lacks yes [no]:\n%s", v)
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
