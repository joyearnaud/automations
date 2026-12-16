package tui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// maxSlotsPerDay bounds how many slots a day's timeline enumerates: an
// every-minute cron would otherwise put 1440 entries in a day and hang the
// rendering. The first maxSlotsPerDay are kept and one cap marker says the
// rest was left out.
const maxSlotsPerDay = 96

// slotTolerance is how much past its grace window a slot still accepts the
// run that filled it: the clock ticks once a minute, so a run launched at
// the end of the window may start a little after it, and a run is recorded
// with its start second, not its slot's.
const slotTolerance = 2 * time.Minute

// entryKind tells what a timeline entry stands for: a recorded run, or the
// schedule's own verdict on a slot that has none.
type entryKind int

const (
	entryRun     entryKind = iota // a run, matched to its slot or unmatched
	entryPending                  // a slot still in the future
	entryCatchUp                  // a slot past due, still within its grace window
	entryMissed                   // a slot past its grace window with no run
	entryCap                      // the marker of the slots left out past maxSlotsPerDay
)

// activityEntry is one mark on a day's timeline. at is in the viewer's
// timezone; run is zero unless kind is entryRun; slot is true when the entry
// stands for a scheduled slot (a matched run, a pending, catch-up or
// computed-missed slot) and false for an unmatched run or the cap marker,
// which the summary counts leave out.
type activityEntry struct {
	at   time.Time
	kind entryKind
	run  state.RunMeta
	slot bool
}

// dayKey is the midnight of t's local date in loc.
func dayKey(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

// graceOf is the grace window of a: how long after its slot its run may
// still start.
func graceOf(a registry.Automation) time.Duration {
	return time.Duration(a.GraceMinutes) * time.Minute
}

// activityDays derives, for each local day of [from, to), the automation's
// timeline in loc relative to now: the day's scheduled slots filled by the
// runs that served them, the slots left pending, catching up or computed
// missed, and the runs that filled no slot. A disabled automation (or one
// whose schedule does not parse) gets no slot: only its recorded runs of the
// range, so a past run stays visible without inventing slots. runs may reach
// past to: an enabled automation's grace window may close after it.
func activityDays(a registry.Automation, runs []state.RunMeta, from, to time.Time, loc *time.Location, now time.Time) map[time.Time][]activityEntry {
	grace := graceOf(a)
	first, last := dayKey(from, loc), dayKey(to, loc)
	days := map[time.Time][]activityEntry{}
	for day := first; day.Before(last); day = day.AddDate(0, 0, 1) {
		days[day] = nil
	}

	// The scheduled runs, oldest first: each fills at most one slot, so one
	// walk over them in ascending slot order decides every match. A run
	// already before the current slot can serve no later slot either.
	scheduled := make([]int, 0, len(runs))
	for i, r := range runs {
		if r.Trigger == state.TriggerSchedule {
			scheduled = append(scheduled, i)
		}
	}
	sort.SliceStable(scheduled, func(i, j int) bool {
		return runs[scheduled[i]].StartedAt.Before(runs[scheduled[j]].StartedAt)
	})
	used := make([]bool, len(runs))
	next := 0 // index in scheduled of the first run neither consumed nor too early

	if sched, err := a.ParsedSchedule(); a.Enabled && err == nil {
		for day := first; day.Before(last); day = day.AddDate(0, 0, 1) {
			dayEnd := day.AddDate(0, 0, 1)
			// Between enumerates (from, to]: a nanosecond off each bound makes it
			// the half-open [day, dayEnd) the day columns use, so a slot at
			// midnight belongs to the day it starts.
			slots := sched.Between(day.Add(-time.Nanosecond), dayEnd.Add(-time.Nanosecond), maxSlotsPerDay+1)
			var capAt time.Time
			if len(slots) > maxSlotsPerDay {
				capAt, slots = slots[maxSlotsPerDay], slots[:maxSlotsPerDay]
			}
			for _, slot := range slots {
				slot = slot.In(loc)
				windowEnd := slot.Add(grace + slotTolerance)
				for next < len(scheduled) && runs[scheduled[next]].StartedAt.Before(slot) {
					next++
				}
				entry := activityEntry{at: slot, slot: true}
				if next < len(scheduled) && !runs[scheduled[next]].StartedAt.After(windowEnd) {
					used[scheduled[next]] = true
					entry.kind, entry.run = entryRun, runs[scheduled[next]]
					next++
				} else {
					switch {
					case slot.After(now):
						entry.kind = entryPending
					case !now.After(windowEnd):
						entry.kind = entryCatchUp
					default:
						entry.kind = entryMissed
					}
				}
				days[day] = append(days[day], entry)
			}
			if !capAt.IsZero() {
				days[day] = append(days[day], activityEntry{at: capAt.In(loc), kind: entryCap})
			}
		}
	}

	// The runs that filled no slot — manual ones, or scheduled ones no slot
	// window took — stay visible on their own start day when the range holds
	// them: a run started past to only serves a slot inside the range.
	for i, r := range runs {
		if used[i] || r.StartedAt.Before(from) || !r.StartedAt.Before(to) {
			continue
		}
		day := dayKey(r.StartedAt, loc)
		if _, ok := days[day]; !ok {
			continue
		}
		days[day] = append(days[day], activityEntry{at: r.StartedAt.In(loc), kind: entryRun, run: r})
	}

	for day, entries := range days {
		sort.SliceStable(entries, func(i, j int) bool {
			if !entries[i].at.Equal(entries[j].at) {
				return entries[i].at.Before(entries[j].at)
			}
			// A run on the instant of a slot mark sorts before it: the run
			// happened, the mark stands for the slot it left unfilled.
			return entries[i].kind == entryRun && entries[j].kind != entryRun
		})
		days[day] = entries
	}
	return days
}

// entryGlyph is the sign of e: the glyph of its run, or the mark of the
// slot state it stands for.
func entryGlyph(e activityEntry) string {
	switch e.kind {
	case entryRun:
		return state.Glyph(e.run.Status)
	case entryPending:
		return "·"
	case entryCatchUp:
		return "…"
	case entryMissed:
		return "⊘"
	case entryCap:
		return "+"
	}
	return ""
}

// entryGlyphStyle colours entryGlyph: a run takes its status colour, or its
// verdict's when it completed with a signed one (verdicts by run ID); a
// catch-up slot is blue like a run in flight, a computed miss takes the
// missed colour, and a pending slot or the cap marker stays dimmed.
func entryGlyphStyle(e activityEntry, verdicts map[string]string) lipgloss.Style {
	switch e.kind {
	case entryRun:
		return glyphStyle(e.run.Status, verdicts[e.run.ID])
	case entryCatchUp:
		return lipgloss.NewStyle().Foreground(lipgloss.Color(colorBlue))
	case entryMissed:
		return glyphStyle(state.StatusMissed, "")
	default:
		return subtleStyle
	}
}

// agendaCounts counts the week's due slots — the slot entries whose time has
// come, a pending one excluded — and how each was filled.
type agendaCounts struct {
	Due       int
	Completed int
	Failed    int
	Missed    int
	Skipped   int
	Running   int
}

// String renders the week summary in French: the due slots, then each
// non-zero category, separated by " · ".
func (c agendaCounts) String() string {
	parts := []string{fmt.Sprintf("%d slots dus", c.Due)}
	add := func(n int, one, many string) {
		if n == 0 {
			return
		}
		if n == 1 {
			parts = append(parts, "1 "+one)
			return
		}
		parts = append(parts, fmt.Sprintf("%d %s", n, many))
	}
	add(c.Completed, "réussi", "réussis")
	add(c.Failed, "échec", "échecs")
	add(c.Missed, "manqué", "manqués")
	add(c.Skipped, "ignoré", "ignorés")
	if c.Running > 0 {
		parts = append(parts, fmt.Sprintf("%d en cours", c.Running))
	}
	return strings.Join(parts, " · ")
}

// sparkline renders one block per ratio, from ▁ (0) to █ (1).
func sparkline(ratios []float64) string {
	const blocks = "▁▂▃▄▅▆▇█"
	runes := []rune(blocks)
	var b strings.Builder
	for _, r := range ratios {
		i := int(math.Round(min(max(r, 0), 1) * float64(len(runes)-1)))
		b.WriteRune(runes[i])
	}
	return b.String()
}

// loadRange reads the runs and their verdicts for the range the current
// activity view shows, filling rangeRuns and rangeVerdicts. It answers the
// reads that failed, for the warning lines; the map holds only what could be
// read.
func (m *model) loadRange() []error {
	from, to := m.rangeSpan()
	// An enabled automation's grace window may close after the range ends:
	// the run that fills a slot of the range can start after it, so the
	// fetch reaches as far past to as the widest enabled grace.
	var maxGrace time.Duration
	for _, a := range m.items {
		if a.Enabled {
			maxGrace = max(maxGrace, graceOf(a))
		}
	}
	to = to.Add(maxGrace + slotTolerance)

	m.rangeRuns = map[string][]state.RunMeta{}
	m.rangeVerdicts = map[string]string{}
	var errs []error
	for _, a := range m.items {
		runs, err := m.act.RunsBetween(a.Slug, from, to)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		m.rangeRuns[a.Slug] = runs
		for _, run := range runs {
			m.rangeVerdicts[a.Slug+"/"+run.ID] = m.reportVerdict(a.Slug, run)
		}
	}
	return errs
}

// rangeSpan is the half-open span of instants the current activity view
// displays: the agenda's week, or the graph's fourteen days.
func (m *model) rangeSpan() (from, to time.Time) {
	if m.mode == modeGraph {
		end := dayKey(m.graphEnd, m.loc)
		return end.AddDate(0, 0, -(graphDays - 1)), end.AddDate(0, 0, 1)
	}
	return m.weekStart, m.weekStart.AddDate(0, 0, agendaWeekDays)
}

// spanDays is how many days the displayed range holds: the agenda's week or
// the graph's fourteen days, oldest first.
func (m *model) spanDays() int {
	if m.mode == modeGraph {
		return graphDays
	}
	return agendaWeekDays
}

// verdictsFor is the verdict of each run of the range of slug, by run ID —
// the map entryGlyphStyle reads to colour a completed run by its sign. The
// runs of the range hold every run the views display, the latest one
// included whenever its day is in the range.
func (m *model) verdictsFor(slug string) map[string]string {
	verdicts := make(map[string]string, len(m.rangeRuns[slug]))
	for _, run := range m.rangeRuns[slug] {
		verdicts[run.ID] = m.rangeVerdicts[slug+"/"+run.ID]
	}
	return verdicts
}

// loadRangeWarn reads the runs of the displayed range and appends what
// could not be read to the warning lines.
func (m *model) loadRangeWarn() {
	m.warnings = append(m.warnings, m.loadRange()...)
}

// activityOf is the timeline of a over the range the activity view displays,
// by day, as activityDays derives it.
func (m *model) activityOf(a registry.Automation) map[time.Time][]activityEntry {
	from, to := m.rangeSpan()
	return activityDays(a, m.rangeRuns[a.Slug], from, to, m.loc, m.now())
}

// selectedDay is the day of the displayed range the day cursor points at,
// oldest first: the agenda's week or the graph's fourteen days.
func (m *model) selectedDay() time.Time {
	from, _ := m.rangeSpan()
	return from.AddDate(0, 0, m.dayCursor)
}

// count adds e to the tally when it stands for a due slot: a pending slot
// has not come yet, and an entry that is not a slot — an unmatched run, the
// cap marker — is not counted; a catch-up slot counts as due, in no
// category until a run fills it.
func (c *agendaCounts) count(e activityEntry) {
	if !e.slot || e.kind == entryPending {
		return
	}
	c.Due++
	switch e.kind {
	case entryRun:
		switch e.run.Status {
		case state.StatusCompleted:
			c.Completed++
		case state.StatusFailed, state.StatusTimeout, state.StatusInterrupted:
			c.Failed++
		case state.StatusMissed:
			c.Missed++
		case state.StatusSkippedPrecheck:
			c.Skipped++
		case state.StatusRunning:
			c.Running++
		}
	case entryMissed:
		c.Missed++
	}
}

// agendaWeekDays is the number of day columns of the agenda; the graph's
// window holds graphDays.
const agendaWeekDays = 7

// graphDays is how many days the graph shows, ending today.
const graphDays = 14

// agendaCellGlyphs is how many glyphs a day's cell of the agenda shows: the
// rest of the day's entries are said by "+N".
const agendaCellGlyphs = 4

// agendaRowLabel is the label of an automation's row: its schedule and its
// slug, the same in both activity views.
func agendaRowLabel(a registry.Automation) string {
	return scheduleColumn(a) + " " + a.Slug
}

// agendaLabelWidth is the width of the label column: the cursor's two
// columns, the longest label and the gap before the day cells.
func agendaLabelWidth(items []registry.Automation) int {
	w := 0
	for _, a := range items {
		w = max(w, lipgloss.Width(agendaRowLabel(a)))
	}
	return w + 3
}

// agendaLayout is the agenda's column layout: the label column's width and
// the equal width of each day column, fitting width columns with the label
// clipped first when the terminal is too narrow for seven columns of three.
func agendaLayout(items []registry.Automation, width int) (label, day int) {
	label = agendaLabelWidth(items)
	day = max((width-label)/agendaWeekDays, 3)
	if agendaWeekDays*day > width {
		day = max(width/agendaWeekDays, 1)
	}
	return max(min(label, width-agendaWeekDays*day), 0), day
}

// agendaHead is the agenda's title: the ISO week shown, the selected day and
// the timezone the columns are cut in.
func (m *model) agendaHead(day time.Time) string {
	_, week := m.weekStart.In(m.loc).ISOWeek()
	return fmt.Sprintf("Agenda — semaine %d · %s %s · %s", week, state.WeekdayAbbr(day.Weekday()), day.Format("02/01"), m.loc.String())
}

// agendaCell is one cell of the agenda: the glyphs of the day's entries, at
// most agendaCellGlyphs then "+N" for the rest, each in the colour its entry
// takes (entryGlyphStyle) and padded to the day column's width. The selected
// cell's glyphs are reversed — a mark for an empty one — so the cell the
// cursor points at stands out while its runs keep their colour.
func agendaCell(entries []activityEntry, verdicts map[string]string, width int, selected bool) string {
	shown := entries
	rest := 0
	if len(shown) > agendaCellGlyphs {
		shown, rest = shown[:agendaCellGlyphs], len(shown)-agendaCellGlyphs
	}
	var b strings.Builder
	for _, e := range shown {
		style := entryGlyphStyle(e, verdicts)
		if selected {
			style = style.Reverse(true)
		}
		b.WriteString(style.Render(entryGlyph(e)))
	}
	switch {
	case rest > 0:
		b.WriteString(subtleStyle.Render(fmt.Sprintf("+%d", rest)))
	case selected && len(shown) == 0:
		b.WriteString(lipgloss.NewStyle().Reverse(true).Render(" "))
	}
	return cell(b.String(), width)
}

// agendaDaysHeader is the header line of the agenda's columns: the seven
// days of the week, today's in the accent colour.
func (m *model) agendaDaysHeader(from time.Time, label, dayW int) string {
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", label))
	now := m.now().In(m.loc)
	for d := 0; d < agendaWeekDays; d++ {
		day := from.AddDate(0, 0, d)
		text := cell(state.WeekdayAbbr(day.Weekday())+" "+day.Format("02"), dayW)
		if sameDay(day, now) {
			b.WriteString(selectedStyle.Render(text))
		} else {
			b.WriteString(subtleStyle.Render(text))
		}
	}
	return truncate(b.String(), m.width)
}

// agendaRow is one automation's line of the agenda: the cursor's mark, the
// schedule and the slug — dimmed for a disabled automation — then its seven
// day cells.
func (m *model) agendaRow(i int, a registry.Automation, timeline map[time.Time][]activityEntry, label, dayW int, from time.Time) string {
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
	text := truncate(marker+plain(" "+agendaRowLabel(a)), label)
	text += strings.Repeat(" ", max(label-lipgloss.Width(text), 0))
	var b strings.Builder
	b.WriteString(text)
	verdicts := m.verdictsFor(a.Slug)
	for d := 0; d < agendaWeekDays; d++ {
		day := from.AddDate(0, 0, d)
		b.WriteString(agendaCell(timeline[day], verdicts, dayW, i == m.cursor && d == m.dayCursor))
	}
	return truncate(b.String(), m.width)
}

// viewAgenda is the agenda: one ISO week, one row per automation, one
// column per day with today's in the accent colour, the cursor's row marked
// and its cell reversed; the warnings on top, the week's summary then the
// keys under the grid. The grid takes the height left once the header, the
// summary and the footer are laid out: more automations than rows show
// fewer of them, the cursor's row kept.
func viewAgenda(m *model) string {
	var b strings.Builder
	warnings, banner := m.warningLines(), m.clockBanner()
	for _, line := range warnings {
		b.WriteString(warningStyle.Render(truncate(line, m.width)) + "\n")
	}
	if banner != "" {
		b.WriteString(alertStyle.Render(truncate(banner, m.width)) + "\n")
	}
	from, _ := m.rangeSpan()
	label, dayW := agendaLayout(m.items, m.width)
	b.WriteString(titleStyle.Render(rule(m.agendaHead(m.selectedDay()), max(m.width-2, 20))) + "\n")
	b.WriteString(m.agendaDaysHeader(from, label, dayW) + "\n")

	// The timelines and the week's tally come before the rows: what the
	// height leaves out of the grid still counts.
	timelines := make([]map[time.Time][]activityEntry, len(m.items))
	var counts agendaCounts
	for i, a := range m.items {
		timelines[i] = m.activityOf(a)
		for d := 0; d < agendaWeekDays; d++ {
			for _, e := range timelines[i][from.AddDate(0, 0, d)] {
				counts.count(e)
			}
		}
	}
	footer := m.footer()
	top := len(warnings)
	if banner != "" {
		top++
	}
	// The lines left to the rows: the title, the day header and the summary
	// take three of them.
	rows := max(m.height-top-3-renderedLines(footer), 0)
	if len(m.items) == 0 && rows > 0 {
		b.WriteString(subtleStyle.Render(truncate("  aucune automatisation", m.width)) + "\n")
	}
	first := 0
	if rows > 0 && m.cursor >= rows {
		first = m.cursor - rows + 1
	}
	for i := first; i < len(m.items) && i < first+rows; i++ {
		b.WriteString(m.agendaRow(i, m.items[i], timelines[i], label, dayW, from) + "\n")
	}
	b.WriteString(truncate(counts.String(), m.width) + "\n")
	b.WriteString(footer)
	return b.String()
}
