package tui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// chartBorderStyle draws the rounded borders of the graph's two charts in
// the divider colour, the same as the vertical border of the list pane.
var chartBorderStyle = lipgloss.NewStyle().Foreground(dividerColor)

// chartBlocks holds the lower block glyphs, from one eighth of a cell to a
// full cell: the top edge of a bar that ends inside a row takes the glyph of
// the fraction it fills.
const chartBlocks = "▁▂▃▄▅▆▇█"

// runDuration is one recorded run with a positive duration, kept apart so
// the duration chart draws one segment per execution, oldest first.
type runDuration struct {
	at       time.Time
	duration time.Duration
	status   string
}

// dayTally is one day's due-entry outcomes and recorded run durations: the
// facts the graph's two charts and their stats lines are drawn from.
type dayTally struct {
	Due         int
	Completed   int
	Failed      int
	Timeout     int
	Interrupted int
	Missed      int
	Skipped     int
	Running     int
	CatchUp     int
	Other       int // due runs with an unknown or empty status

	Durations []runDuration
	Total     time.Duration
	Runs      int // recorded runs with a positive duration
}

// tallyDays tallies timeline's days oldest first, one dayTally per day of
// the window, over the same dueEntry rule as successRates: every recorded run
// counts as one execution, matched to a slot or not, a catch-up slot is due
// and still undecided, a slot past due with no run counts missed, a pending
// slot is not due, and the cap marker stays out. A day's durations sum every
// recorded run of its timeline — whichever slot it filled or none — and only
// runs with a positive duration feed the duration chart and its executions
// count.
func tallyDays(timeline map[time.Time][]activityEntry, from time.Time, days int, now time.Time) []dayTally {
	tallies := make([]dayTally, days)
	for i := 0; i < days; i++ {
		var t dayTally
		for _, e := range timeline[from.AddDate(0, 0, i)] {
			if e.kind == entryRun {
				d := time.Duration(e.run.DurationSeconds) * time.Second
				t.Total += d
				if d > 0 {
					t.Runs++
					t.Durations = append(t.Durations, runDuration{at: e.at, duration: d, status: e.run.Status})
				}
			}
			if !dueEntry(e, now) {
				continue
			}
			t.Due++
			switch e.kind {
			case entryRun:
				switch e.run.Status {
				case state.StatusCompleted:
					t.Completed++
				case state.StatusFailed:
					t.Failed++
				case state.StatusTimeout:
					t.Timeout++
				case state.StatusInterrupted:
					t.Interrupted++
				case state.StatusMissed:
					t.Missed++
				case state.StatusSkippedPrecheck:
					t.Skipped++
				case state.StatusRunning:
					t.Running++
				default:
					t.Other++
				}
			case entryMissed:
				t.Missed++
			case entryCatchUp:
				t.CatchUp++
			}
		}
		sort.SliceStable(t.Durations, func(a, b int) bool {
			return t.Durations[a].at.Before(t.Durations[b].at)
		})
		tallies[i] = t
	}
	return tallies
}

// chartSegment is one block of a day's stacked bar: its weight and colour.
type chartSegment struct {
	weight float64
	color  lipgloss.Color
}

// successSegments is the day's bar in the execution chart, bottom to top:
// failed, timeout, interrupted, missed, skipped, unknown status, catch-up,
// running and completed — failures at the bottom, successes at the top.
// Each due entry weighs one unit, so the bar's total is the day's due-entry
// count. A day without a due entry has none and draws blank.
func (t dayTally) successSegments() []chartSegment {
	var segs []chartSegment
	add := func(n int, c string) {
		if n > 0 {
			segs = append(segs, chartSegment{float64(n), lipgloss.Color(c)})
		}
	}
	add(t.Failed, colorRed)
	add(t.Timeout, colorOrange)
	add(t.Interrupted, colorYellow)
	add(t.Missed, colorGrey)
	add(t.Skipped, colorDimmed)
	add(t.Other, colorDimmed)
	add(t.CatchUp, colorBlue)
	add(t.Running, colorBlue)
	add(t.Completed, colorGreen)
	return segs
}

// durationSegments is the day's bar in the duration chart: one segment per
// recorded run with a positive duration, oldest at the bottom, coloured by
// the run's status. Zero-duration runs contribute no visible segment.
func (t dayTally) durationSegments() []chartSegment {
	segs := make([]chartSegment, 0, len(t.Durations))
	for _, r := range t.Durations {
		if r.duration > 0 {
			segs = append(segs, chartSegment{float64(r.duration) / float64(time.Second), StatusColor(r.status)})
		}
	}
	return segs
}

// successStats aggregates the window's due-entry outcomes for the success
// chart's stats line.
type successStats struct {
	Due       int
	Completed int
	Failed    int // failed and interrupted runs, as the agenda's failures
	Timeout   int
	Missed    int
	Skipped   int
	Running   int
	Days      int // days with at least one due entry
}

// successSummary sums the window's tallies; a day without a due entry counts
// no day and no outcome.
func successSummary(tallies []dayTally) successStats {
	var s successStats
	for _, t := range tallies {
		if t.Due == 0 {
			continue
		}
		s.Days++
		s.Due += t.Due
		s.Completed += t.Completed
		s.Failed += t.Failed + t.Interrupted
		s.Timeout += t.Timeout
		s.Missed += t.Missed
		s.Skipped += t.Skipped
		s.Running += t.Running
	}
	return s
}

// Percent is the rounded share of the window's due entries filled by a
// completed run; 0 when nothing was due.
func (s successStats) Percent() int {
	if s.Due == 0 {
		return 0
	}
	return int(math.Round(100 * float64(s.Completed) / float64(s.Due)))
}

// summary renders the success chart's stats line in lang: the rate and the
// days counted, then each non-zero category; "—" when no day had a due
// entry.
func (s successStats) summary(lang i18n.Language) string {
	if s.Due == 0 {
		return i18n.T(lang, "tui.graph.successNone")
	}
	parts := []string{i18n.T(lang, "tui.graph.success", s.Percent(), s.Days)}
	add := func(n int, text string) {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, text))
		}
	}
	add(s.Completed, "✓")
	add(s.Failed, "✗")
	add(s.Timeout, "⏱")
	if s.Missed > 0 {
		parts = append(parts, i18n.Count(lang, s.Missed, "tui.agenda.missed"))
	}
	add(s.Skipped, "–")
	if s.Running > 0 {
		parts = append(parts, i18n.Count(lang, s.Running, "tui.agenda.running"))
	}
	return strings.Join(parts, " · ")
}

// durationStats aggregates the window's daily duration bars: the busiest
// day, the average over the days that recorded a duration and the number of
// runs that recorded one.
type durationStats struct {
	Max, Average time.Duration
	Runs         int
	ActiveDays   int // days with a positive total duration
}

// durationSummary sums the window's tallies.
func durationSummary(tallies []dayTally) durationStats {
	var s durationStats
	var total time.Duration
	for _, t := range tallies {
		s.Max = max(s.Max, t.Total)
		total += t.Total
		s.Runs += t.Runs
		if t.Total > 0 {
			s.ActiveDays++
		}
	}
	if s.ActiveDays > 0 {
		s.Average = total / time.Duration(s.ActiveDays)
	}
	return s
}

// summary renders the duration chart's stats line in lang.
func (s durationStats) summary(lang i18n.Language) string {
	if s.Max == 0 {
		return i18n.T(lang, "tui.graph.noDuration")
	}
	return i18n.T(lang, "tui.graph.duration", i18n.Delay(lang, s.Max), i18n.Delay(lang, s.Average), i18n.Count(lang, s.Runs, "tui.graph.runs"))
}

// axisDuration formats d compactly for a chart's y-axis: 30s, 12min, 1h,
// 5h24, 1d or 1d6h, the day unit being the language's. Sub-second durations
// read "<1s".
func axisDuration(lang i18n.Language, d time.Duration) string {
	switch {
	case d <= 0:
		return "0"
	case d < time.Second:
		return "<1s"
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dmin", int(d/time.Minute))
	case d < 24*time.Hour:
		h, m := int(d/time.Hour), int(d%time.Hour/time.Minute)
		if m == 0 {
			return fmt.Sprintf("%dh", h)
		}
		return fmt.Sprintf("%dh%02d", h, m)
	default:
		days, h := int(d/(24*time.Hour)), int(d%(24*time.Hour)/time.Hour)
		if h == 0 {
			return fmt.Sprintf("%d%s", days, dayUnit(lang))
		}
		return fmt.Sprintf("%d%s%dh", days, dayUnit(lang), h)
	}
}

// dayLayout is the language's layout of a day of month (i18n.DateFormat).
func dayLayout(lang i18n.Language) string {
	_, layout, _ := i18n.DateFormat(lang)
	return layout
}

// dayUnit is the day unit of i18n.Delay in lang ("d" in English, "j" in
// French), read from the delay of one day: the axis labels a day as the
// delays do.
func dayUnit(lang i18n.Language) string {
	return strings.TrimLeft(i18n.Delay(lang, 24*time.Hour), "0123456789 ")
}

// chartAxis holds a chart's three y-axis labels: the window's largest day
// on the top row, about half of it in the middle and 0 at the bottom; an
// empty middle leaves that row with just the tick.
type chartAxis struct {
	top, mid, bottom string
}

// width is the axis column: the widest label plus the ┤ tick.
func (a chartAxis) width() int {
	w := max(lipgloss.Width(a.top), lipgloss.Width(a.mid), lipgloss.Width(a.bottom))
	return w + 1
}

// countAxis labels the execution chart with real day counts: the busiest
// day's due count at the top, its rounded half in the middle when it is
// distinct, and 0 at the bottom.
func countAxis(maxCount int) chartAxis {
	a := chartAxis{top: fmt.Sprintf("%d", maxCount), bottom: "0"}
	if mid := int(math.Round(float64(maxCount) / 2)); mid > 0 && mid < maxCount {
		a.mid = fmt.Sprintf("%d", mid)
	}
	return a
}

// durationAxis labels the duration chart in real durations: the busiest
// day's total, half of it and 0.
func durationAxis(lang i18n.Language, max time.Duration) chartAxis {
	a := chartAxis{top: axisDuration(lang, max), bottom: "0"}
	if mid := max / 2; mid > 0 {
		if label := axisDuration(lang, mid); label != a.top && label != a.bottom {
			a.mid = label
		}
	}
	return a
}

// chartGeometry is the horizontal layout of one chart box: the y-axis label
// column, the bar columns, and the gap before each day after the first.
type chartGeometry struct {
	axis int
	bar  int
	gaps []int // one column count per gap between days, oldest first
}

// gapBefore is the number of columns between day i-1 and day i, 0 when the
// days are contiguous or i is the first day.
func (g chartGeometry) gapBefore(i int) int {
	if i <= 0 || i-1 >= len(g.gaps) {
		return 0
	}
	return g.gaps[i-1]
}

// chartGeometry lays one box of width columns out: the box keeps a column of
// right padding, the y-axis takes axisWidth columns (label plus tick) and
// falls back to "┤" alone when the box is too narrow for it and all fourteen
// days; the days share what is left in columns of two-bar space when they
// fit, then two contiguous columns, then one. Two-column bars spend any
// slack on the gaps between days so the fourteen days fill the plot evenly.
func newChartGeometry(width, axisWidth int) chartGeometry {
	content := max(width-4, 0)
	axis := max(axisWidth, 1)
	if content-axis < graphDays {
		axis = 1
	}
	plot := max(content-axis, 0)
	switch {
	case plot >= graphDays*3-1:
		return fillChartGeometry(axis, 2, plot)
	case plot >= graphDays*2:
		return chartGeometry{axis: axis, bar: 2}
	}
	return chartGeometry{axis: axis, bar: 1}
}

// fillChartGeometry lays graphDays bars of bar columns across plot columns
// with gaps of at least one column between days, spreading the remainder
// columns across the gaps so the total fills plot exactly.
func fillChartGeometry(axis, bar, plot int) chartGeometry {
	gaps := make([]int, graphDays-1)
	free := plot - graphDays*bar
	base, rem := free/(graphDays-1), free%(graphDays-1)
	for i := range gaps {
		gaps[i] = base
		if extra := ((i+1)*rem)/(graphDays-1) - (i*rem)/(graphDays-1); extra > 0 {
			gaps[i]++
		}
	}
	return chartGeometry{axis: axis, bar: bar, gaps: gaps}
}

// axisLabel is the y-axis label of row r of a plot plotH rows high: the
// axis's top label on the first row, 0 on the bottom row and the middle
// label halfway when there are at least three rows; the rows between keep
// just the tick, and a narrow box keeps only the tick everywhere.
func (g chartGeometry) axisLabel(r, plotH int, axis chartAxis) string {
	if g.axis < 2 {
		return subtleStyle.Render("┤")
	}
	label := ""
	switch {
	case r == 0:
		label = axis.top
	case r == plotH-1:
		label = axis.bottom
	case plotH >= 3 && r == max(plotH/2, 1) && r < plotH-1:
		label = axis.mid
	}
	pad := strings.Repeat(" ", max(g.axis-1-lipgloss.Width(label), 0))
	return subtleStyle.Render(pad + label + "┤")
}

// barCell is one day's cell on row r (0 at the top) of plotH: the bar's
// blocks fill the colour of the segment covering the cell, and the row
// where the bar's top edge falls takes the lower block of the fraction it
// fills. scale is the value a full-height bar stands for — the busiest
// day's due count or total duration for the two charts; 0 means the bar's
// own total. A bar shorter than the row's bottom edge is blank.
func barCell(segs []chartSegment, plotH, r, bar int, scale float64) string {
	total := 0.0
	for _, s := range segs {
		total += s.weight
	}
	if total <= 0 || bar <= 0 {
		return strings.Repeat(" ", max(bar, 0))
	}
	if scale <= 0 {
		scale = total
	}
	height := min(total/scale, 1)
	lo := float64(plotH-r-1) / float64(plotH)
	hi := float64(plotH-r) / float64(plotH)
	if height <= lo {
		return strings.Repeat(" ", bar)
	}
	fraction := min((height-lo)*float64(plotH), 1)
	var glyph string
	if n := int(math.Round(fraction * 8)); n >= 8 {
		glyph = "█"
	} else if n <= 0 {
		return strings.Repeat(" ", bar)
	} else {
		glyph = string([]rune(chartBlocks)[n-1])
	}
	value := (lo + (min(height, hi)-lo)/2) * scale
	if height < hi { // the bar ends inside this row
		value = (lo*scale + total) / 2
	}
	color := segs[len(segs)-1].color
	cum := 0.0
	for _, s := range segs {
		cum += s.weight
		if value <= cum {
			color = s.color
			break
		}
	}
	return lipgloss.NewStyle().Foreground(color).Render(strings.Repeat(glyph, bar))
}

// barPlot draws days as plotH rows of stacked bars, oldest first, each day
// taking its pitch columns, rows top to bottom. scale is barCell's full
// height value.
func barPlot(days [][]chartSegment, plotH int, g chartGeometry, scale float64) []string {
	rows := make([]string, max(plotH, 0))
	for r := 0; r < plotH; r++ {
		var b strings.Builder
		for i, segs := range days {
			if i > 0 {
				b.WriteString(strings.Repeat(" ", g.gapBefore(i)))
			}
			b.WriteString(barCell(segs, plotH, r, g.bar, scale))
		}
		rows[r] = b.String()
	}
	return rows
}

// baseline is the day-number axis under a plot: "└" under the y-axis tick,
// then each day's number aligned under its bar, the selected day's label in
// the accent colour and the others dimmed. A one-column day shows the day
// without its leading zero.
func (g chartGeometry) baseline(labels []string, selected int) string {
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", max(g.axis-1, 0)))
	b.WriteString(subtleStyle.Render("└"))
	for i, label := range labels {
		if gap := g.gapBefore(i); gap > 0 {
			b.WriteString(strings.Repeat(" ", gap))
		}
		text := label
		if g.bar < 2 {
			text = strings.TrimLeft(label, "0")
			if text == "" {
				text = "0"
			}
		}
		text = cell(text, g.bar)
		if i == selected {
			b.WriteString(selectedStyle.Render(text))
		} else {
			b.WriteString(subtleStyle.Render(text))
		}
	}
	return b.String()
}

// chartTop is the top border of a chart box of width columns, with title
// embedded between dashes; a box too narrow for it drops the title.
func chartTop(title string, width int) string {
	if width < 2 {
		return ""
	}
	inner := width - 2
	maxTitle := inner - 4
	if maxTitle < 1 {
		return chartBorderStyle.Render("╭" + strings.Repeat("─", inner) + "╮")
	}
	title = truncate(title, maxTitle)
	rule := inner - 3 - lipgloss.Width(title)
	return chartBorderStyle.Render("╭─ ") + titleStyle.Render(title) +
		chartBorderStyle.Render(" "+strings.Repeat("─", max(rule, 0))+"╮")
}

// chartBottom is the bottom border of a chart box of width columns.
func chartBottom(width int) string {
	if width < 2 {
		return ""
	}
	return chartBorderStyle.Render("╰" + strings.Repeat("─", width-2) + "╯")
}

// boxLine is one content line of a chart box of width columns: the border,
// a space, the content clipped and padded to the inner width, another space so
// the content never touches the right border, and the border.
func boxLine(content string, width int) string {
	if width < 4 {
		return truncate(content, max(width, 0))
	}
	return chartBorderStyle.Render("│") + " " + cell(content, width-4) + " " + chartBorderStyle.Render("│")
}

// chartBox draws one chart box of width columns: the title in the top
// border, plotH rows of stacked bars for days oldest first, the day labels
// on a baseline under them and the bottom border. scale is the value a
// full-height bar stands for and axis labels the y-axis in real counts or
// durations. The stats line is drawn under the box by viewGraph, across the
// full terminal width, so it never fights the two side-by-side boxes for
// room.
func chartBox(title string, days [][]chartSegment, labels []string, selected, plotH, width int, scale float64, axis chartAxis) string {
	if width < 2 {
		return truncate(title, max(width, 0))
	}
	g := newChartGeometry(width, axis.width())
	rows := barPlot(days, plotH, g, scale)
	lines := make([]string, 0, plotH+3)
	lines = append(lines, chartTop(title, width))
	for r := 0; r < plotH; r++ {
		lines = append(lines, boxLine(g.axisLabel(r, plotH, axis)+rows[r], width))
	}
	lines = append(lines, boxLine(g.baseline(labels, selected), width))
	lines = append(lines, chartBottom(width))
	return strings.Join(lines, "\n")
}

// joinBoxes puts two same-height rendered boxes side by side with gap
// columns between them.
func joinBoxes(left, right string, gap int) string {
	l, r := strings.Split(left, "\n"), strings.Split(right, "\n")
	lines := make([]string, 0, max(len(l), len(r)))
	for i := 0; i < max(len(l), len(r)); i++ {
		var ll, rr string
		if i < len(l) {
			ll = l[i]
		}
		if i < len(r) {
			rr = r[i]
		}
		switch {
		case rr == "":
			lines = append(lines, ll)
		case ll == "":
			lines = append(lines, strings.Repeat(" ", gap)+rr)
		default:
			lines = append(lines, ll+strings.Repeat(" ", gap)+rr)
		}
	}
	return strings.Join(lines, "\n")
}

// chartBlockHeight is the number of lines the two charts take: one row of
// boxes side by side followed by the two full-width stats lines, or under
// that width each box followed by its own stats line. A box is two borders,
// plotH plot rows and one day-label baseline.
func chartBlockHeight(plotH int, side bool) int {
	if side {
		return plotH + 3 + 2
	}
	return 2*(plotH+3) + 2
}

// plotHeight is the largest plot no taller than want that leaves budget
// lines for the chart block.
func plotHeight(budget int, side bool, want int) int {
	if side {
		return min(budget-5, want)
	}
	return min((budget-8)/2, want)
}

// graphListRow is one automation's line of the graph's compact list: the
// cursor's mark, the slug — dimmed for a disabled automation — then the
// window's percentage right-aligned in a fixed five-column field and the
// days counted; an em dash in that field when no day had a due entry. The
// line is clipped to the terminal.
func (m *model) graphListRow(i int, a registry.Automation, slugW int) string {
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
	text := truncate(marker+plain(" "+a.Slug), slugW+2)
	text += strings.Repeat(" ", max(slugW+2-lipgloss.Width(text), 0))
	_, pct, days := m.successRates(a.Slug)
	if days == 0 {
		return truncate(text+subtleStyle.Render(fmt.Sprintf("%5s", "—")), m.width)
	}
	return truncate(text+plain(m.T("tui.graph.rate", pct, days)), m.width)
}

// graphDetailPanel is the selected-day detail panel: a title line naming
// the selected day and automation, then the day's entries in the graph's
// detail format, at most budget lines in all.
func (m *model) graphDetailPanel(entries []activityEntry, verdicts map[string]string, budget int) []string {
	if budget <= 0 {
		return nil
	}
	a := m.selected()
	if a.Slug == "" {
		return nil
	}
	day := m.selectedDay()
	title := i18n.WeekdayAbbr(m.lang, day.Weekday()) + " " + day.Format(dayLayout(m.lang)) + " · " + a.Slug
	lines := []string{subtleStyle.Render(truncate(title, m.width))}
	if budget == 1 {
		return lines
	}
	return append(lines, m.graphDetail(entries, verdicts, budget-1)...)
}

// viewGraph is the graph: the fourteen days ending graphEnd, the selected
// automation's two stacked-bar charts — daily executions by outcome scaled
// to the busiest day with failures at the bottom and successes on top, and
// daily durations with one segment per execution — over a compact list of
// every automation with its aligned percentage and days, then the selected
// day's detail panel;
// warnings on top, the status and keys under. The charts sit side by side
// from 100 columns and stack under it; the height budget shrinks the plots
// first, then the compact list, then the detail panel, and clips the whole
// view at the terminal's last line.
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
	b.WriteString(titleStyle.Render(rule(m.graphHead(from, to), max(m.width-2, 20))) + "\n")

	a := m.selected()
	tallies := tallyDays(m.activityOf(a), from, graphDays, m.now())
	footer := m.footer()
	top := len(warnings)
	if banner != "" {
		top++
	}
	avail := max(m.height-top-1-renderedLines(footer), 0)

	side := m.width >= stackedFrom
	listRows := min(len(m.items), 8)
	if len(m.items) == 0 {
		listRows = 1
	}
	detailMin := 2
	if a.Slug == "" {
		detailMin = 0
	}
	preferredPlot := min(max(m.height/4, 5), 10)
	plot := plotHeight(avail-listRows-detailMin, side, preferredPlot)
	if plot < 1 {
		// The plots are at their one-row floor: the compact list gives way
		// before the detail panel is dropped.
		listRows = min(listRows, max(avail-detailMin-chartBlockHeight(1, side), 0))
		plot = 1
	}
	detailBudget := max(avail-chartBlockHeight(plot, side)-listRows, 0)

	labels := make([]string, graphDays)
	successDays := make([][]chartSegment, graphDays)
	durationDays := make([][]chartSegment, graphDays)
	maxDue := 0
	for i := 0; i < graphDays; i++ {
		labels[i] = from.AddDate(0, 0, i).Format(dayLayout(m.lang))
		successDays[i] = tallies[i].successSegments()
		durationDays[i] = tallies[i].durationSegments()
		maxDue = max(maxDue, tallies[i].Due)
	}
	succStats, durStats := successSummary(tallies), durationSummary(tallies)
	maxDuration := float64(durStats.Max) / float64(time.Second)
	successAxis, durationChartAxis := countAxis(maxDue), durationAxis(m.lang, durStats.Max)
	successTitle := m.T("tui.graph.successTitle", graphDays)
	durationTitle := m.T("tui.graph.durationTitle", graphDays)
	if side {
		// Both boxes need room for their borders, inner padding, their own
		// y-axis and the full fourteen-day plot; the gap between them is
		// only kept when that fits, and spare columns go to the narrower
		// axis first so both plots keep their even gaps.
		minLeft := 4 + successAxis.width() + graphDays*3 - 1
		minRight := 4 + durationChartAxis.width() + graphDays*3 - 1
		gap := 0
		if m.width >= minLeft+minRight+1 {
			gap = 1
		}
		var leftW, rightW int
		if extra := m.width - gap - minLeft - minRight; extra >= 0 {
			leftW = minLeft + extra/2
			rightW = m.width - gap - leftW
		} else {
			leftW = (m.width - gap) / 2
			rightW = m.width - gap - leftW
		}
		left := chartBox(successTitle, successDays, labels, m.dayCursor, plot, leftW, float64(maxDue), successAxis)
		right := chartBox(durationTitle, durationDays, labels, m.dayCursor, plot, rightW, maxDuration, durationChartAxis)
		b.WriteString(joinBoxes(left, right, gap) + "\n")
		b.WriteString(truncate(succStats.summary(m.lang), m.width) + "\n")
		b.WriteString(truncate(durStats.summary(m.lang), m.width) + "\n")
	} else {
		b.WriteString(chartBox(successTitle, successDays, labels, m.dayCursor, plot, m.width, float64(maxDue), successAxis) + "\n")
		b.WriteString(truncate(succStats.summary(m.lang), m.width) + "\n")
		b.WriteString(chartBox(durationTitle, durationDays, labels, m.dayCursor, plot, m.width, maxDuration, durationChartAxis) + "\n")
		b.WriteString(truncate(durStats.summary(m.lang), m.width) + "\n")
	}

	if listRows > 0 {
		if len(m.items) == 0 {
			b.WriteString(subtleStyle.Render(truncate("  "+m.T("tui.noAutomations"), m.width)) + "\n")
		} else {
			slugW := 0
			for _, item := range m.items {
				slugW = max(slugW, lipgloss.Width(item.Slug))
			}
			slugW = min(slugW, 24)
			first := 0
			if m.cursor >= listRows {
				first = m.cursor - listRows + 1
			}
			for i := first; i < len(m.items) && i < first+listRows; i++ {
				b.WriteString(m.graphListRow(i, m.items[i], slugW) + "\n")
			}
		}
	}
	if detailBudget > 0 && a.Slug != "" {
		for _, line := range m.graphDetailPanel(m.selectedCellEntries(), m.verdictsFor(a.Slug), detailBudget) {
			b.WriteString(line + "\n")
		}
	}
	b.WriteString(footer)
	out := b.String()
	if m.height > 0 {
		if lines := strings.Split(out, "\n"); len(lines) > m.height {
			out = strings.Join(lines[:m.height], "\n")
		}
	}
	return out
}
