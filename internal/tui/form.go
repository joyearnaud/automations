package tui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	bkey "github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/schedule"
)

// formSubmitMsg asks the model to save a: the form validated it.
type formSubmitMsg struct{ a registry.Automation }

// formCancelMsg leaves the form without saving.
type formCancelMsg struct{}

// ModelsLister lists the models pi offers, as the lines `pi --list-models`
// prints them (provider, model, …): the help of the model field keeps
// provider/model of each. nil leaves the help its fallback sentence.
type ModelsLister func() ([]string, error)

// modelsMsg is the lister's answer to a help opened with the agent pi:
// lines as the lister printed them, err why there are none.
type modelsMsg struct {
	lines []string
	err   error
}

// formFooterLines is what the model's footer takes under the open help:
// the status line, blank while nothing is reported, and the help's one line
// of hints. The open help leaves them out of the terminal's height.
const formFooterLines = 2

// fieldKind is how a field is edited and checked.
type fieldKind int

const (
	kindText   fieldKind = iota // one line of text
	kindPrompt                  // several lines, enter adds one
	kindChoice                  // one of the options, ← → to change
	kindNumber                  // an integer
)

// The fields of the form, named as the tail of their form.label.* and
// form.help.* messages: the view shows the label, an error names the field
// to fix with it.
const (
	fieldName       = "name"
	fieldAgent      = "agent"
	fieldModel      = "model"
	fieldCommand    = "command"
	fieldFrequency  = "frequency"
	fieldTime       = "time"
	fieldWeekday    = "weekday"
	fieldCron       = "cron"
	fieldTimezone   = "timezone"
	fieldFolder     = "folder"
	fieldGrace      = "grace"
	fieldTimeout    = "timeout"
	fieldPrecheck   = "precheck"
	fieldCaffeinate = "caffeinate"
	fieldPrompt     = "prompt"
)

// The frequencies of the choice field: the value kept is the spec's keyword,
// the option is shown with its form.option.* message.
const (
	freqDaily    = "daily"
	freqWeekdays = "weekdays"
	freqWeekly   = "weekly"
	freqHourly   = "hourly"
	freqCron     = "cron"
)

// formOption is one choice of a field: the value kept, and how it is shown
// when that differs ("" shows the value).
type formOption struct{ value, shown string }

func (o formOption) label() string {
	if o.shown != "" {
		return o.shown
	}
	return o.value
}

func simpleOptions(values ...string) []formOption {
	options := make([]formOption, len(values))
	for i, v := range values {
		options[i].value = v
	}
	return options
}

// agentOptions are the three agents, shown as written.
var agentOptions = simpleOptions(registry.AgentPi, registry.AgentAnte, registry.AgentCommand)

// freqOptions are the frequencies in lang, the spec's keyword as value.
func freqOptions(lang i18n.Language) []formOption {
	return []formOption{
		{freqDaily, i18n.T(lang, "form.option.daily")},
		{freqWeekdays, i18n.T(lang, "form.option.weekdays")},
		{freqWeekly, i18n.T(lang, "form.option.weekly")},
		{freqHourly, i18n.T(lang, "form.option.hourly")},
		{freqCron, i18n.T(lang, "form.option.cron")},
	}
}

// dayOptions are the weekdays, Monday first, shown with their abbreviation
// in lang; the value is the spec's keyword.
func dayOptions(lang i18n.Language) []formOption {
	return []formOption{
		{"mon", i18n.WeekdayAbbr(lang, time.Monday)}, {"tue", i18n.WeekdayAbbr(lang, time.Tuesday)},
		{"wed", i18n.WeekdayAbbr(lang, time.Wednesday)}, {"thu", i18n.WeekdayAbbr(lang, time.Thursday)},
		{"fri", i18n.WeekdayAbbr(lang, time.Friday)}, {"sat", i18n.WeekdayAbbr(lang, time.Saturday)},
		{"sun", i18n.WeekdayAbbr(lang, time.Sunday)},
	}
}

// boolOptions are yes and no in lang, the detail pane's words; the value is
// what the TOML holds.
func boolOptions(lang i18n.Language) []formOption {
	return []formOption{{"true", i18n.T(lang, "tui.detail.yes")}, {"false", i18n.T(lang, "tui.detail.no")}}
}

var cursorStyle = lipgloss.NewStyle().Reverse(true)

// formField is one field: the text typed in it (for a choice, the value of
// the option chosen) and the cursor, in runes.
type formField struct {
	name    string // the field's name, the tail of its form.label.* and form.help.* keys
	kind    fieldKind
	value   string
	cursor  int
	options []formOption // kindChoice
}

// offers reports whether value is one of the field's options.
func (fl *formField) offers(value string) bool {
	return slices.ContainsFunc(fl.options, func(o formOption) bool { return o.value == value })
}

// choice is the index of the chosen option, 0 for a value that is not one.
func (fl *formField) choice() int {
	for i, o := range fl.options {
		if o.value == fl.value {
			return i
		}
	}
	return 0
}

// insert puts s at the cursor.
func (fl *formField) insert(s string) {
	rs := []rune(fl.value)
	out := append(append(append([]rune{}, rs[:fl.cursor]...), []rune(s)...), rs[fl.cursor:]...)
	fl.value = string(out)
	fl.cursor += len([]rune(s))
}

// backspace removes the rune before the cursor; in a prompt, the newline
// before the cursor joins the line to the previous one.
func (fl *formField) backspace() {
	if fl.cursor == 0 {
		return
	}
	rs := []rune(fl.value)
	fl.cursor--
	fl.value = string(rs[:fl.cursor]) + string(rs[fl.cursor+1:])
}

// delete removes the rune at the cursor.
func (fl *formField) delete() {
	rs := []rune(fl.value)
	if fl.cursor >= len(rs) {
		return
	}
	fl.value = string(rs[:fl.cursor]) + string(rs[fl.cursor+1:])
}

// position is the cursor's line, from the start of the value, and its
// column in that line, in runes.
func (fl *formField) position() (line, col int) {
	before := string([]rune(fl.value)[:fl.cursor])
	return strings.Count(before, "\n"), len([]rune(before[strings.LastIndex(before, "\n")+1:]))
}

// horizontal moves the cursor within its line by d runes, clamped to the
// line: a prompt's lines are edited one at a time.
func (fl *formField) horizontal(d int) {
	if d < 0 {
		_, col := fl.position()
		fl.cursor -= min(col, -d)
		return
	}
	fl.cursor += min(fl.toLineEnd(), d)
}

// lineEdge moves the cursor to the start (home) or the end of its line.
func (fl *formField) lineEdge(home bool) {
	if home {
		_, col := fl.position()
		fl.cursor -= col
		return
	}
	fl.cursor += fl.toLineEnd()
}

// toLineEnd is the number of runes from the cursor to the end of its line.
func (fl *formField) toLineEnd() int {
	rest := string([]rune(fl.value)[fl.cursor:])
	if i := strings.Index(rest, "\n"); i >= 0 {
		rest = rest[:i]
	}
	return len([]rune(rest))
}

// vertical moves the cursor of a prompt by d lines, keeping its column as
// far as the line allows; it reports whether the cursor moved.
func (fl *formField) vertical(d int) bool {
	if fl.kind != kindPrompt {
		return false
	}
	line, col := fl.position()
	lines := strings.Split(fl.value, "\n")
	if line+d < 0 || line+d >= len(lines) {
		return false
	}
	offset := 0
	for _, l := range lines[:line+d] {
		offset += len([]rune(l)) + 1
	}
	fl.cursor = offset + min(col, len([]rune(lines[line+d])))
	return true
}

// cursorText renders line with the cursor at col: the character under it
// in reverse video, a space at the end of the line.
func cursorText(line string, col int) string {
	rs := []rune(line)
	col = min(col, len(rs))
	at, rest := " ", ""
	if col < len(rs) {
		at, rest = string(rs[col]), string(rs[col+1:])
	}
	return string(rs[:col]) + cursorStyle.Render(at) + rest
}

// lines is the field as the view shows it, one string per line.
func (fl formField) lines() []string {
	switch fl.kind {
	case kindChoice:
		var parts []string
		for i, o := range fl.options {
			if i == fl.choice() {
				parts = append(parts, "["+o.label()+"]")
			} else {
				parts = append(parts, o.label())
			}
		}
		return []string{strings.Join(parts, " ")}
	case kindPrompt:
		line, col := fl.position()
		lines := strings.Split(fl.value, "\n")
		lines[line] = cursorText(lines[line], col)
		return lines
	}
	return []string{cursorText(fl.value, fl.cursor)}
}

// form is the create or edit screen: the automation's fields, one of them
// focused, and the error of the last submit; ctrl+h opens the help of the
// fields over them.
type form struct {
	fields   []formField
	focus    int
	creating bool
	slugs    []string            // taken; a creation refuses them
	original registry.Automation // the automation being edited, with the creation defaults applied at creation
	lang     i18n.Language       // the language of its labels, its help and its errors
	err      string              // why the last submit was refused
	width    int
	height   int // the terminal's; the help and the field window keep to it
	top      int // the first line of the form shown; the focused field stays in view

	lister ModelsLister // pi's models for the help; the model sets it

	help          bool           // the help panel is open over the fields
	helpView      viewport.Model // scrolls the help, its text wrapped at the width
	helpModels    []string       // the models the lister answered, provider/model; nil until it answered
	helpModelsErr bool           // the last listing failed; the next opening asks again
}

// newForm builds the form of a, its messages in lang: empty, with the
// defaults, when creating, else filled from a. The schedule is read back
// into the frequency and its fields; a spec of an unknown shape is kept as
// written in the cron field.
func newForm(a registry.Automation, creating bool, existingSlugs []string, lang i18n.Language) *form {
	if creating {
		a = registry.Automation{
			Enabled: true, Agent: registry.AgentPi, Schedule: "daily 09:00", Timezone: "Europe/Paris",
			GraceMinutes: 720, TimeoutMinutes: 60, PrecheckTimeoutSeconds: 60, Caffeinate: true,
		}
	}
	freq, clock, day, cron := freqCron, "", "mon", a.Schedule
	// The location only matters to Next: any parses the shape.
	if s, err := schedule.Parse(a.Schedule, time.UTC); err == nil {
		cron = ""
		switch s.Kind {
		case schedule.Daily:
			freq, clock = freqDaily, fmt.Sprintf("%02d:%02d", s.Hour, s.Min)
		case schedule.Weekdays:
			freq, clock = freqWeekdays, fmt.Sprintf("%02d:%02d", s.Hour, s.Min)
		case schedule.Weekly:
			freq, clock = freqWeekly, fmt.Sprintf("%02d:%02d", s.Hour, s.Min)
			day = strings.ToLower(s.Weekday.String()[:3])
		case schedule.Hourly:
			freq = freqHourly
		default:
			cron = s.CronSpec
		}
	}
	f := &form{
		creating: creating,
		slugs:    existingSlugs,
		original: a,
		lang:     lang,
		width:    defaultWidth,
		height:   defaultHeight,
		helpView: helpViewport(defaultWidth, defaultHeight),
		fields: []formField{
			{name: fieldName, kind: kindText, value: a.Name},
			{name: fieldAgent, kind: kindChoice, value: orDefault(a.Agent, registry.AgentPi), options: agentOptions},
			{name: fieldModel, kind: kindText, value: a.Model},
			{name: fieldCommand, kind: kindText, value: a.Command},
			{name: fieldFrequency, kind: kindChoice, value: freq, options: freqOptions(lang)},
			{name: fieldTime, kind: kindText, value: clock},
			{name: fieldWeekday, kind: kindChoice, value: day, options: dayOptions(lang)},
			{name: fieldCron, kind: kindText, value: cron},
			{name: fieldTimezone, kind: kindText, value: orDefault(a.Timezone, "Europe/Paris")},
			{name: fieldFolder, kind: kindText, value: a.Cwd},
			{name: fieldGrace, kind: kindNumber, value: strconv.Itoa(a.GraceMinutes)},
			{name: fieldTimeout, kind: kindNumber, value: strconv.Itoa(a.TimeoutMinutes)},
			{name: fieldPrecheck, kind: kindText, value: a.Precheck},
			{name: fieldCaffeinate, kind: kindChoice, value: strconv.FormatBool(a.Caffeinate), options: boolOptions(lang)},
			{name: fieldPrompt, kind: kindPrompt, value: a.Prompt},
		},
	}
	for i := range f.fields {
		f.fields[i].cursor = len([]rune(f.fields[i].value))
	}
	return f
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// helpViewport is the viewport of the help: it answers to the arrows, a
// line at a time, and to the pages, and swallows every other key, so that
// nothing reaches the fields while the help is open. Its width and height
// follow the terminal at each rendering.
func helpViewport(width, height int) viewport.Model {
	vp := viewport.New(width, height)
	vp.KeyMap = viewport.KeyMap{
		Up:       bkey.NewBinding(bkey.WithKeys("up")),
		Down:     bkey.NewBinding(bkey.WithKeys("down")),
		PageUp:   bkey.NewBinding(bkey.WithKeys("pgup")),
		PageDown: bkey.NewBinding(bkey.WithKeys("pgdown")),
	}
	return vp
}

// T is the message of key in the form's language, formatted with args.
func (f *form) T(key string, args ...any) string { return i18n.T(f.lang, key, args...) }

// label is the label of the field of name, as the view shows it and as an
// error names the field.
func (f *form) label(name string) string { return f.T("form.label." + name) }

// helpText is the help of the field of name.
func (f *form) helpText(name string) string { return f.T("form.help." + name) }

// field is the field of name.
func (f *form) field(name string) *formField {
	for i := range f.fields {
		if f.fields[i].name == name {
			return &f.fields[i]
		}
	}
	panic("no field " + name)
}

// text is the field's content, trimmed; a prompt keeps what was typed.
func (f *form) text(name string) string {
	if name == fieldPrompt {
		return f.field(name).value
	}
	return strings.TrimSpace(f.field(name).value)
}

// focusName is the name of the focused field.
func (f *form) focusName() string { return f.fields[f.focus].name }

// focusLabel is the label of the focused field.
func (f *form) focusLabel() string { return f.label(f.focusName()) }

// applies reports whether the field takes part given the choices made: the
// model only to the agent pi and ante, the command only to command, the
// clock to the daily, weekdays and weekly forms, the weekday to the weekly
// one, the cron spec to the cron one.
func (f *form) applies(i int) bool {
	freq := f.text(fieldFrequency)
	switch f.fields[i].name {
	case fieldModel:
		return f.text(fieldAgent) != registry.AgentCommand
	case fieldCommand:
		return f.text(fieldAgent) == registry.AgentCommand
	case fieldTime:
		return freq != freqHourly && freq != freqCron
	case fieldWeekday:
		return freq == freqWeekly
	case fieldCron:
		return freq == freqCron
	}
	return true
}

// moveFocus moves the focus by d fields, wrapping around and skipping the
// fields that do not apply.
func (f *form) moveFocus(d int) {
	for i := f.focus + d; ; i += d {
		i = ((i % len(f.fields)) + len(f.fields)) % len(f.fields)
		if f.applies(i) {
			f.focus = i
			return
		}
	}
}

// schedule composes the schedule spec from the frequency and its fields.
func (f *form) schedule() string {
	switch f.text(fieldFrequency) {
	case freqDaily:
		return "daily " + f.text(fieldTime)
	case freqWeekdays:
		return "weekdays " + f.text(fieldTime)
	case freqWeekly:
		return "weekly " + f.text(fieldWeekday) + " " + f.text(fieldTime)
	case freqHourly:
		return "hourly"
	}
	return "cron " + f.text(fieldCron)
}

// number is the value of a number field; one that is not a whole number is
// refused, the field named.
func (f *form) number(name string) (int, error) {
	n, err := strconv.Atoi(f.text(name))
	if err != nil {
		return 0, errors.New(f.T("form.error.number", f.label(name), f.text(name)))
	}
	return n, nil
}

// value is the automation the form holds: at a creation its slug comes
// from the name and must be free, otherwise it keeps the original slug. A
// validation error is prefixed with the label of the field that caused it
// (locate).
func (f *form) value() (registry.Automation, error) {
	a := f.original
	a.Name, a.Agent, a.Model, a.Command = f.text(fieldName), f.text(fieldAgent), f.text(fieldModel), f.text(fieldCommand)
	a.Schedule = f.schedule()
	a.Timezone, a.Cwd = f.text(fieldTimezone), f.text(fieldFolder)
	var err error
	if a.GraceMinutes, err = f.number(fieldGrace); err != nil {
		return a, err
	}
	if a.TimeoutMinutes, err = f.number(fieldTimeout); err != nil {
		return a, err
	}
	a.Precheck, a.Prompt = f.text(fieldPrecheck), f.text(fieldPrompt)
	a.Caffeinate = f.text(fieldCaffeinate) == "true"
	// Only what the agent applies is kept: the model of pi and ante, the
	// command of command.
	if a.Agent == registry.AgentCommand {
		a.Model = ""
	} else {
		a.Command = ""
	}
	if f.creating {
		a.Slug = registry.Slugify(a.Name)
		switch {
		case a.Slug == "":
			return a, errors.New(f.T("form.error.noSlug", f.label(fieldName)))
		case slices.Contains(f.slugs, a.Slug):
			return a, errors.New(f.T("form.error.slugTaken", f.label(fieldName), a.Slug))
		}
	}
	if err := registry.Validate(a); err != nil {
		return a, f.locate(err)
	}
	return a, nil
}

// validationFields are the messages registry.Validate answers, by the field
// that causes them; the messages of an invalid schedule are left out, they
// name a field after the frequency chosen (locate).
var validationFields = []struct{ key, field string }{
	{"error.registry.slugInvalid", fieldName},
	{"error.registry.slugReserved", fieldName},
	{"error.registry.nameRequired", fieldName},
	{"error.registry.agentUnknown", fieldAgent},
	{"error.registry.commandRequired", fieldCommand},
	{"error.registry.timezoneUnknown", fieldTimezone},
	{"error.registry.graceNegative", fieldGrace},
	{"error.registry.timeoutMin", fieldTimeout},
	{"error.registry.promptRequired", fieldPrompt},
	{"error.registry.promptTripleQuote", fieldPrompt},
	{"error.registry.promptCarriageReturn", fieldPrompt},
	{"error.registry.relativePath", fieldFolder},
}

// scheduleMessages are the two messages of an invalid schedule.
var scheduleMessages = []string{"error.registry.scheduleInvalid", "error.registry.noOccurrence"}

// fieldError is a validation error prefixed with the label of the field that
// caused it; it still unwraps to the registry's error.
type fieldError struct {
	msg string
	err error
}

func (e fieldError) Error() string { return e.msg }

func (e fieldError) Unwrap() error { return e.err }

// locate prefixes err, a validation error, with the label of the field that
// caused it; the others are returned as is. The field is read from the
// message itself: registry builds its errors with the process default, which
// may differ from the form's language, so a message is recognised in either
// language (namesMessage).
func (f *form) locate(err error) error {
	at := func(field string) error {
		return fieldError{f.T("form.error.field", f.label(field), err), err}
	}
	scheduleField := fieldTime // the clock, the weekday and the cron spec are edited apart
	if f.text(fieldFrequency) == freqCron {
		scheduleField = fieldCron
	}
	for _, v := range validationFields {
		if namesMessage(err, v.key) {
			return at(v.field)
		}
	}
	for _, key := range scheduleMessages {
		if namesMessage(err, key) {
			return at(scheduleField)
		}
	}
	return err
}

// namesMessage reports whether err's text is the message of key in English
// or in French: every part of the message left around its fmt verbs is
// found in the error's text, in order.
func namesMessage(err error, key string) bool {
	text := err.Error()
	for _, lang := range i18n.Supported {
		if hasInOrder(text, literals(i18n.T(lang, key))) {
			return true
		}
	}
	return false
}

// literals are the parts of a message between its fmt verbs: what a
// formatted message keeps as is.
func literals(msg string) []string {
	var parts []string
	var b strings.Builder
	for i := 0; i < len(msg); i++ {
		if msg[i] != '%' {
			b.WriteByte(msg[i])
			continue
		}
		if i++; i < len(msg) && msg[i] == '%' {
			b.WriteByte('%')
			continue
		}
		// The verb's flags, width and precision, up to its letter.
		for i < len(msg) && !isLetter(msg[i]) {
			i++
		}
		parts = append(parts, b.String())
		b.Reset()
	}
	return append(parts, b.String())
}

// isLetter reports whether c is an ASCII letter.
func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

// hasInOrder reports whether every part of parts is found in text, each
// after the previous one.
func hasInOrder(text string, parts []string) bool {
	for _, part := range parts {
		if part == "" {
			continue // strings.Index(text, "") matches trivially
		}
		i := strings.Index(text, part)
		if i < 0 {
			return false
		}
		text = text[i+len(part):]
	}
	return true
}

// Update handles the messages of the form. The lister's answer feeds the
// help. A key goes to the help while it is open; otherwise ctrl+s answers
// with a submit when the value validates and keeps the error otherwise, esc
// answers with a cancel, ctrl+h opens the help and, with the agent pi,
// answers with the command that lists the models. Submit, cancel and the
// list come back as messages.
func (f *form) Update(msg tea.Msg) (*form, tea.Cmd) {
	switch msg := msg.(type) {
	case modelsMsg:
		// Whoever opened the help since, the answer is kept for the next one.
		f.helpModelsErr = msg.err != nil
		if f.helpModelsErr {
			f.helpModels = nil
		} else {
			f.helpModels = modelIDs(msg.lines)
		}
	case tea.KeyMsg:
		if f.help {
			return f.helpKey(msg)
		}
		return f.key(msg)
	}
	return f, nil
}

// helpOpen reports whether the help panel is open.
func (f *form) helpOpen() bool { return f.help }

// openHelp shows the help of the focused field, from its top. With the agent
// pi and a lister, the models are asked for until a listing succeeds: the
// command yields its answer, which the next openings show without asking. A
// failure is asked again at the next opening, which waits for the list.
func (f *form) openHelp() tea.Cmd {
	f.help = true
	f.helpView.GotoTop()
	if f.text(fieldAgent) != registry.AgentPi || f.lister == nil || f.helpModels != nil {
		return nil
	}
	f.helpModelsErr = false
	lister := f.lister
	return func() tea.Msg { lines, err := lister(); return modelsMsg{lines: lines, err: err} }
}

// helpKey handles a key while the help is open: ctrl+h and esc close it,
// the focus where it was; the rest goes to the help's viewport, which
// scrolls with the arrows and the pages and swallows the other keys.
func (f *form) helpKey(msg tea.KeyMsg) (*form, tea.Cmd) {
	if bkey.Matches(msg, keys.Help) || bkey.Matches(msg, keys.Back) {
		f.help = false
		return f, nil
	}
	vp, cmd := f.helpView.Update(msg)
	f.helpView = vp
	return f, cmd
}

// key handles a key of the fields, the help closed.
func (f *form) key(key tea.KeyMsg) (*form, tea.Cmd) {
	switch {
	case bkey.Matches(key, keys.Save):
		a, err := f.value()
		f.err = ""
		if err != nil {
			f.err = err.Error()
			return f, nil
		}
		return f, func() tea.Msg { return formSubmitMsg{a: a} }
	case bkey.Matches(key, keys.Back):
		return f, func() tea.Msg { return formCancelMsg{} }
	case bkey.Matches(key, keys.Help):
		return f, f.openHelp()
	case key.Type == tea.KeyShiftTab:
		f.moveFocus(-1)
	case key.Type == tea.KeyTab:
		f.moveFocus(1)
	case key.Type == tea.KeyUp:
		if !f.fields[f.focus].vertical(-1) {
			f.moveFocus(-1)
		}
	case key.Type == tea.KeyDown:
		if !f.fields[f.focus].vertical(1) {
			f.moveFocus(1)
		}
	case key.Type == tea.KeyEnter && f.fields[f.focus].kind == kindPrompt:
		f.fields[f.focus].insert("\n")
		f.err = ""
	case key.Type == tea.KeyEnter:
		f.moveFocus(1)
	default:
		f.edit(key)
	}
	return f, nil
}

// edit applies a key to the focused field; typing clears the last error.
func (f *form) edit(msg tea.KeyMsg) {
	fl := &f.fields[f.focus]
	f.err = ""
	if fl.kind == kindChoice {
		fl.choose(msg)
		return
	}
	switch msg.Type {
	case tea.KeyRunes:
		typed := string(msg.Runes)
		if fl.kind == kindNumber {
			typed = strings.Map(func(r rune) rune {
				if unicode.IsDigit(r) {
					return r
				}
				return -1
			}, typed)
		}
		fl.insert(typed)
	case tea.KeySpace:
		if fl.kind != kindNumber {
			fl.insert(" ")
		}
	case tea.KeyBackspace:
		fl.backspace()
	case tea.KeyDelete:
		fl.delete()
	case tea.KeyLeft:
		fl.horizontal(-1)
	case tea.KeyRight:
		fl.horizontal(1)
	case tea.KeyHome, tea.KeyCtrlA:
		fl.lineEdge(true)
	case tea.KeyEnd, tea.KeyCtrlE:
		fl.lineEdge(false)
	}
}

// choose handles a key on a choice field: ← takes the option before, →
// and space the one after, a letter the next option shown with it, the
// letter and the option's text compared without case (the English weekday
// labels are capitalised).
func (fl *formField) choose(msg tea.KeyMsg) {
	n := len(fl.options)
	var d int
	switch msg.Type {
	case tea.KeyLeft:
		d = -1
	case tea.KeyRight, tea.KeySpace:
		d = 1
	case tea.KeyRunes:
		initial := strings.ToLower(string(msg.Runes))
		for k := 1; k <= n; k++ {
			if strings.HasPrefix(strings.ToLower(fl.options[(fl.choice()+k)%n].label()), initial) {
				fl.value = fl.options[(fl.choice()+k)%n].value
				return
			}
		}
		return
	default:
		return
	}
	fl.value = fl.options[((fl.choice()+d)%n+n)%n].value
}

// View renders the form: with the help open, its panel; otherwise the
// title, the fields with the focused one's label in colour and the ones
// that do not apply dimmed, then the error of the last submit. When the
// fields are taller than the room left by the footer, a window of them is
// shown, scrolled so that the focused field — the cursor line of the prompt
// — stays in view.
func (f *form) View() string {
	if f.help {
		return f.viewHelp()
	}
	return f.viewFields(max(f.height-formFooterLines, 1))
}

// expandTabs replaces the tabs of a rendered field line with spaces up to
// the next tab stop of tabWidth columns, counting from the column start.
// The terminal would expand them beyond the width Bubble Tea measured, wrap
// the line and shift every line under it; spaces measure the same everywhere.
// ANSI sequences are copied through without counting as columns.
func expandTabs(s string, start int) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	const tabWidth = 8
	var b strings.Builder
	col := start
	for i := 0; i < len(s); {
		if s[i] == '\x1b' {
			j := i + 1
			if j < len(s) && s[j] == '[' {
				j++
				for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
					j++
				}
				if j < len(s) {
					j++
				}
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		if s[i] == '\t' {
			n := tabWidth - col%tabWidth
			b.WriteString(strings.Repeat(" ", n))
			col += n
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteString(s[i : i+size])
		col += lipgloss.Width(string(r))
		i += size
	}
	return b.String()
}

// viewFields renders the form's fields inside the given number of lines:
// the whole form when it fits, else a window that follows the focus.
func (f *form) viewFields(avail int) string {
	title := f.T("form.title.edit", f.original.Name)
	if f.creating {
		title = f.T("form.title.new")
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render(rule(title, max(f.width-2, 20))) + "\n")
	labelWidth := 0
	for _, fl := range f.fields {
		labelWidth = max(labelWidth, lipgloss.Width(f.label(fl.name)))
	}
	labelWidth += 2
	first := make([]int, len(f.fields))
	last := make([]int, len(f.fields))
	line := 1
	for i, fl := range f.fields {
		style := lipgloss.NewStyle()
		switch {
		case !f.applies(i):
			style = subtleStyle
		case i == f.focus:
			style = selectedStyle
		}
		first[i] = line
		for j, text := range fl.lines() {
			prefix := strings.Repeat(" ", labelWidth)
			if j == 0 {
				prefix = style.Render(cell(f.label(fl.name), labelWidth))
			}
			b.WriteString(prefix + expandTabs(text, labelWidth) + "\n")
			line++
		}
		last[i] = line - 1
	}
	errLine := -1
	if f.err != "" {
		b.WriteString("\n" + alertStyle.Render("✗ "+f.err) + "\n")
		errLine = line + 1
		line += 2
	}
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	// The focused field stays in view: whole when it fits, else around the
	// prompt's cursor line; the error of the last submit is kept at the end.
	follow := last[f.focus]
	own := last[f.focus] - first[f.focus] + 1
	if f.fields[f.focus].kind == kindPrompt && own > avail {
		cl, _ := f.fields[f.focus].position()
		follow = first[f.focus] + cl
	}
	if own > avail {
		if follow < f.top {
			f.top = follow
		}
		if follow >= f.top+avail {
			f.top = follow - avail + 1
		}
	} else {
		if first[f.focus] < f.top {
			f.top = first[f.focus]
		}
		if last[f.focus] >= f.top+avail {
			f.top = last[f.focus] - avail + 1
		}
	}
	if first[f.focus] == 1 && last[f.focus] < avail {
		// The first field carries the title in view when both fit.
		f.top = 0
	}
	if errLine >= 0 && avail > 0 {
		if errLine >= f.top+avail {
			f.top = errLine - avail + 1
		}
		if errLine < f.top {
			f.top = errLine
		}
	}
	f.top = max(min(f.top, max(len(lines)-avail, 0)), 0)
	end := min(f.top+avail, len(lines))
	return strings.Join(lines[f.top:end], "\n")
}

// viewHelp is the help panel: its title names the focused field, its text
// follows in a viewport of the lines left once the title and the model's
// footer are rendered, wrapped at the width and cut there.
func (f *form) viewHelp() string {
	f.helpView.Width = max(f.width, 1)
	f.helpView.Height = max(f.height-1-formFooterLines, 1)
	f.helpView.SetContent(lipgloss.NewStyle().Width(f.helpView.Width).Render(f.helpContent(f.helpModels)))
	return titleStyle.Render(rule(f.T("form.title.help", f.focusLabel()), max(f.width-2, 20))) + "\n" + f.helpView.View()
}

// helpOrder is the names of the fields as the help shows them: the focused
// one first, then the others in form order.
func (f *form) helpOrder() []string {
	order := []string{f.focusName()}
	for i := range f.fields {
		if i != f.focus {
			order = append(order, f.fields[i].name)
		}
	}
	return order
}

// helpContent is the text of the help: the focused field's paragraph, then
// the others in form order, a blank line between them. models is what the
// lister answered; what the model paragraph says of them follows it.
func (f *form) helpContent(models []string) string {
	var b strings.Builder
	for _, name := range f.helpOrder() {
		b.WriteString(titleStyle.Render(f.label(name)) + "\n" + f.helpText(name) + "\n")
		if name == fieldModel {
			if list := f.modelSection(models); list != "" {
				b.WriteString("\n" + list + "\n")
			}
		}
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}
