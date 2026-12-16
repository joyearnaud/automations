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
	var parts []string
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
	add(c.Due, "slot dû", "slots dus")
	add(c.Completed, "réussi", "réussis")
	add(c.Failed, "échec", "échecs")
	add(c.Missed, "manqué", "manqués")
	add(c.Skipped, "ignoré", "ignorés")
	if c.Running > 0 {
		parts = append(parts, fmt.Sprintf("%d en cours", c.Running))
	}
	if len(parts) == 0 {
		return "0 slot dû"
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

// loadRangeWarn reads the runs of the displayed range; what could not be
// read replaces the range warnings of the previous read.
func (m *model) loadRangeWarn() {
	m.rangeWarnings = m.loadRange()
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

// agendaRowLabel is the label of an automation's row in the agenda: its
// schedule and its slug.
func agendaRowLabel(a registry.Automation) string {
	return scheduleColumn(a) + " " + a.Slug
}

// graphRowLabel is the label of an automation's row in the graph: its slug
// alone, the fourteen columns leaving little room for the schedule.
func graphRowLabel(a registry.Automation) string { return a.Slug }

// activityLayout is the column layout the two activity views share: labelOf
// gives an automation's row label, the label column leaves room for the
// cursor's two columns, the longest label and the gap before the day cells,
// and the days day columns share the width left in equal parts, the label
// clipped first when the terminal is too narrow for days columns of three.
func activityLayout(items []registry.Automation, width, days int, labelOf func(registry.Automation) string) (label, day int) {
	longest := 0
	for _, a := range items {
		longest = max(longest, lipgloss.Width(labelOf(a)))
	}
	label = longest + 3
	day = max((width-label)/days, 3)
	if days*day > width {
		day = max(width/days, 1)
	}
	return max(min(label, width-days*day), 0), day
}

// locLabel names loc for the agenda's header: a pinned zone by its name,
// the machine's local zone by the abbreviation of now in it — time.Local
// prints "Local", which names no zone.
func locLabel(loc *time.Location, now time.Time) string {
	if loc != time.Local {
		return loc.String()
	}
	name, _ := now.In(loc).Zone()
	return name
}

// agendaHead is the agenda's title: the ISO week shown, the selected day and
// the timezone the columns are cut in.
func (m *model) agendaHead(day time.Time) string {
	_, week := m.weekStart.In(m.loc).ISOWeek()
	return fmt.Sprintf("Agenda — semaine %d · %s %s · %s", week, state.WeekdayAbbr(day.Weekday()), day.Format("02/01"), locLabel(m.loc, m.now()))
}

// agendaCell is one cell of the agenda: the glyphs of the day's entries, at
// most agendaCellGlyphs then "+N" for the rest, each in the colour its entry
// takes (entryGlyphStyle) and padded to the day column's width. The selected
// cell's glyphs and its "+N" count are reversed — a mark for an empty one —
// so the cell the cursor points at stands out while its runs keep their
// colour.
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
		more := subtleStyle
		if selected {
			more = more.Reverse(true)
		}
		b.WriteString(more.Render(fmt.Sprintf("+%d", rest)))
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
	label, dayW := activityLayout(m.items, m.width, agendaWeekDays, agendaRowLabel)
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
	// The lines left to the grid and the detail panel: the title, the day
	// header and the summary take three of them. The grid rows keep
	// precedence; the panel takes up to a third of what the rows leave, one
	// line at least when there is room.
	left := max(m.height-top-3-renderedLines(footer), 0)
	rows := len(m.items)
	if rows == 0 && left > 0 {
		rows = 1
	}
	rows = min(rows, left)
	rest := left - rows
	panel := 0
	if rest > 0 && m.selected().Slug != "" {
		panel = min(max(rest/3, 1), rest)
	}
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
	if panel > 0 {
		var entries []activityEntry
		if m.cursor < len(timelines) {
			entries = timelines[m.cursor][m.selectedDay()]
		}
		for _, line := range m.agendaDetail(entries, m.verdictsFor(m.selected().Slug), panel) {
			b.WriteString(line + "\n")
		}
	}
	b.WriteString(truncate(counts.String(), m.width) + "\n")
	b.WriteString(footer)
	// A terminal too short for the fixed lines clips at its last row rather
	// than drawing past it: the footer is the first line cut.
	out := b.String()
	if m.height > 0 {
		if lines := strings.Split(out, "\n"); len(lines) > m.height {
			out = strings.Join(lines[:m.height], "\n")
		}
	}
	return out
}

// selectedCellEntries is the selected automation's timeline on the selected
// day of the displayed range: what the graph's detail panel lists.
func (m *model) selectedCellEntries() []activityEntry {
	a := m.selected()
	if a.Slug == "" {
		return nil
	}
	return m.activityOf(a)[m.selectedDay()]
}

// successRates tallies the due slots of slug over the graph's window: ratios
// holds one completion ratio per day that had a due slot, oldest first — a
// day without one is left out — days counts those days, and pct is the
// rounded percentage of completed slots over all the window's due slots. A
// slot still to come is not due; a slot past due and unfilled counts as due
// and not completed. A slug the items do not hold, or that enumerates no
// slot, has none.
func (m *model) successRates(slug string) (ratios []float64, pct int, days int) {
	a, found := registry.Automation{}, false
	for _, item := range m.items {
		if item.Slug == slug {
			a, found = item, true
			break
		}
	}
	if !found {
		return nil, 0, 0
	}
	end := dayKey(m.graphEnd, m.loc)
	from, to := end.AddDate(0, 0, -(graphDays-1)), end.AddDate(0, 0, 1)
	now := m.now()
	timeline := activityDays(a, m.rangeRuns[slug], from, to, m.loc, now)
	due, completed := 0, 0
	for day := from; day.Before(to); day = day.AddDate(0, 0, 1) {
		dayDue, dayDone := 0, 0
		for _, e := range timeline[day] {
			if !e.slot || e.at.After(now) {
				continue
			}
			dayDue++
			if e.kind == entryRun && e.run.Status == state.StatusCompleted {
				dayDone++
			}
		}
		if dayDue == 0 {
			continue
		}
		ratios = append(ratios, float64(dayDone)/float64(dayDue))
		days++
		due += dayDue
		completed += dayDone
	}
	if due > 0 {
		pct = int(math.Round(100 * float64(completed) / float64(due)))
	}
	return ratios, pct, days
}

// graphSparkline is the success-rate line under the grid, for the selected
// automation over the window: the sparkline, the rounded percentage of
// completed slots and the number of days counted; "—" when no day had a due
// slot.
func (m *model) graphSparkline(slug string) string {
	ratios, pct, days := m.successRates(slug)
	if days == 0 {
		return fmt.Sprintf("réussite %d j : —", graphDays)
	}
	return fmt.Sprintf("réussite %d j : %s %d %% · %d j", graphDays, sparkline(ratios), pct, days)
}

// cellEntryLine is one line of the graph's detail panel: the entry's time in
// loc, its glyph in the colour it takes (entryGlyphStyle), then what it
// stands for — the French status of a run with its duration and the first
// line of its report when it has a signed verdict, manquée for a computed
// miss, en attente for a slot still pending or catching up, and the omitted
// slots of a capped day.
func cellEntryLine(e activityEntry, verdicts map[string]string, loc *time.Location) string {
	return cellEntryLineStyled(e, verdicts, loc, unstyled)
}

// cellEntryLineStyled is cellEntryLine with plain styling the text around the
// glyph and the verdict: the agenda's detail panel highlights the selected
// entry while its glyph and verdict keep their own colours. plain is unstyled
// for the graph's detail panel.
func cellEntryLineStyled(e activityEntry, verdicts map[string]string, loc *time.Location, plain func(string) string) string {
	head := plain(e.at.In(loc).Format("15:04")+" ") + entryGlyphStyle(e, verdicts).Render(entryGlyph(e)) + plain(" ")
	switch e.kind {
	case entryRun:
		label := plain(statusLabel(e.run.Status))
		if d := runDelay(e.run); d != "—" {
			label += plain(" · " + d)
		}
		if v := verdicts[e.run.ID]; v != "" {
			label += plain(" · ") + verdictStyle(v).Render(renderMarkdown(v, 0))
		}
		return head + label
	case entryMissed:
		return head + plain(statusLabel(state.StatusMissed))
	case entryPending, entryCatchUp:
		return head + plain("en attente")
	case entryCap:
		return head + plain("créneaux omis")
	}
	return head
}

// agendaDetail is the detail panel of the agenda's selected cell: a title
// line naming the selected day and automation, then the day's entries, one
// line each — the same lines as the graph's detail panel — at most budget
// lines in all, the last one counting the entries left out, or the line that
// says the day has none. With the panel focused the selected entry carries
// the cursor's mark and the highlight.
func (m *model) agendaDetail(entries []activityEntry, verdicts map[string]string, budget int) []string {
	if budget <= 0 {
		return nil
	}
	a := m.selected()
	if a.Slug == "" {
		return nil
	}
	day := m.selectedDay()
	title := state.WeekdayAbbr(day.Weekday()) + " " + day.Format("02") + " · " + a.Slug
	style := subtleStyle
	if m.agendaPanelFocus {
		style = selectedStyle
	}
	lines := []string{style.Render(truncate(title, m.width))}
	if budget == 1 {
		return lines
	}
	if len(entries) == 0 {
		return append(lines, subtleStyle.Render(truncate("aucune exécution ce jour", m.width)))
	}
	// The entries take the lines left after the title, the truncation line
	// counting as one of them.
	shown := min(len(entries), budget-1)
	if len(entries) > shown {
		shown--
	}
	// The window follows the selected entry while the panel has focus, so
	// the mark never leaves the panel's lines.
	first := 0
	if shown > 0 && m.agendaPanelFocus && m.agendaSel >= shown {
		first = m.agendaSel - shown + 1
	}
	if first+shown > len(entries) {
		first = len(entries) - shown
	}
	for i, e := range entries[first : first+shown] {
		plain, prefix := unstyled, ""
		if m.agendaPanelFocus {
			if first+i == m.agendaSel {
				plain, prefix = highlight, highlight("▌")+highlight(" ")
			} else {
				prefix = "  "
			}
		}
		lines = append(lines, truncate(prefix+cellEntryLineStyled(e, verdicts, m.loc, plain), m.width))
	}
	if rest := len(entries) - shown; rest > 0 {
		lines = append(lines, subtleStyle.Render(truncate(fmt.Sprintf("… %d autres", rest), m.width)))
	}
	return lines
}

// graphDetail is the detail panel of the selected cell: the day's entries,
// one line each, at most budget lines — the last one counting the entries
// left out — or the line that says the day has none.
func (m *model) graphDetail(entries []activityEntry, verdicts map[string]string, budget int) []string {
	if budget <= 0 {
		return nil
	}
	if len(entries) == 0 {
		return []string{subtleStyle.Render(truncate("aucune exécution ce jour", m.width))}
	}
	shown := min(len(entries), budget)
	if len(entries) > shown {
		// The panel's last line says how many entries it left out.
		shown--
	}
	lines := make([]string, 0, shown+1)
	for _, e := range entries[:shown] {
		lines = append(lines, truncate(cellEntryLine(e, verdicts, m.loc), m.width))
	}
	if rest := len(entries) - shown; rest > 0 {
		lines = append(lines, subtleStyle.Render(truncate(fmt.Sprintf("… %d autres", rest), m.width)))
	}
	return lines
}

// graphCell is one cell of the graph: the glyph of the day's last entry in
// the colour it takes (entryGlyphStyle) with "+N" for the other entries,
// compact, and blank for a day without entries. The selected cell's glyph
// and count are reversed — its blank, for an empty day — so the cell the
// cursor points at stands out while the glyph keeps its colour.
func graphCell(entries []activityEntry, verdicts map[string]string, width int, selected bool) string {
	var b strings.Builder
	if len(entries) == 0 {
		if selected {
			b.WriteString(lipgloss.NewStyle().Reverse(true).Render(" "))
		}
		return cell(b.String(), width)
	}
	last := entries[len(entries)-1]
	style := entryGlyphStyle(last, verdicts)
	if selected {
		style = style.Reverse(true)
	}
	b.WriteString(style.Render(entryGlyph(last)))
	if rest := len(entries) - 1; rest > 0 {
		more := subtleStyle
		if selected {
			more = more.Reverse(true)
		}
		b.WriteString(more.Render(fmt.Sprintf("+%d", rest)))
	}
	return cell(b.String(), width)
}

// graphDaysHeader is the header line of the graph's columns: the day number
// of each of the fourteen days, today's in the accent colour.
func (m *model) graphDaysHeader(from time.Time, label, dayW int) string {
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", label))
	now := m.now().In(m.loc)
	for d := 0; d < graphDays; d++ {
		day := from.AddDate(0, 0, d)
		text := cell(day.Format("02"), dayW)
		if sameDay(day, now) {
			b.WriteString(selectedStyle.Render(text))
		} else {
			b.WriteString(subtleStyle.Render(text))
		}
	}
	return truncate(b.String(), m.width)
}

// graphRow is one automation's line of the graph: the cursor's mark and the
// slug — dimmed for a disabled automation — then its fourteen day cells.
func (m *model) graphRow(i int, a registry.Automation, timeline map[time.Time][]activityEntry, label, dayW int, from time.Time) string {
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
	text := truncate(marker+plain(" "+graphRowLabel(a)), label)
	text += strings.Repeat(" ", max(label-lipgloss.Width(text), 0))
	var b strings.Builder
	b.WriteString(text)
	verdicts := m.verdictsFor(a.Slug)
	for d := 0; d < graphDays; d++ {
		day := from.AddDate(0, 0, d)
		b.WriteString(graphCell(timeline[day], verdicts, dayW, i == m.cursor && d == m.dayCursor))
	}
	return truncate(b.String(), m.width)
}

// viewGraph is the graph: the fourteen days ending graphEnd, one row per
// automation, one column per day with today's day number in the accent
// colour, each cell the glyph of the day's last entry plus "+N" for the
// others; the cursor's row marked and its cell reversed. Under the grid, the
// selected automation's success rate over the window and the detail panel of
// the selected cell; the warnings on top, the status and keys under. The
// grid takes the height left once the header, the sparkline, the detail
// panel and the footer are laid out: more automations than rows show fewer
// of them, the cursor's row kept.
func viewGraph(m *model) string {
	var b strings.Builder
	warnings, banner := m.warningLines(), m.clockBanner()
	for _, line := range warnings {
		b.WriteString(warningStyle.Render(truncate(line, m.width)) + "\n")
	}
	if banner != "" {
		b.WriteString(alertStyle.Render(truncate(banner, m.width)) + "\n")
	}
	from, to := m.rangeSpan()
	b.WriteString(titleStyle.Render(rule(fmt.Sprintf("Graphe — %s → %s", from.Format("02/01"), to.AddDate(0, 0, -1).Format("02/01")), max(m.width-2, 20))) + "\n")
	label, dayW := activityLayout(m.items, m.width, graphDays, graphRowLabel)
	b.WriteString(m.graphDaysHeader(from, label, dayW) + "\n")

	// The timelines and the selected cell's entries come before the rows:
	// what the height leaves out of the grid still shows in the detail panel.
	timelines := make([]map[time.Time][]activityEntry, len(m.items))
	for i, a := range m.items {
		timelines[i] = m.activityOf(a)
	}
	footer := m.footer()
	top := len(warnings)
	if banner != "" {
		top++
	}
	// The lines left to the rows and the detail panel: the title, the day
	// header and the sparkline take three of them. The detail panel takes
	// at most half the lines left — one at least, and never more than are
	// left — and the rows take the rest.
	left := max(m.height-top-3-renderedLines(footer), 0)
	detail := m.graphDetail(m.selectedCellEntries(), m.verdictsFor(m.selected().Slug), min(max(left/2, 1), left))
	rows := max(left-len(detail), 0)
	if len(m.items) == 0 && rows > 0 {
		b.WriteString(subtleStyle.Render(truncate("  aucune automatisation", m.width)) + "\n")
		rows--
	}
	first := 0
	if rows > 0 && m.cursor >= rows {
		first = m.cursor - rows + 1
	}
	for i := first; i < len(m.items) && i < first+rows; i++ {
		b.WriteString(m.graphRow(i, m.items[i], timelines[i], label, dayW, from) + "\n")
	}
	b.WriteString(truncate(m.graphSparkline(m.selected().Slug), m.width) + "\n")
	for _, line := range detail {
		b.WriteString(line + "\n")
	}
	b.WriteString(footer)
	return b.String()
}
