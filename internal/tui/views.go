package tui

import (
	"errors"
	"io/fs"
	"regexp"
	"strings"
	"time"

	bkey "github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/schedule"
	"github.com/joyearnaud/automations/internal/state"
)

// Styles of the views; the colours follow the terminal's profile.
var (
	titleStyle    = lipgloss.NewStyle().Bold(true)
	subtleStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	dividerColor  = lipgloss.Color("238")
	warningStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	alertStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	okStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	// runIDMonthStyle is the month part of a run identifier: bold bright
	// yellow (palette entry 11, which lipgloss writes as the SGR 93 code).
	runIDMonthStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorYellow))
	// runIDTimeStyle is the time part of a run identifier: bright blue (palette
	// entry 12, which lipgloss writes as the SGR 94 code).
	runIDTimeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
)

// viewList is the list and the detail, the warnings on top, the status and
// the keys under them. The panes are side by side from 100 columns; under
// that they are stacked, the list on top. Both take the height left once
// the warnings and the footer are rendered: a list taller than that shows
// fewer rows, and the detail keeps its own lines first, its report taking
// what is left.
func viewList(m *model) string {
	var b strings.Builder
	warnings, banner := m.warningLines(), m.clockBanner()
	for _, line := range warnings {
		b.WriteString(warningStyle.Render(truncate(line, m.width)) + "\n")
	}
	if banner != "" {
		b.WriteString(alertStyle.Render(truncate(banner, m.width)) + "\n")
	}
	footer := m.footer()
	// The lines left to the panes: the terminal's height less the lines
	// above and the footer, each as rendered.
	left := m.height - len(warnings) - renderedLines(footer)
	if banner != "" {
		left--
	}
	var panes string
	if stacked(m.width) {
		// A third of the height at most (three lines at least), and the
		// blank line and the detail's title keep their place under it.
		list := firstLines(m.listPane(), min(max(m.height/3, 3), max(left-2, 0)))
		if list != "" {
			panes = list + "\n\n" // the list's last line, then the blank line between the panes
			left -= renderedLines(list) + 1
		}
		panes += m.detailPane(left)
	} else {
		panes = lipgloss.JoinHorizontal(lipgloss.Top, firstLines(m.listPane(), left), m.detailPane(left))
	}
	// Without a line left for them, the panes are left out with their
	// separating line, rather than shown as one blank line.
	if panes != "" {
		b.WriteString(panes + "\n")
	}
	b.WriteString(footer)
	return b.String()
}

// warningLines are the warning lines at the top of the list view: the
// registry's broken files (Actions.Warning), then the state files the last
// reload could not read and the range reads that failed.
func (m *model) warningLines() []string {
	var lines []string
	if m.act != nil {
		for _, l := range strings.Split(m.act.Warning(), "\n") {
			if l != "" {
				lines = append(lines, "⚠ "+l)
			}
		}
	}
	for _, err := range m.warnings {
		lines = append(lines, "⚠ "+err.Error())
	}
	for _, err := range m.rangeWarnings {
		lines = append(lines, "⚠ "+err.Error())
	}
	return lines
}

// clockBanner warns that the daemon looks stopped: it is installed and its
// last tick is missing or older than tickStaleAfter. "" when all is well.
func (m *model) clockBanner() string {
	if !m.clockInstalled {
		return ""
	}
	question := m.T("tui.banner.stopped") + " "
	switch {
	case m.tick.Err != nil:
		if errors.Is(m.tick.Err, fs.ErrNotExist) {
			return question + m.T("tui.banner.noTick")
		}
		return question + m.tick.Err.Error()
	case m.now().Sub(m.tick.LastTickAt) > tickStaleAfter:
		return question + m.T("tui.banner.lastTick", i18n.Delay(m.lang, m.now().Sub(m.tick.LastTickAt)))
	}
	return ""
}

// footer is the status line over the key hints, the same in every view, the
// hints in the model's language. The hints of a view may span three lines
// (the list has thirteen hints): each line is rendered on its own against
// the full width, so every key stays visible at 80 columns instead of the
// line ending in an ellipsis; a line the hints still overflow is cut, so the
// footer never runs past the terminal.
func (m *model) footer() string {
	var b strings.Builder
	if m.status != "" {
		b.WriteString(statusStyle(m.status, m.running != "").Render(truncate(m.status, m.width)))
	}
	b.WriteString("\n")
	hints := newKeyMap(m.lang)
	lines := helpLines(hints)[m.mode]
	if m.mode == modeAgenda && m.agendaPanelFocus {
		lines = [][]bkey.Binding{hints.agendaPanelHelpLine}
	}
	if m.form != nil && m.form.helpOpen() { // only a form's
		lines = [][]bkey.Binding{hints.formHelpLine}
	}
	for i, line := range lines {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(truncate(m.help.ShortHelpView(line), m.width))
	}
	return b.String()
}

func statusStyle(status string, inFlight bool) lipgloss.Style {
	switch {
	case inFlight:
		return warningStyle
	case strings.HasPrefix(status, "✓"):
		return okStyle
	}
	return alertStyle
}

// stackedFrom is the width under which the panes are stacked: under it, a
// list wide enough for the names leaves the detail less than 48 columns.
const stackedFrom = 100

// stacked reports whether the list is on top of the detail rather than
// beside it.
func stacked(width int) bool { return width < stackedFrom }

// longestName is the largest display width of the names of items, 0 without
// items: the list pane needs no more than that to show every name whole.
func longestName(items []registry.Automation) int {
	w := 0
	for _, a := range items {
		w = max(w, lipgloss.Width(a.Name))
	}
	return w
}

// listWidth is the width of the list pane beside the detail: two fifths of
// the terminal, or what the longest name needs to show whole (23 columns
// for the row's other cells and the pane's padding, 2 of gap), from 30 to
// 48 columns; a name of 24 signs shows whole from 100 columns.
func listWidth(width, longest int) int {
	return min(max(max(width*2/5, longest+25), 30), 48)
}

// listPane is the list of automations: the title and one row per
// automation, or the line saying there are none. Beside the detail the pane
// is listWidth columns wide, border on its right; stacked, it takes the
// whole terminal without a border.
func (m *model) listPane() string {
	w, style := m.width, lipgloss.NewStyle()
	if !stacked(m.width) {
		w = listWidth(m.width, longestName(m.items))
		style = style.Border(lipgloss.NormalBorder(), false, true, false, false).BorderForeground(dividerColor)
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render(rule(m.T("tui.list.title"), w-2)) + "\n")
	if len(m.items) == 0 {
		b.WriteString(subtleStyle.Render(truncate("  "+m.T("tui.noAutomations"), w-2)) + "\n")
	}
	for i, a := range m.items {
		b.WriteString(m.row(i, a, w-2))
	}
	return style.Width(w).PaddingLeft(1).PaddingRight(1).Render(strings.TrimSuffix(b.String(), "\n"))
}

// row renders one automation on one line: the cursor; the name, the agent
// and the schedule column — dimmed for a disabled automation, the only
// sign of it in the list, the cursor aside —; and the glyph of the latest
// run (state.Glyph) in RunColor's colour, the colour of its verdict when
// it completed with a sign, else of its status.
func (m *model) row(i int, a registry.Automation, inner int) string {
	run, hasRun := m.latest[a.Slug]
	status, verdict := "", m.verdicts[a.Slug] // of the latest run; a slug that never ran has none
	if hasRun {
		status = run.Status
	}
	glyph := "∅"
	if hasRun {
		glyph = state.Glyph(status)
	}
	// The styler of the row's cells: the selection's highlight on an enabled
	// row, the dimmed grey of a disabled one — its cursor alone says it is
	// selected.
	plain := unstyled
	if !a.Enabled {
		plain = dim
	} else if i == m.cursor {
		plain = highlight
	}
	marker := plain(" ")
	if i == m.cursor {
		marker = highlight("▌")
	}
	// 21 columns for the cursor, the agent and the schedule cells and the
	// glyph; the name takes the rest. Under 30 inner columns the name keeps
	// eight and the row is cut, rather than wrapped over two lines.
	return truncate(marker+plain(" "+cell(a.Name, max(inner-21, 8))+cell(a.Agent, 8)+cell(m.scheduleColumn(a), 10))+glyphStyle(status, verdict).Render(glyph), inner) + "\n"
}

// unstyled is the styler of the plain cells of a line that is not selected.
func unstyled(s string) string { return s }

// dim styles the plain cells of a disabled automation's row.
func dim(s string) string { return subtleStyle.Render(s) }

// highlight styles the plain cells of the selected line. The glyphs keep
// the colour of their run, and a styled segment ends with a reset, so the
// highlight goes on each plain part rather than around the whole line,
// where it would stop with the first styled one.
func highlight(s string) string { return selectedStyle.Render(s) }

// scheduleColumn is the schedule cell of a row: the time (" (d)" for
// weekdays), hourly, cron, or the spec as written when it does not parse.
// The full schedule, in words, is in the detail (scheduleLabel).
func (m *model) scheduleColumn(a registry.Automation) string {
	s, err := a.ParsedSchedule()
	if err != nil {
		return a.Schedule
	}
	_, _, clock := i18n.DateFormat(m.lang)
	switch s.Kind {
	case schedule.Hourly:
		return m.T("tui.list.hourly")
	case schedule.Cron:
		return "cron"
	case schedule.Weekdays:
		return m.T("tui.list.weekdays", s.Hour, s.Min)
	default:
		return clockOf(s.Hour, s.Min, clock)
	}
}

// clockOf is HH:MM in a language's clock layout, the hours and minutes of a
// schedule that is no time.Time.
func clockOf(hour, min int, clock string) string {
	return time.Date(0, 0, 0, hour, min, 0, 0, time.UTC).Format(clock)
}

// detailWidth is the inner width of the detail pane (its text area): the
// terminal's width less the pane's padding (2 left, 1 right) when the panes
// are stacked, less the list pane and its border as well beside it.
func detailWidth(width, longest int) int {
	if stacked(width) {
		return max(width-3, 1)
	}
	return max(width-listWidth(width, longest)-4, 1)
}

// detailPane is the detail of the selected automation in at most budget
// lines: its title and what is known of the automation come first, cut at
// the budget; the lines left go to the report of the latest run, scrollable,
// the block (its title included) being left out under three of them. The
// viewport takes the height measured here.
func (m *model) detailPane(budget int) string {
	w := detailWidth(m.width, longestName(m.items))
	pane := lipgloss.NewStyle().Width(w + 3).PaddingLeft(2).PaddingRight(1)
	fixed := ""
	if budget > 0 {
		fixed = firstLines(pane.Render(m.detailLines(w)), budget)
		budget -= renderedLines(fixed)
	}
	if m.detailText == "" || budget < 3 {
		m.detail.Height = 0
		return fixed
	}
	title, style := m.T("tui.detail.report"), subtleStyle
	if m.focusDetail {
		title, style = m.T("tui.detail.reportScroll"), selectedStyle
	}
	m.detail.Height = budget - 2
	return fixed + "\n" + pane.Render("\n"+style.Render(rule(title, w))) + "\n" + pane.Render(m.detail.View())
}

// detailLines are the detail's lines before its report: the title, then
// what is known of the automation and of its latest run, one fact a line.
// The verdict is the first line of the report, its Markdown rendered.
func (m *model) detailLines(w int) string {
	a := m.selected()
	var b strings.Builder
	b.WriteString(titleStyle.Render(rule(a.Name, w)) + "\n")
	if a.Slug != "" {
		loc := locationOf(a)
		run, hasRun := m.latest[a.Slug]
		label := func(key string) string { return m.T(key) + " " }
		b.WriteString(m.T("tui.detail.agent", a.Agent, m.scheduleLabel(a), a.Timezone) + "\n")
		b.WriteString(label("tui.detail.state") + m.enabledLabel(a.Enabled) + "\n")
		if a.Model != "" {
			b.WriteString(label("tui.detail.model") + a.Model + "\n")
		}
		if a.Cwd != "" {
			b.WriteString(label("tui.detail.folder") + a.Cwd + "\n")
		}
		b.WriteString(label("tui.detail.next") + m.nextSlotLabel(m.next[a.Slug], m.now().In(loc), loc) + "\n")
		b.WriteString(label("tui.detail.precheck") + m.precheckLabel(a.Precheck) + "\n")
		b.WriteString(label("tui.detail.caffeinate") + m.boolLabel(a.Caffeinate) + "\n")
		if hasRun {
			verdict := m.verdict()
			b.WriteString(label("tui.detail.last") + glyphStyle(run.Status, verdict).Render(state.Glyph(run.Status)) + " " + m.statusLabel(run.Status) + " · " + m.runFacts(run, loc) + "\n")
			if verdict != "" {
				b.WriteString(verdictStyle(verdict).Render(m.T("tui.detail.verdict")+" "+renderMarkdown(verdict, 0)) + "\n")
			}
		} else {
			b.WriteString(label("tui.detail.last") + m.T("tui.detail.neverRun") + "\n")
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// verdict is the verdict of the report in the detail pane, the line shown
// under the verdict label (state.Verdict of the report): "" without a report, and
// the sentence that stands in for a missing or unreadable one is not a
// verdict.
func (m *model) verdict() string {
	_, hasRun := m.latest[m.selected().Slug]
	if !hasRun || !m.detailIsReport || strings.HasPrefix(m.detailText, m.T("tui.report.unreadable")) {
		return ""
	}
	return state.Verdict([]byte(m.detailText))
}

// viewHistory lists the selected automation's runs, newest first, the
// selected one marked: id, status, trigger, duration, each glyph in the
// colour RunColor gives its run — that of its verdict when it completed
// with a signed one (m.runVerdicts), else of its status.
func viewHistory(m *model) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(rule(m.T("tui.history.title", m.selected().Name), max(m.width-2, 20))) + "\n")
	// The trigger column takes the widest of its cells, the header's label
	// and the rows' values, with one column of gap after it: the header's
	// duration label stands free after it, and the header fits while that
	// free label is no wider than the column budget at the probe's width —
	// 62 columns today, the narrowest terminal the history snapshot probes.
	triggerW := lipgloss.Width(m.T("tui.history.trigger")) + 1
	for _, run := range m.runs {
		triggerW = max(triggerW, lipgloss.Width(m.triggerLabel(run.Trigger))+1)
	}
	b.WriteString(subtleStyle.Render("  "+historyRow(m.T("tui.history.id"), "", m.T("tui.history.status"), m.T("tui.history.trigger"), triggerW, m.T("tui.history.duration"), unstyled)) + "\n")
	if len(m.runs) == 0 {
		b.WriteString("  " + m.T("tui.history.empty") + "\n")
	}
	for i, run := range m.runs {
		cursor, plain := "  ", unstyled
		if i == m.hcursor {
			cursor, plain = "› ", highlight
		}
		text := historyRow(run.ID, glyphStyle(run.Status, m.runVerdicts[run.ID]).Render(state.Glyph(run.Status)), m.statusLabel(run.Status), m.triggerLabel(run.Trigger), triggerW, m.runDelay(run), plain)
		b.WriteString(plain(cursor) + text + "\n")
	}
	b.WriteString("\n")
	b.WriteString(m.footer())
	return b.String()
}

// historyRow lines up the four cells of a run: the id, the status (its
// glyph, then its label), the trigger and the duration; the trigger column
// is triggerW wide — viewHistory takes the widest of the column's cells,
// header and rows, plus one column of gap, so the header's free-standing
// duration label keeps the row inside narrow terminals in every language.
// plain styles the text
// around the glyph, which keeps the colour of its status: the highlight of
// the selected run, or nothing.
func historyRow(id, glyph, status, trigger string, triggerW int, delay string, plain func(string) string) string {
	if glyph != "" {
		glyph += " "
	}
	return cell(styledRunID(id, plain), 16) + cell(glyph+plain(status), 26) + plain(cell(trigger, triggerW)+delay)
}

// styledRunID styles a run identifier's parts: the year YYYY subtle, the
// month MM in bold bright yellow, the day DD in bold over plain, the T
// separator subtle, and the time HHMMSS (with any -N collision suffix) in
// blue. An ID that is not an eight-digit date, a T and a time is left to
// plain.
func styledRunID(id string, plain func(string) string) string {
	if len(id) < 15 || id[8] != 'T' || !allDigits(id[:8]) {
		return plain(id)
	}
	return subtleStyle.Render(id[:4]) + runIDMonthStyle.Render(id[4:6]) +
		titleStyle.Render(plain(id[6:8])) + subtleStyle.Render("T") + runIDTimeStyle.Render(id[9:])
}

// allDigits reports whether every byte of s is an ASCII digit.
func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// cell is s in a column of w display columns: a wider s is cut to w and
// ends with "…", a shorter one is padded with spaces to w — a cut that
// stops one column short, before a wide sign, is padded too.
func cell(s string, w int) string {
	t := truncate(s, w)
	return t + strings.Repeat(" ", max(w-lipgloss.Width(t), 0))
}

// truncate cuts s, a styled line, to w display columns: its escape
// sequences are kept, so a cut style still ends reset, and "…" ends the
// line when something was cut. "" when w is not positive.
func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	return lipgloss.NewStyle().Inline(true).MaxWidth(w-1).Render(s) + "…"
}

// firstLines is the first n lines of a rendered block, the block itself
// when it has fewer: the lines of what lipgloss renders carry their styles
// each, so one can be left out without the others. "" when n is not
// positive.
func firstLines(block string, n int) string {
	if n <= 0 {
		return ""
	}
	lines := strings.Split(block, "\n")
	if len(lines) <= n {
		return block
	}
	return strings.Join(lines[:n], "\n")
}

// renderedLines is the number of display lines of a rendered block, what
// the terminal shows of it: an escape sequence never breaks a line.
func renderedLines(s string) int {
	return lipgloss.Height(s)
}

// viewReport is the report of one run, full width and scrollable.
func viewReport(m *model) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(rule(m.reportHead, max(m.width-2, 20))) + "\n")
	b.WriteString(m.report.View())
	b.WriteString("\n")
	b.WriteString(m.footer())
	return b.String()
}

// viewForm is the create or edit form over the status line and the keys;
// the footer's lines are left out of the height the fields may take.
func viewForm(m *model) string {
	footer := m.footer()
	body := m.form.View()
	if !m.form.helpOpen() {
		body = m.form.viewFields(max(m.height-lipgloss.Height(footer), 1))
	}
	return body + "\n" + footer
}

// rule is a title followed by a rule filling width; a title wider than
// that is cut, "…" at its end, and the rule is left out. "" when width is
// not positive.
func rule(title string, width int) string {
	if width <= 0 {
		return ""
	}
	title = truncate(title, width-1)
	return title + " " + strings.Repeat("─", max(width-lipgloss.Width(title)-1, 0))
}

// Cell, ListWidth, RenderedLines and Stacked are cell, listWidth,
// renderedLines and stacked for the tests, which name them this way.
func Cell(s string, w int) string { return cell(s, w) }

func ListWidth(width, longest int) int { return listWidth(width, longest) }

func RenderedLines(s string) int { return renderedLines(s) }

func Stacked(width int) bool { return stacked(width) }

// ansiSequence is an escape sequence: a CSI one (the styles lipgloss
// writes), an OSC one, or one of two signs.
var ansiSequence = regexp.MustCompile("\x1b\\[[0-?]*[ -/]*[@-~]|\x1b\\][^\x07]*?(?:\x07|\x1b\\\\)|\x1b[@-Z\\\\-_]")

// Strip is s without its ANSI escape sequences, the text a terminal shows:
// the tests measure and compare rendered lines with it.
func Strip(s string) string { return ansiSequence.ReplaceAllString(s, "") }

// scheduleLabel renders the schedule in words, in the model's language:
// daily, weekdays or weekly at its clock, hourly, or the cron spec as
// written; an unparseable spec is shown as is.
func (m *model) scheduleLabel(a registry.Automation) string {
	s, err := a.ParsedSchedule()
	if err != nil {
		return a.Schedule
	}
	_, _, clock := i18n.DateFormat(m.lang)
	at := clockOf(s.Hour, s.Min, clock)
	switch s.Kind {
	case schedule.Hourly:
		return m.T("tui.detail.hourly")
	case schedule.Daily:
		return m.T("tui.detail.daily", at)
	case schedule.Weekdays:
		return m.T("tui.detail.weekdays", at)
	case schedule.Weekly:
		return m.T("tui.detail.weekly", i18n.WeekdayAbbr(m.lang, s.Weekday), at)
	default:
		return s.String()
	}
}

// triggerLabel names a trigger in the model's language; an unknown one is
// shown as is.
func (m *model) triggerLabel(trigger string) string {
	switch trigger {
	case state.TriggerSchedule:
		return m.T("tui.history.scheduled")
	case state.TriggerManual:
		return m.T("tui.history.manual")
	}
	return trigger
}

// runDelay is the length of a run, "—" for one that never ran.
func (m *model) runDelay(run state.RunMeta) string {
	if run.DurationSeconds == 0 {
		return "—"
	}
	return i18n.Delay(m.lang, time.Duration(run.DurationSeconds)*time.Second)
}

// runFacts is when the run started in loc, how long it took and what
// triggered it.
func (m *model) runFacts(run state.RunMeta, loc *time.Location) string {
	short, _, clock := i18n.DateFormat(m.lang)
	cells := []string{run.StartedAt.In(loc).Format(short + " " + clock)}
	if d := m.runDelay(run); d != "—" {
		cells = append(cells, d)
	}
	return strings.Join(append(cells, m.triggerLabel(run.Trigger)), " · ")
}

func (m *model) enabledLabel(enabled bool) string {
	if enabled {
		return m.T("tui.detail.enabled")
	}
	return m.T("tui.detail.disabled")
}

func (m *model) precheckLabel(precheck string) string {
	if precheck == "" {
		return m.T("tui.detail.noPrecheck")
	}
	return precheck
}

func (m *model) boolLabel(v bool) string {
	if v {
		return m.T("tui.detail.yes")
	}
	return m.T("tui.detail.no")
}

// nextSlotLabel renders a next slot in loc, relative to now — today,
// tomorrow, or the weekday and the date, each at its clock — followed by
// " (late)" when it already passed; "—" without a state.
func (m *model) nextSlotLabel(t, now time.Time, loc *time.Location) string {
	if t.IsZero() {
		return "—"
	}
	t, now = t.In(loc), now.In(loc)
	short, _, clock := i18n.DateFormat(m.lang)
	at := t.Format(clock)
	var label string
	switch {
	case sameDay(t, now):
		label = m.T("tui.detail.today", at)
	case sameDay(t, now.AddDate(0, 0, 1)):
		label = m.T("tui.detail.tomorrow", at)
	default:
		label = m.T("tui.detail.weekday", i18n.WeekdayAbbr(m.lang, t.Weekday()), t.Format(short), at)
	}
	if t.Before(now) {
		return label + m.T("tui.detail.late")
	}
	return label
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

// locationOf is the automation's timezone, the local one when it is
// unknown: Items only lists validated automations, so this is defensive.
func locationOf(a registry.Automation) *time.Location {
	loc, err := a.Location()
	if err != nil {
		return time.Local
	}
	return loc
}
