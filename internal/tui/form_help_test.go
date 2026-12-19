package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

// openHelp focuses the field of name, then opens the help; it returns the
// command ctrl+h answered.
func openHelp(t *testing.T, f *form, name string) tea.Cmd {
	t.Helper()
	for tabs := 0; f.focusName() != name; tabs++ {
		if tabs > len(f.fields) {
			t.Fatalf("tab never reaches %q", name)
		}
		f.Update(key(tea.KeyTab))
	}
	fm, cmd := f.Update(key(tea.KeyCtrlH))
	if fm != f {
		t.Fatalf("ctrl+h replaced the form")
	}
	return cmd
}

// ctrl+h opens the help on the focused field: its paragraph comes first,
// then the others in form order.
func TestForm_helpOpensOnTheFocusedField(t *testing.T) {
	f := newForm(registry.Automation{Name: "backup", Agent: "pi"}, true, nil, i18n.English)
	f.width, f.height = 120, 40
	if cmd := openHelp(t, f, fieldModel); cmd != nil {
		t.Error("ctrl+h without a lister must run nothing")
	}
	if !f.helpOpen() {
		t.Fatal("ctrl+h must open the help")
	}
	v := Strip(f.View())
	if lines := strings.Split(v, "\n"); !strings.HasPrefix(lines[0], "Help — model") || strings.TrimSpace(lines[1]) != "model" {
		t.Errorf("the title must name the focused field and its paragraph come first:\n%s", v)
	}
	c := Strip(f.helpContent(f.helpModels))
	j, k := strings.Index(c, "\nname\n"), strings.Index(c, "\nagent\n")
	if !strings.HasPrefix(c, "model\n") || j < 0 || k < 0 || j > k {
		t.Errorf("paragraphs must follow the focus then the form order (name %d, agent %d):\n%s", j, k, c)
	}
	// ctrl+h again closes the help, the focus unchanged.
	f.Update(key(tea.KeyCtrlH))
	if f.helpOpen() || f.focusName() != fieldModel {
		t.Errorf("ctrl+h must close the help, focus %s", f.focusName())
	}
}

// While the help is open, esc closes it and does not leave the form; once
// it is closed, esc cancels again. The other keys are swallowed: no
// submit, no focus move, nothing typed.
func TestForm_helpEscapeClosesHelpNotTheForm(t *testing.T) {
	f := newForm(registry.Automation{Name: "backup"}, true, nil, i18n.English)
	openHelp(t, f, fieldName)
	if _, cmd := f.Update(key(tea.KeyEscape)); cmd != nil {
		t.Errorf("escape with help open must not emit a cancel command")
	}
	if f.helpOpen() {
		t.Error("escape must close the help")
	}
	if _, cmd := f.Update(key(tea.KeyEscape)); cmd == nil {
		t.Error("escape with help closed must cancel")
	}
}

func TestForm_helpSwallowsTheKeysOfTheForm(t *testing.T) {
	f := newForm(registry.Automation{Name: "backup"}, true, nil, i18n.English)
	setField(t, f, fieldName, "backup") // the creation form starts empty
	openHelp(t, f, fieldName)
	for _, msg := range []tea.Msg{press('x'), key(tea.KeyTab), key(tea.KeyShiftTab), key(tea.KeyEnter), key(tea.KeyBackspace), key(tea.KeyCtrlS)} {
		if _, cmd := f.Update(msg); cmd != nil {
			t.Errorf("%v with the help open must answer nothing", msg)
		}
	}
	if f.focusName() != fieldName || f.field(fieldName).value != "backup" {
		t.Errorf("the form changed under the help: focus %s, name %q", f.focusName(), f.field(fieldName).value)
	}
	// Rendered like the program does after each key, the help scrolls with
	// ↑↓ and page by page, from its top.
	f.View()
	if f.helpView.YOffset != 0 {
		t.Fatalf("the help does not open at its top (offset %d)", f.helpView.YOffset)
	}
	f.Update(key(tea.KeyDown))
	if f.helpView.YOffset != 1 {
		t.Errorf("↓ must scroll one line (offset %d)", f.helpView.YOffset)
	}
	f.Update(key(tea.KeyUp))
	if f.helpView.YOffset != 0 {
		t.Errorf("↑ must scroll back one line (offset %d)", f.helpView.YOffset)
	}
	f.Update(key(tea.KeyPgDown))
	if f.helpView.YOffset == 0 {
		t.Errorf("pgdown must scroll one page (offset %d)", f.helpView.YOffset)
	}
	f.Update(key(tea.KeyPgUp))
	if f.helpView.YOffset != 0 {
		t.Errorf("pgup must scroll back one page (offset %d)", f.helpView.YOffset)
	}
}

// The models are listed under the model paragraph for pi only: the lines
// of `pi --list-models` (provider, model) become provider/model.
func TestForm_helpListsPiModelsOnlyForPi(t *testing.T) {
	f := newForm(registry.Automation{Name: "a", Agent: "pi", Model: "zai/glm-5.3-flash"}, true, nil, i18n.English)
	openHelp(t, f, fieldModel)
	f.Update(modelsMsg{lines: []string{"provider  model  context", "zai  glm-5.3-flash  1M", "google  gemini-2.5-pro  1.0M"}})
	if v := Strip(f.View()); !strings.Contains(v, "zai/glm-5.3-flash") || !strings.Contains(v, "google/gemini-2.5-pro") || strings.Contains(v, "zai  glm-5.3-flash") {
		t.Errorf("models not listed:\n%s", v)
	}
	for _, agent := range []string{registry.AgentAnte, registry.AgentCommand} {
		g := newForm(registry.Automation{Name: "a"}, true, nil, i18n.English) // the creation defaults: agent pi
		setField(t, g, fieldAgent, agent)                                     // the model field does not apply to command: the help opens where the focus is
		openHelp(t, g, fieldName)
		g.Update(modelsMsg{lines: []string{"zai  glm-5.3-flash"}})
		v := Strip(g.View())
		if strings.Contains(v, "glm-5.3-flash") || strings.Contains(v, "pi --list-models") || strings.Contains(v, "pi's models on this machine") {
			t.Errorf("%s: must not list pi models:\n%s", agent, v)
		}
		if want := (agent == registry.AgentAnte); strings.Contains(v, "see ante's catalogue") != want {
			t.Errorf("%s: the ante catalogue is mentioned %v:\n%s", agent, !want, v)
		}
	}
}

// Without a lister, or while the last listing failed, the model paragraph
// says the list is unavailable; with a lister, it says the list is coming
// and ctrl+h runs the lister. A failure is not kept: the next opening asks
// again; a success is.
func TestForm_helpFallsBackWhenTheListFails(t *testing.T) {
	f := newForm(registry.Automation{Name: "a", Agent: "pi"}, true, nil, i18n.English)
	openHelp(t, f, fieldModel)
	if v := Strip(f.View()); !strings.Contains(v, "list unavailable: pi --list-models") || strings.Contains(v, "listing the models…") {
		t.Errorf("missing fallback:\n%s", v)
	}
	calls := 0
	g := newForm(registry.Automation{Name: "a", Agent: "pi"}, true, nil, i18n.English)
	g.lister = func() ([]string, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("pi absent")
		}
		return piListModelsLines(), nil
	}
	cmd := openHelp(t, g, fieldModel)
	if cmd == nil {
		t.Fatal("ctrl+h with agent pi must run the lister")
	}
	if v := Strip(g.View()); !strings.Contains(v, "listing the models…") {
		t.Errorf("the list is not announced as coming:\n%s", v)
	}
	g.Update(cmd())
	if calls != 1 {
		t.Errorf("the lister ran %d times, want 1", calls)
	}
	if v := Strip(g.View()); !strings.Contains(v, "list unavailable: pi --list-models") || strings.Contains(v, "listing the models…") {
		t.Errorf("a failed lister must fall back:\n%s", v)
	}
	// The failure is not kept: the next opening asks again and waits.
	g.Update(key(tea.KeyCtrlH))
	cmd = openHelp(t, g, fieldModel)
	if cmd == nil {
		t.Fatal("a failed listing must be asked again at the next opening")
	}
	if v := Strip(g.View()); !strings.Contains(v, "listing the models…") || strings.Contains(v, "list unavailable") {
		t.Errorf("the help must wait for the list again:\n%s", v)
	}
	g.Update(cmd())
	if calls != 2 || !strings.Contains(Strip(g.View()), "zai/glm-5.4") {
		t.Errorf("the second listing must show the models (calls %d):\n%s", calls, Strip(g.View()))
	}
	// The success is kept: the lister does not run again.
	g.Update(key(tea.KeyCtrlH))
	if cmd := openHelp(t, g, fieldModel); cmd != nil || calls != 2 {
		t.Errorf("the lister must not run again once it answered (cmd %v, calls %d)", cmd, calls)
	}
	if !strings.Contains(Strip(g.View()), "zai/glm-5.4") {
		t.Errorf("the list is lost on reopening:\n%s", Strip(g.View()))
	}
}

// Whatever the terminal's size, the open help stays inside it, the
// paragraphs wrapped at the width, the rest of the text scrolled away.
func TestForm_helpFitsTheTerminal(t *testing.T) {
	f := newForm(registry.Automation{Name: "a", Agent: "pi"}, true, nil, i18n.English)
	openHelp(t, f, fieldName) // the prompt, the last field, closes the text
	f.Update(modelsMsg{lines: piListModelsLines()})
	for _, size := range [][2]int{{120, 40}, {62, 20}, {80, 10}, {40, 6}} {
		f.width, f.height = size[0], size[1]
		v := f.View()
		if n := RenderedLines(v); n > size[1] {
			t.Errorf("%dx%d: %d lines", size[0], size[1], n)
		}
		for i, line := range strings.Split(v, "\n") {
			if w := lipgloss.Width(line); w > size[0] {
				t.Errorf("%dx%d: line %d is %d columns wide: %q", size[0], size[1], i, w, Strip(line))
			}
		}
		if lines := strings.Split(Strip(v), "\n"); !strings.HasPrefix(lines[0], "Help — name") || strings.TrimSpace(lines[1]) != "name" {
			t.Errorf("%dx%d: the help does not show from its top:\n%s", size[0], size[1], Strip(v))
		}
	}
	// The whole text is reachable by scrolling: the last paragraph, the
	// prompt's, ends the content.
	f.width, f.height = 62, 20
	f.View()
	f.helpView.GotoBottom()
	if v := Strip(f.View()); !strings.Contains(v, "prompt") || !strings.Contains(v, "🟢") {
		t.Errorf("the bottom of the help lacks the prompt paragraph:\n%s", v)
	}
}

// piListModelsLines is what `pi --list-models` prints, header included: a
// listing of pi's models.
func piListModelsLines() []string {
	return []string{
		"provider  model                               context  max-out  thinking  images",
		"deepseek  deepseek-flash                      1M       384K     yes       yes   ",
		"google    deep-research-max-preview-04-2026   1.0M     65.5K    yes       yes   ",
		"groq      openai/gpt-oss-120b                 131.1K   65.5K    yes       no    ",
		"zai       glm-5.4                             1M       131.1K   yes       yes   ",
	}
}

// The lines of `pi --list-models` become the models' ids: provider and
// model joined by a slash, the header and the blank lines left out. They
// are listed one provider a line.
func TestModelIDs_fromTheListOfPi(t *testing.T) {
	ids := modelIDs(append(piListModelsLines(), "", "  "))
	want := []string{"deepseek/deepseek-flash", "google/deep-research-max-preview-04-2026", "groq/openai/gpt-oss-120b", "zai/glm-5.4"}
	if strings.Join(ids, "\n") != strings.Join(want, "\n") {
		t.Errorf("modelIDs = %q, want %q", ids, want)
	}
	if got := modelIDs(nil); got == nil || len(got) != 0 {
		t.Errorf("no line is an empty list, not nil: %q", got)
	}
	if got := modelLines(ids); got != "deepseek/deepseek-flash\ngoogle/deep-research-max-preview-04-2026\ngroq/openai/gpt-oss-120b\nzai/glm-5.4" {
		t.Errorf("one provider a line: %q", got)
	}
	if got := modelLines([]string{"zai/glm-5.4", "zai/glm-5.3-flash", "google/gemini-2.5-pro", "zai/glm-5.3"}); got != "zai/glm-5.4  zai/glm-5.3-flash\ngoogle/gemini-2.5-pro\nzai/glm-5.3" {
		t.Errorf("providers in the order of the list: %q", got)
	}
}

// Every field has its label and its paragraph in the catalogue, titled
// with the label, and each paragraph says what the field takes and shows
// an example.
func TestForm_everyFieldHasItsLabelAndHelp(t *testing.T) {
	f := newForm(registry.Automation{}, true, nil, i18n.English)
	for _, fl := range f.fields {
		switch label, text := f.label(fl.name), f.helpText(fl.name); {
		case label == "form.label."+fl.name:
			t.Errorf("no label for %q", fl.name)
		case text == "form.help."+fl.name:
			t.Errorf("no help for %q", fl.name)
		case !strings.Contains(text, "Example:"):
			t.Errorf("the help of %q shows no example:\n%s", fl.name, text)
		}
	}
	if text := f.helpText(fieldPrompt); !strings.Contains(text, "verdict") || !strings.Contains(text, "🟢") {
		t.Error("the prompt paragraph must tell that the report's first line is the verdict")
	}
	// The precheck's cap is a default the file may change: both paragraphs
	// that state it say so and name the key.
	for _, name := range []string{fieldTimeout, fieldPrecheck} {
		if text := f.helpText(name); !strings.Contains(text, "60 s by default") || !strings.Contains(text, "precheck_timeout_seconds") {
			t.Errorf("the help of %q must say the precheck's cap is a default, adjustable in the file:\n%s", name, text)
		}
	}
}

// The form's footer announces the help; while it is open, the footer says
// how to come back.
func TestForm_footerAnnouncesHelp(t *testing.T) {
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.openForm(registry.Automation{Name: "a"}, true)
	if v := Strip(m.footer()); !strings.Contains(v, "ctrl+h help") {
		t.Errorf("footer: %q", v)
	}
	m.Update(key(tea.KeyCtrlH))
	if v := Strip(m.footer()); v != "\n↑↓ scroll · ctrl+h or esc back to the form" {
		t.Errorf("footer with the help open: %q", v)
	}
	if v := Strip(m.View()); !strings.Contains(v, "Help — name") || strings.Contains(v, "ctrl+s save") {
		t.Errorf("the form view must show the help and its footer:\n%s", v)
	}
}

// At 62 columns the form's hints take two lines, like the list's: "ctrl+h
// help" and "esc back" are both shown, and the view still fits the
// terminal, the help closed as well as open.
func TestForm_footerKeepsEveryKeyAt62Columns(t *testing.T) {
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.act = &fakeActions{}
	m.Update(tea.WindowSizeMsg{Width: 62, Height: 20})
	m.Update(press('n'))
	v := m.View()
	if s := Strip(v); !strings.Contains(s, "ctrl+h help") || !strings.Contains(s, "esc back") || strings.Contains(s, "…") {
		t.Errorf("the form's footer loses a key at 62 columns:\n%s", s)
	}
	if n := RenderedLines(v); n > 20 {
		t.Errorf("%d lines rendered at 62x20 with the help closed", n)
	}
	m.Update(key(tea.KeyCtrlH))
	v = m.View()
	if s := Strip(v); !strings.Contains(s, "Help — name") || !strings.Contains(s, "ctrl+h or esc back to the form") {
		t.Errorf("the help and its footer at 62x20:\n%s", s)
	}
	if n := RenderedLines(v); n > 20 {
		t.Errorf("%d lines rendered at 62x20 with the help open", n)
	}
}

// A failed listing is not kept: the next opening of the help asks the
// lister again, and shows the models when it answers.
func TestModel_helpRetriesTheListerAfterAFailure(t *testing.T) {
	calls := 0
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.act = &fakeActions{}
	m.listModels = func() ([]string, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("pi absent")
		}
		return piListModelsLines(), nil
	}
	m.Update(press('n'))
	m.Update(key(tea.KeyTab)) // the help opens on the model field
	m.Update(key(tea.KeyTab))
	_, cmd := m.Update(key(tea.KeyCtrlH))
	m.Update(cmd())
	if v := Strip(m.View()); !strings.Contains(v, "list unavailable: pi --list-models") {
		t.Errorf("the failed listing must fall back:\n%s", v)
	}
	m.Update(key(tea.KeyCtrlH)) // closes the help
	_, cmd = m.Update(key(tea.KeyCtrlH))
	if cmd == nil {
		t.Fatal("the second opening must ask the lister again")
	}
	m.Update(cmd())
	if calls != 2 || !strings.Contains(Strip(m.View()), "zai/glm-5.4") {
		t.Errorf("the second opening must show the models (calls %d):\n%s", calls, Strip(m.View()))
	}
}

// The lister of production follows the context Run cancels when the
// interface ends: with one already cancelled it answers an error at once,
// neither starting pi nor waiting for the timeout.
func TestPiModelsLister_followsTheContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	if lines, err := newPiModelsLister(ctx)(); err == nil || lines != nil {
		t.Errorf("a cancelled context must fail the listing: %q, %v", lines, err)
	}
	if d := time.Since(started); d > time.Second {
		t.Errorf("the cancelled listing took %s, want an answer at once", d)
	}
}

// The cache of the production lister keeps a successful listing for the
// rest of the process and answers it again; a failure is not kept, the
// next call runs the listing again.
func TestCachedOnSuccess_keepsASuccessAndRetriesAFailure(t *testing.T) {
	calls := 0
	list := cachedOnSuccess(func() ([]string, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("pi absent")
		}
		return []string{"zai  glm-5.3-flash"}, nil
	})
	if lines, err := list(); err == nil || lines != nil || calls != 1 {
		t.Errorf("the first call must report the failure: %q, %v, calls %d", lines, err, calls)
	}
	if lines, err := list(); err != nil || len(lines) != 1 || calls != 2 {
		t.Errorf("the second call must run the listing again: %q, %v, calls %d", lines, err, calls)
	}
	if lines, err := list(); err != nil || len(lines) != 1 || calls != 2 {
		t.Errorf("a success is answered again without a new listing: %q, %v, calls %d", lines, err, calls)
	}
}

// Opening the help with the agent pi runs the lister as a command, whose
// message fills the list; esc then closes the help, not the form, and the
// lister is not run again.
func TestModel_helpRunsTheListerOnce(t *testing.T) {
	calls := 0
	m := newModelWith(nil, none(), tickFresh(), false, i18n.English)
	m.act = &fakeActions{}
	m.listModels = func() ([]string, error) { calls++; return piListModelsLines(), nil }
	m.Update(press('n'))
	_, cmd := m.Update(key(tea.KeyCtrlH))
	if cmd == nil || calls != 0 {
		t.Fatalf("ctrl+h must answer with a command, which runs the lister later (cmd %v, calls %d)", cmd, calls)
	}
	if v := Strip(m.View()); !strings.Contains(v, "listing the models…") || RenderedLines(m.View()) > m.height {
		t.Errorf("the help waits for the list:\n%s", Strip(m.View()))
	}
	m.Update(cmd())
	if calls != 1 || m.mode != modeForm || !m.form.helpOpen() {
		t.Errorf("after the list: calls %d, mode %v, help %v", calls, m.mode, m.form.helpOpen())
	}
	if v := Strip(m.View()); !strings.Contains(v, "zai/glm-5.4") || strings.Contains(v, "listing the models…") {
		t.Errorf("the models are not in the help:\n%s", v)
	}
	m.Update(key(tea.KeyEscape))
	if m.mode != modeForm || m.form.helpOpen() || m.status != "" {
		t.Errorf("esc must close the help only: mode %v, help %v, status %q", m.mode, m.form.helpOpen(), m.status)
	}
	m.Update(key(tea.KeyCtrlH))
	if calls != 1 {
		t.Errorf("the lister ran %d times, want 1", calls)
	}
	if v := Strip(m.View()); !strings.Contains(v, "zai/glm-5.4") {
		t.Errorf("the list is lost on reopening:\n%s", v)
	}
	// With the model's footer, the whole view stays inside the terminal.
	for _, size := range [][2]int{{120, 40}, {62, 20}, {80, 10}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		v := m.View()
		if n := RenderedLines(v); n > size[1] {
			t.Errorf("%dx%d: %d lines", size[0], size[1], n)
		}
		for i, line := range strings.Split(v, "\n") {
			if w := lipgloss.Width(line); w > size[0] {
				t.Errorf("%dx%d: line %d is %d columns wide", size[0], size[1], i, w)
			}
		}
		if !strings.Contains(Strip(v), "ctrl+h or esc back to the form") {
			t.Errorf("%dx%d: the footer of the help is cut:\n%s", size[0], size[1], Strip(v))
		}
	}
	// Without a lister, nothing runs and the help says so.
	m.closeForm()
	m.listModels = nil
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m.Update(press('n'))
	m.Update(key(tea.KeyTab)) // the help opens on the model field
	m.Update(key(tea.KeyTab))
	if _, cmd := m.Update(key(tea.KeyCtrlH)); cmd != nil {
		t.Error("no lister, no command")
	}
	if v := Strip(m.View()); !strings.Contains(v, "list unavailable: pi --list-models") {
		t.Errorf("missing fallback:\n%s", v)
	}
}
