package tui

import (
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/help"
	bkey "github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// runDoneMsg ends a RunNow: meta is the finished run, zero when it was
// refused before a run was claimed, and err says why it was refused or why
// its files could not be written.
type runDoneMsg struct {
	meta state.RunMeta
	err  error
}

// actionErrMsg carries the failure of an action the model ran itself.
type actionErrMsg struct{ err error }

// viewMode is the screen shown.
type viewMode int

const (
	modeList    viewMode = iota // the two panes
	modeHistory                 // the selected automation's runs
	modeReport                  // one run's report, full width
	modeForm                    // create or edit an automation
	modeConfirm                 // ask before deleting one
	modeAgenda                  // one week of runs and slots, day by day
	modeGraph                   // the last fourteen days of successes and failures
)

// tickStaleAfter is the age of tick.state past which the clock looks
// stopped: launchd runs a tick every minute.
const tickStaleAfter = 3 * time.Minute

// reloadEvery is how often the interface re-reads the registry, the state
// files and the clock while it is open: launchd ticks every minute, so a
// reload a minute keeps the banner from crying wolf and the next and last
// slots from going stale overnight.
const reloadEvery = time.Minute

// Size of the model before the first WindowSizeMsg.
const (
	defaultWidth  = 120
	defaultHeight = 40
)

// TickInfo is what the model keeps of tick.state: the daemon's last pass
// and the error reading it (nil when read, fs.ErrNotExist when missing).
type TickInfo struct {
	LastTickAt time.Time
	Err        error
}

// reloadMsg is the periodic re-read of what the views show; the time is when
// tea.Tick fired.
type reloadMsg time.Time

// reloadTick schedules the next reload.
func reloadTick() tea.Cmd {
	return tea.Tick(reloadEvery, func(t time.Time) tea.Msg { return reloadMsg(t) })
}

// model is the bubbletea model: what it holds is what the views show.
type model struct {
	act            Actions
	listModels     ModelsLister
	now            func() time.Time
	loc            *time.Location // the timezone the agenda and the graph render in; the machine's unless pinned
	clockInstalled bool
	lang           i18n.Language   // the language of every message shown; English when zero
	ctx            context.Context // of a RunNow and of the listing of the models; Run cancels it when the program ends

	items         []registry.Automation
	latest        map[string]state.RunMeta // by slug; absent when the slug never ran
	verdicts      map[string]string        // by slug; the verdict of the latest run's report, for the colour of its row; "" without a readable one
	next          map[string]time.Time     // by slug; zero without a state file
	tick          TickInfo
	warnings      []error // state files the last reload could not read
	rangeWarnings []error // range reads that failed, replaced at each range read

	cursor int // the selected row of items
	mode   viewMode

	runs        []state.RunMeta // the history of the selected automation
	hcursor     int             // the selected run of runs
	historyFrom viewMode        // the view escape returns to from the history

	runVerdicts map[string]string // by run ID; the verdict of each run of runs, for the colour of its glyph in the history

	report     viewport.Model
	reportHead string   // the title line of the report view
	reportText string   // the report as read, unwrapped
	reportFrom viewMode // the view escape returns to from the report

	detail         viewport.Model // the latest run's report, under the detail lines; the list view measures its height
	detailText     string         // that report as read, unwrapped, or why there is none; "" without a run
	detailIsReport bool           // detailText is the run's report, not the reason it has none
	focusDetail    bool           // ↑↓ scroll the detail report instead of moving in the list

	form        *form    // the create or edit screen; nil outside modeForm
	formFrom    viewMode // the view escape returns to from the form
	confirmSlug string   // the automation modeConfirm asks to delete; " outside it
	confirmFrom viewMode // the view escape and the confirmation return to

	// Range state of the two activity views: the selected day of the week
	// shown by the agenda, the Monday the week starts on, the last day of
	// the graph's fourteen, and the runs and verdicts read for that range.
	dayCursor        int                        // the selected day of weekStart's week, 0 = Monday
	weekStart        time.Time                  // the agenda's Monday, at midnight in loc
	graphEnd         time.Time                  // the graph's last day, at midnight in loc
	agendaPanelFocus bool                       // the agenda's entry list has focus instead of the grid
	agendaSel        int                        // the selected entry of the agenda's detail panel
	rangeRuns        map[string][]state.RunMeta // by slug; the runs of the range, newest first
	rangeVerdicts    map[string]string          // by slug/run ID; the verdict of each run of the range

	status  string // the line under the screen: the outcome of the last action
	running string // the slug of the run in flight; "" when none

	runWG sync.WaitGroup // the run in flight, if any; Run waits once the program has ended

	width, height int
	help          help.Model
}

// newModel builds the model over act, its runs following ctx, in lang, and
// loads everything it shows: the help of the form lists pi's models, read
// once a process once a listing succeeded.
func newModel(act Actions, ctx context.Context, now func() time.Time, clockInstalled bool, lang i18n.Language) *model {
	m := newModelWith(nil, state.RunMeta{}, TickInfo{}, clockInstalled, lang)
	m.act, m.ctx, m.now = act, ctx, now
	m.listModels = newPiModelsLister(ctx)
	m.reload()
	return m
}

// newModelWith builds a model over data already loaded, so that nothing
// touches the disk: the tests use it and set act afterwards. latest is the
// latest run of one slug, filed under its Slug; the zero value means none.
// The first row is selected. The messages are shown in lang.
func newModelWith(items []registry.Automation, latest state.RunMeta, tick TickInfo, clockInstalled bool, lang i18n.Language) *model {
	m := &model{
		now:            time.Now,
		loc:            time.Local,
		clockInstalled: clockInstalled,
		lang:           lang,
		ctx:            context.Background(),
		items:          items,
		latest:         map[string]state.RunMeta{},
		verdicts:       map[string]string{},
		next:           map[string]time.Time{},
		rangeRuns:      map[string][]state.RunMeta{},
		rangeVerdicts:  map[string]string{},
		tick:           tick,
		width:          defaultWidth,
		height:         defaultHeight,
		report:         viewport.New(defaultWidth-2, defaultHeight-3),
		detail:         viewport.New(defaultWidth, defaultHeight),
		help:           help.New(),
	}
	m.help.ShortSeparator = " · "
	if latest.Slug != "" {
		m.latest[latest.Slug] = latest
	}
	m.resize()
	return m
}

// T is the message of key in the model's language, formatted with args.
func (m *model) T(key string, args ...any) string { return i18n.T(m.lang, key, args...) }

// reload refreshes everything the views show, after every action: the
// automations, their latest run, its verdict and their next slot, and the
// daemon's tick. The registry's error reaches the user through
// Actions.Warning; a state file that cannot be read becomes a warning line.
func (m *model) reload() {
	items, _ := m.act.Items()
	m.items = items
	if m.cursor >= len(m.items) {
		m.cursor = max(len(m.items)-1, 0)
	}
	latest, next := map[string]state.RunMeta{}, map[string]time.Time{}
	verdicts := map[string]string{}
	var warnings []error
	for _, a := range m.items {
		runs, err := m.act.Runs(a.Slug)
		if err != nil {
			warnings = append(warnings, err)
		} else if len(runs) > 0 {
			latest[a.Slug] = runs[0]
			verdicts[a.Slug] = m.reportVerdict(a.Slug, runs[0])
		}
		at, err := m.act.NextAt(a.Slug)
		if err != nil {
			warnings = append(warnings, err)
		} else {
			next[a.Slug] = at
		}
	}
	if m.mode == modeAgenda || m.mode == modeGraph {
		m.rangeWarnings = m.loadRange()
	} else {
		m.rangeWarnings = nil
	}
	ts, err := m.act.TickState()
	m.tick = TickInfo{LastTickAt: ts.LastTickAt, Err: err}
	m.latest, m.next, m.warnings = latest, next, warnings
	m.verdicts = verdicts
	// The panel's entry selection is kept while its report is on screen, so
	// a reload there clamps it too: the cell's entries may have shrunk.
	if m.mode == modeAgenda || (m.mode == modeReport && m.reportFrom == modeAgenda) {
		m.clampAgendaSel()
	}
	m.loadDetail()
	// The layout follows the items as well as the size: the list is as wide
	// as the longest name, so the detail's edge may have moved.
	m.resize()
}

// resize applies the terminal size to the views that depend on it. The
// detail's viewport gets its width here; its height is what the list view
// leaves under the detail's lines, measured there at each rendering.
func (m *model) resize() {
	m.help.Width = m.width
	m.report.Width, m.report.Height = max(m.width-2, 1), max(m.height-3, 1)
	m.detail.Width = max(detailWidth(m.width, longestName(m.items)), 1)
	m.detail.Height = 0
	m.setReport()
	m.setDetail()
	if m.form != nil {
		m.form.width, m.form.height = m.width, m.height
	}
}

// reportVerdict is the verdict of the report of run, a run of slug
// (state.Verdict of it), read where a run's colour is wanted without its
// report on screen: the rows of the list at each reload, the lines of the
// history when it opens. "" when the report is missing or cannot be read —
// the detail pane says why.
func (m *model) reportVerdict(slug string, run state.RunMeta) string {
	text, err := m.act.Report(slug, run.ID)
	if err != nil {
		return ""
	}
	return state.Verdict([]byte(text))
}

// loadDetail puts the latest run's report of the selected automation in the
// detail pane, from the top; a slug without a run shows no report.
func (m *model) loadDetail() {
	m.detailText, m.detailIsReport = "", false
	if m.act != nil {
		if run, ok := m.latest[m.selected().Slug]; ok {
			m.detailText, m.detailIsReport = m.reportBody(m.selected().Slug, run)
		}
	}
	m.setDetail()
	m.detail.GotoTop()
}

// setDetail puts the detail report in its viewport, its Markdown rendered
// (a table wrapped at its width) then wrapped at its width.
func (m *model) setDetail() {
	m.detail.SetContent(lipgloss.NewStyle().Width(m.detail.Width).Render(renderMarkdown(m.detailText, m.detail.Width)))
}

// selected is the selected automation, the zero value without automations.
func (m *model) selected() registry.Automation {
	if len(m.items) == 0 {
		return registry.Automation{}
	}
	return m.items[m.cursor]
}

// Init satisfies tea.Model; it arms the first reload.
func (m *model) Init() tea.Cmd { return reloadTick() }

// Update handles the terminal size, the outcomes of the actions and the
// keys of the current view. Actions that write run here, except RunNow,
// which is dispatched as a command so that Update never waits on an agent.
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
	case runDoneMsg:
		m.running = ""
		m.status = m.runStatus(msg.meta, msg.err)
		m.reload()
	case actionErrMsg:
		m.status = "✗ " + msg.err.Error()
		m.reload()
	case reloadMsg:
		// Only the data changes; View stays cheap and renders from it.
		m.reload()
		return m, reloadTick()
	case formSubmitMsg:
		return m.submitForm(msg.a)
	case modelsMsg:
		// The lister answered: a form still open keeps the list for its help.
		if m.form != nil {
			f, _ := m.form.Update(msg)
			m.form = f
		}
	case formCancelMsg:
		// esc and ctrl+s answer with a command each, which bubbletea runs
		// concurrently: the cancel may arrive first, or after a submit that
		// already closed the form. Only a form still open is cancelled.
		if m.mode == modeForm {
			m.closeForm()
		}
	case tea.KeyMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

func (m *model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}
	switch m.mode {
	case modeHistory:
		return m.historyKey(msg)
	case modeReport:
		return m.reportKey(msg)
	case modeForm:
		return m.formKey(msg)
	case modeConfirm:
		return m.confirmKey(msg)
	case modeAgenda, modeGraph:
		return m.activityKey(msg)
	}
	return m.listKey(msg)
}

func (m *model) listKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case bkey.Matches(msg, keys.Quit):
		return m.quit()
	case bkey.Matches(msg, keys.Focus):
		m.focusDetail = !m.focusDetail
	case bkey.Matches(msg, keys.PageUp), bkey.Matches(msg, keys.PageDown):
		return m.scrollDetail(msg)
	case bkey.Matches(msg, keys.Back):
		m.focusDetail = false
	case bkey.Matches(msg, keys.Up):
		if m.focusDetail {
			return m.scrollDetail(msg)
		}
		m.move(-1)
	case bkey.Matches(msg, keys.Down):
		if m.focusDetail {
			return m.scrollDetail(msg)
		}
		m.move(1)
	case bkey.Matches(msg, keys.Open):
		if run, ok := m.latest[m.selected().Slug]; ok {
			m.openReport(run, modeList)
		}
	case bkey.Matches(msg, keys.Run):
		return m.runNow()
	case bkey.Matches(msg, keys.Toggle):
		return m.toggle()
	case bkey.Matches(msg, keys.History):
		return m.openHistory()
	case bkey.Matches(msg, keys.Agenda):
		return m.openAgenda()
	case bkey.Matches(msg, keys.Graph):
		return m.openGraph()
	case bkey.Matches(msg, keys.New):
		m.openForm(registry.Automation{}, true)
	case bkey.Matches(msg, keys.Edit):
		if a := m.selected(); a.Slug != "" {
			m.openForm(a, false)
		}
	case bkey.Matches(msg, keys.Delete):
		m.confirmDelete()
	}
	return m, nil
}

// quit ends the program, unless a run is in flight: quitting then would
// abandon it, and ctrl+c stays the way out.
func (m *model) quit() (tea.Model, tea.Cmd) {
	if m.running != "" {
		m.status = m.T("tui.footer.quitRefused")
		return m, nil
	}
	return m, tea.Quit
}

// confirmDelete asks before deleting the selected automation; the view the
// question is asked from is where the answer returns.
func (m *model) confirmDelete() {
	a := m.selected()
	if a.Slug == "" {
		return
	}
	m.confirmSlug, m.confirmFrom = a.Slug, m.mode
	m.mode = modeConfirm
}

// weekStartOf is the Monday 00:00 of t's week in loc.
func weekStartOf(t time.Time, loc *time.Location) time.Time {
	day := dayKey(t, loc)
	return day.AddDate(0, 0, -(int(day.Weekday())+6)%agendaWeekDays)
}

// resetAgenda puts the agenda on the week of now, with today's column
// selected, the grid focused and the first entry selected.
func (m *model) resetAgenda() {
	now := m.now().In(m.loc)
	m.weekStart = weekStartOf(now, m.loc)
	m.dayCursor = (int(now.Weekday()) + 6) % agendaWeekDays
	m.agendaPanelFocus = false
	m.agendaSel = 0
}

// resetGraph puts the graph on the fourteen days ending today, with today's
// column selected.
func (m *model) resetGraph() {
	m.graphEnd = dayKey(m.now(), m.loc)
	m.dayCursor = graphDays - 1
}

// openAgenda shows the week of now with today's column selected and reads
// the runs of that range; a failed read becomes a warning line.
func (m *model) openAgenda() (tea.Model, tea.Cmd) {
	m.mode = modeAgenda
	m.resetAgenda()
	m.loadRangeWarn()
	return m, nil
}

// openGraph shows the fourteen days ending today with today's column
// selected and reads the runs of that range; a failed read becomes a
// warning line.
func (m *model) openGraph() (tea.Model, tea.Cmd) {
	m.mode = modeGraph
	m.resetGraph()
	m.loadRangeWarn()
	return m, nil
}

// activityKey handles the keys of the agenda and the graph, which share the
// rows, the day cursor and the actions: the arrows pick the cell, pgup and
// pgdown shift the displayed range, t comes back to now, and r, e, m, d, h
// and enter act on the selected automation. esc or the view's own key
// returns to the list; the other activity view's key opens it.
func (m *model) activityKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.mode == modeAgenda && m.agendaPanelFocus {
		return m.agendaPanelKey(msg)
	}
	switch {
	case bkey.Matches(msg, keys.Quit):
		return m.quit()
	case bkey.Matches(msg, keys.Back),
		bkey.Matches(msg, keys.Agenda) && m.mode == modeAgenda,
		bkey.Matches(msg, keys.Graph) && m.mode == modeGraph:
		m.mode = modeList
		m.rangeWarnings = nil
		m.loadDetail()
	case bkey.Matches(msg, keys.Agenda):
		return m.openAgenda()
	case bkey.Matches(msg, keys.Graph):
		return m.openGraph()
	case bkey.Matches(msg, keys.Focus) && m.mode == modeAgenda:
		if len(m.selectedCellEntries()) == 0 {
			m.status = m.T("tui.agenda.noRun")
			return m, nil
		}
		m.agendaPanelFocus = true
		m.clampAgendaSel()
	case bkey.Matches(msg, keys.Up):
		m.move(-1)
		m.agendaSel = 0
	case bkey.Matches(msg, keys.Down):
		m.move(1)
		m.agendaSel = 0
	case bkey.Matches(msg, keys.Left):
		m.dayCursor = max(m.dayCursor-1, 0)
		m.agendaSel = 0
	case bkey.Matches(msg, keys.Right):
		m.dayCursor = min(m.dayCursor+1, m.spanDays()-1)
		m.agendaSel = 0
	case bkey.Matches(msg, keys.PrevWeek), bkey.Matches(msg, keys.PrevWindow):
		m.shiftRange(-m.spanDays())
		m.agendaSel = 0
	case bkey.Matches(msg, keys.NextWeek), bkey.Matches(msg, keys.NextWindow):
		m.shiftRange(m.spanDays())
		m.agendaSel = 0
	case bkey.Matches(msg, keys.Today):
		if m.mode == modeGraph {
			m.resetGraph()
		} else {
			m.resetAgenda()
		}
		m.loadRangeWarn()
	case bkey.Matches(msg, keys.Open):
		if run, ok := m.selectedRun(); ok {
			m.openReport(run, m.mode)
		} else {
			m.status = m.T("tui.agenda.noRun")
		}
	case bkey.Matches(msg, keys.Run):
		return m.runNow()
	case bkey.Matches(msg, keys.Toggle):
		return m.toggle()
	case bkey.Matches(msg, keys.Edit):
		if a := m.selected(); a.Slug != "" {
			m.openForm(a, false)
		}
	case bkey.Matches(msg, keys.Delete):
		m.confirmDelete()
	case bkey.Matches(msg, keys.History):
		return m.openHistory()
	}
	return m, nil
}

// agendaPanelKey handles the keys of the agenda's detail panel: the arrows
// move through the selected cell's entries (clamped), enter opens the
// selected entry's report when it is a real run and says there is none for a
// derived mark, esc and tab return to the grid, and the selected
// automation's actions stay available.
func (m *model) agendaPanelKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case bkey.Matches(msg, keys.Quit):
		return m.quit()
	case bkey.Matches(msg, keys.Back), bkey.Matches(msg, keys.Focus):
		m.agendaPanelFocus = false
	case bkey.Matches(msg, keys.Agenda):
		m.agendaPanelFocus = false
		m.mode = modeList
		m.rangeWarnings = nil
		m.loadDetail()
	case bkey.Matches(msg, keys.Graph):
		m.agendaPanelFocus = false
		return m.openGraph()
	case bkey.Matches(msg, keys.Up):
		m.clampAgendaSel()
		if m.agendaSel > 0 {
			m.agendaSel--
		}
	case bkey.Matches(msg, keys.Down):
		m.clampAgendaSel()
		if m.agendaSel < len(m.selectedCellEntries())-1 {
			m.agendaSel++
		}
	case bkey.Matches(msg, keys.Open):
		m.clampAgendaSel()
		entries := m.selectedCellEntries()
		if m.agendaSel >= len(entries) {
			return m, nil
		}
		if e := entries[m.agendaSel]; e.kind == entryRun {
			m.openReport(e.run, modeAgenda)
		} else {
			m.status = m.T("tui.agenda.noReport")
		}
	case bkey.Matches(msg, keys.Run):
		return m.runNow()
	case bkey.Matches(msg, keys.Toggle):
		return m.toggle()
	case bkey.Matches(msg, keys.Edit):
		if a := m.selected(); a.Slug != "" {
			m.openForm(a, false)
		}
	case bkey.Matches(msg, keys.Delete):
		m.confirmDelete()
	case bkey.Matches(msg, keys.History):
		return m.openHistory()
	}
	return m, nil
}

// clampAgendaSel keeps the selected entry of the agenda's detail panel within
// the selected cell's entries.
func (m *model) clampAgendaSel() {
	n := len(m.selectedCellEntries())
	if n == 0 {
		m.agendaSel = 0
		return
	}
	m.agendaSel = min(max(m.agendaSel, 0), n-1)
}

// shiftRange moves the displayed range by days days — the agenda's week,
// the graph's window — and reads the runs of the new range.
func (m *model) shiftRange(days int) {
	if m.mode == modeGraph {
		m.graphEnd = m.graphEnd.AddDate(0, 0, days)
	} else {
		m.weekStart = m.weekStart.AddDate(0, 0, days)
	}
	m.loadRangeWarn()
}

// selectedRun is the latest real run of the selected automation on the
// selected day: the entryRun of that day's timeline with the greatest
// StartedAt.
func (m *model) selectedRun() (state.RunMeta, bool) {
	a := m.selected()
	if a.Slug == "" {
		return state.RunMeta{}, false
	}
	day := m.selectedDay()
	run, found := state.RunMeta{}, false
	for _, e := range m.activityOf(a)[day] {
		if e.kind == entryRun && (!found || e.run.StartedAt.After(run.StartedAt)) {
			run, found = e.run, true
		}
	}
	return run, found
}

// openForm shows the form: empty, for a creation, or the automation a to
// edit; the list's status line does not carry over. The view the form is
// opened from is where a cancel or a save returns.
func (m *model) openForm(a registry.Automation, creating bool) {
	m.form = newForm(a, creating, m.slugs(), m.lang)
	m.form.width, m.form.height = m.width, m.height
	m.form.lister = m.listModels
	m.formFrom = m.mode
	m.status, m.mode = "", modeForm
}

// closeForm drops the form and returns to the view it was opened from.
func (m *model) closeForm() {
	from := m.formFrom
	m.form, m.mode, m.formFrom = nil, from, modeList
}

// slugs are the automations listed, whose files a creation would overwrite.
func (m *model) slugs() []string {
	slugs := make([]string, 0, len(m.items))
	for _, a := range m.items {
		slugs = append(slugs, a.Slug)
	}
	return slugs
}

// modelsTimeout bounds `pi --list-models`: the help must not wait on a pi
// that does not answer. modelsPipeDelay bounds the wait for its output once
// the deadline killed it: a process pi spawned that keeps the pipes open
// cannot hold the listing past the deadline.
const (
	modelsTimeout   = 5 * time.Second
	modelsPipeDelay = time.Second
)

// listPiModels runs `pi --list-models` under ctx and answers its lines, or
// why it could not, modelsTimeout at most.
func listPiModels(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, modelsTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pi", "--list-models")
	cmd.WaitDelay = modelsPipeDelay
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(string(out), "\n"), "\n"), nil
}

// newPiModelsLister is the production ModelsLister: pi's models listed
// under ctx, the interface's, which Run cancels when the program ends, and
// kept once a listing succeeded.
func newPiModelsLister(ctx context.Context) ModelsLister {
	return cachedOnSuccess(func() ([]string, error) { return listPiModels(ctx) })
}

// cachedOnSuccess is list answered once a process: a successful listing is
// kept and answered again, a failure is not and the next call runs list
// again. The calls are serialised, so a listing in flight runs once.
func cachedOnSuccess(list ModelsLister) ModelsLister {
	var (
		mu    sync.Mutex
		lines []string
		kept  bool
	)
	return func() ([]string, error) {
		mu.Lock()
		defer mu.Unlock()
		if kept {
			return lines, nil
		}
		got, err := list()
		if err != nil {
			return nil, err
		}
		lines, kept = got, true
		return got, nil
	}
}

// formKey hands the key to the form; its answer, a submit, a cancel or the
// command listing the models, comes back as a message.
func (m *model) formKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	f, cmd := m.form.Update(msg)
	m.form = f
	return m, cmd
}

// submitForm saves the automation the form validated: a failure keeps the
// form open and is shown in it; otherwise the list returns, on the new row
// after a creation.
func (m *model) submitForm(a registry.Automation) (tea.Model, tea.Cmd) {
	if m.form == nil {
		// The cancel message won the race (see formCancelMsg): nothing to
		// save from, and the automation the form validated is dropped.
		return m, nil
	}
	if err := m.act.Save(a); err != nil {
		m.form.err = err.Error()
		return m, nil
	}
	created := m.form.creating
	m.closeForm()
	m.reload()
	m.status = m.T("tui.footer.saved", a.Name)
	if created {
		m.status = m.T("tui.footer.created", a.Name)
		m.selectSlug(a.Slug)
	}
	return m, nil
}

// selectSlug selects the row of slug, when it is listed; the detail
// follows.
func (m *model) selectSlug(slug string) {
	for i, a := range m.items {
		if a.Slug == slug {
			m.cursor = i
			m.loadDetail()
			return
		}
	}
}

func (m *model) historyKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case bkey.Matches(msg, keys.Up):
		if m.hcursor > 0 {
			m.hcursor--
		}
	case bkey.Matches(msg, keys.Down):
		if m.hcursor < len(m.runs)-1 {
			m.hcursor++
		}
	case bkey.Matches(msg, keys.Open):
		if len(m.runs) > 0 {
			m.openReport(m.runs[m.hcursor], modeHistory)
		}
	case bkey.Matches(msg, keys.Back), bkey.Matches(msg, keys.History):
		m.mode = m.historyFrom
	}
	return m, nil
}

func (m *model) reportKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if bkey.Matches(msg, keys.Back) {
		m.mode = m.reportFrom
		return m, nil
	}
	return m.scrollReport(msg)
}

// scrollReport hands the key to the full-screen report's viewport.
func (m *model) scrollReport(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	vp, cmd := m.report.Update(msg)
	m.report = vp
	return m, cmd
}

// scrollDetail hands the key to the detail report's viewport; a report left
// out for lack of room does not scroll, so that it shows from its top once
// there is room again.
func (m *model) scrollDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.detail.Height == 0 {
		return m, nil
	}
	vp, cmd := m.detail.Update(msg)
	m.detail = vp
	return m, cmd
}

// move moves the selection by d rows, wrapping around; the detail follows
// in the list, the only view that shows it.
func (m *model) move(d int) {
	if len(m.items) == 0 {
		return
	}
	m.cursor = ((m.cursor+d)%len(m.items) + len(m.items)) % len(m.items)
	if m.mode == modeList {
		m.loadDetail()
	}
}

// runNow dispatches the manual run of the selected automation as a command,
// so Update never blocks on the agent; r is ignored while a run is in
// flight, and the status line says so until runDoneMsg arrives. The run
// follows m.ctx: when the program ends, Run cancels it and waitRun holds
// the process until the runner has recorded the interrupted run.
func (m *model) runNow() (tea.Model, tea.Cmd) {
	slug := m.selected().Slug
	if slug == "" || m.running != "" {
		return m, nil
	}
	m.running = slug
	m.status = m.T("tui.footer.running")
	m.runWG.Add(1)
	return m, func() tea.Msg {
		defer m.runWG.Done()
		meta, err := m.act.RunNow(m.ctx, slug)
		return runDoneMsg{meta: meta, err: err}
	}
}

// waitRun blocks until the run in flight, if any, has ended. bubbletea does
// not wait for a command still running, so Run calls it once the program
// has returned and the context is cancelled.
func (m *model) waitRun() { m.runWG.Wait() }

// toggle enables or disables the selected automation and reloads.
func (m *model) toggle() (tea.Model, tea.Cmd) {
	a := m.selected()
	if a.Slug == "" {
		return m, nil
	}
	enabled := !a.Enabled
	if err := m.act.SetEnabled(a.Slug, enabled); err != nil {
		return m, func() tea.Msg { return actionErrMsg{err} }
	}
	m.reload()
	m.status = m.T("tui.footer.disabled", a.Name)
	if enabled {
		m.status = m.T("tui.footer.enabled", a.Name)
	}
	return m, nil
}

// openHistory shows the selected automation's runs, the newest selected; the
// verdict of each run's report is read for the colour of its glyph, and the
// view it was opened from is where escape returns.
func (m *model) openHistory() (tea.Model, tea.Cmd) {
	slug := m.selected().Slug
	if slug == "" {
		return m, nil
	}
	runs, err := m.act.Runs(slug)
	if err != nil {
		return m, func() tea.Msg { return actionErrMsg{err} }
	}
	verdicts := map[string]string{}
	for _, run := range runs {
		verdicts[run.ID] = m.reportVerdict(slug, run)
	}
	m.historyFrom = m.mode
	m.runs, m.runVerdicts, m.hcursor, m.mode = runs, verdicts, 0, modeHistory
	return m, nil
}

// openReport shows the report of run, a run of the selected automation;
// escape returns to from.
func (m *model) openReport(run state.RunMeta, from viewMode) {
	a := m.selected()
	m.reportHead = m.T("tui.report.title", a.Name) + " · " + styledRunID(run.ID, unstyled) + " · " + m.runFacts(run, locationOf(a))
	m.reportText, _ = m.reportBody(a.Slug, run)
	m.setReport()
	m.report.GotoTop()
	m.reportFrom, m.mode = from, modeReport
}

// setReport puts the report in the viewport, its Markdown rendered then
// wrapped at its width: the viewport does not wrap, so a long line would
// call for horizontal scrolling.
func (m *model) setReport() {
	m.report.SetContent(lipgloss.NewStyle().Width(m.report.Width).Render(renderMarkdown(m.reportText, m.report.Width)))
}

// reportBody is what the report view and the detail pane show for run: the
// report itself, or why it has none — a missed or running run has a
// sentence of its own, a run that failed, timed out, was interrupted or
// skipped by its precheck shows its status, the error recorded in
// meta.json and the end of its journal.log. isReport tells the report
// from the explanation shown in its place.
func (m *model) reportBody(slug string, run state.RunMeta) (text string, isReport bool) {
	text, err := m.act.Report(slug, run.ID)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return m.T("tui.report.unreadable") + " " + err.Error(), false
	}
	if err == nil && strings.TrimSpace(text) != "" {
		return text, true
	}
	return m.noReportBody(slug, run), false
}

// noReportBody explains why run wrote no report: the sentence of a missed
// or running run, otherwise its status and error, followed by the tail of
// its journal.log (the agent's stderr, the precheck's output) when it has
// one — what the tabs of a failed run are read in.
func (m *model) noReportBody(slug string, run state.RunMeta) string {
	if line := m.noReportLine(run.Status); line != "" {
		return line
	}
	glyph, status := state.Glyph(run.Status), m.statusLabel(run.Status)
	line := glyph + " " + status
	if run.Error != "" {
		line = m.T("tui.report.outcome", glyph, status, run.Error)
	}
	journal, err := m.act.Journal(slug, run.ID)
	if err != nil || strings.TrimSpace(journal) == "" {
		return line
	}
	return line + "\n\n" + m.T("tui.report.journal") + "\n" + journalTail(journal)
}

// noReportLine explains, in one line, why a run that never reached the
// agent has no report; "" for the runs noReportBody details.
func (m *model) noReportLine(status string) string {
	switch status {
	case state.StatusMissed:
		return m.T("tui.report.missed")
	case state.StatusRunning:
		return m.T("tui.report.running")
	}
	return ""
}

// journalTailLines is how many of the last lines of journal.log the
// explanation keeps: the error that ended the run is there, the rest of a
// long log is not worth the screen.
const journalTailLines = 10

// journalTail is the end of a journal: its last journalTailLines lines,
// without trailing blanks, led by "…" when earlier lines were dropped.
func journalTail(journal string) string {
	lines := strings.Split(strings.TrimRight(journal, "\n"), "\n")
	truncated := len(lines) > journalTailLines
	if truncated {
		lines = lines[len(lines)-journalTailLines:]
	}
	out := strings.Join(lines, "\n")
	if truncated {
		out = "…\n" + out
	}
	return out
}

// runStatus is the status line for a finished run: how long a completed one
// took, why the others did not complete.
func (m *model) runStatus(run state.RunMeta, err error) string {
	switch {
	case err != nil:
		return m.T("tui.footer.failed", err.Error())
	case run.Status == state.StatusCompleted:
		return m.T("tui.footer.completed", i18n.Delay(m.lang, time.Duration(run.DurationSeconds)*time.Second))
	case run.Error != "":
		return m.T("tui.report.outcome", state.Glyph(run.Status), m.statusLabel(run.Status), run.Error)
	}
	return state.Glyph(run.Status) + " " + m.statusLabel(run.Status)
}

// statusLabel names a run status in the model's language (the catalogue's
// status.* keys); a status it has no name for is shown as written.
func (m *model) statusLabel(status string) string {
	if label := m.T("status." + status); label != "status."+status {
		return label
	}
	return status
}

// View renders the current view.
func (m *model) View() string {
	switch m.mode {
	case modeHistory:
		return viewHistory(m)
	case modeReport:
		return viewReport(m)
	case modeForm:
		return viewForm(m)
	case modeConfirm:
		return viewConfirm(m)
	case modeAgenda:
		return viewAgenda(m)
	case modeGraph:
		return viewGraph(m)
	}
	return viewList(m)
}
