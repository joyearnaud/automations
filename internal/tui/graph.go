package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
)

// chartBorderStyle draws the rounded borders of the graph's two charts in
// the divider colour, the same as the vertical border of the list pane.
var chartBorderStyle = lipgloss.NewStyle().Foreground(dividerColor)

// chartBlocks holds the lower block glyphs, from one eighth of a cell to a
// full cell: the top edge of a bar that ends inside a row takes the glyph of
// the fraction it fills.
const chartBlocks = "▁▂▃▄▅▆▇█"

// dayTally is one day's due-slot outcomes and recorded run durations: the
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

	DurCompleted   time.Duration
	DurFailed      time.Duration
	DurTimeout     time.Duration
	DurInterrupted time.Duration
	DurSkipped     time.Duration
	DurMissed      time.Duration
	DurRunning     time.Duration
	DurOther       time.Duration
	Total          time.Duration
	Runs           int // recorded runs with a positive duration
}

// tallyDays tallies timeline's days oldest first, one dayTally per day of
// the window, over the same due-slot rule as successRates: a pending slot is
// not due, a catch-up slot is due and still undecided, a slot past due with
// no run counts missed, and a disabled automation enumerates no slot. A
// day's durations sum every recorded run of its timeline — whichever slot it
// filled or none — and only runs with a positive duration feed the duration
// chart and its executions count.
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
					switch e.run.Status {
					case state.StatusCompleted:
						t.DurCompleted += d
					case state.StatusFailed:
						t.DurFailed += d
					case state.StatusTimeout:
						t.DurTimeout += d
					case state.StatusInterrupted:
						t.DurInterrupted += d
					case state.StatusSkippedPrecheck:
						t.DurSkipped += d
					case state.StatusMissed:
						t.DurMissed += d
					case state.StatusRunning:
						t.DurRunning += d
					default:
						t.DurOther += d
					}
				}
			}
			if !e.slot || e.kind == entryPending || e.at.After(now) {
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
				}
			case entryMissed:
				t.Missed++
			case entryCatchUp:
				t.CatchUp++
			}
		}
		tallies[i] = t
	}
	return tallies
}

// chartSegment is one block of a day's stacked bar: its weight and colour.
type chartSegment struct {
	weight float64
	color  lipgloss.Color
}

// successSegments is the day's bar in the success-rate chart, bottom to top:
// completed, failed, timeout, interrupted, missed, skipped, catch-up and
// running. A day without a due slot has none and draws blank.
func (t dayTally) successSegments() []chartSegment {
	var segs []chartSegment
	add := func(n int, c string) {
		if n > 0 {
			segs = append(segs, chartSegment{float64(n), lipgloss.Color(c)})
		}
	}
	add(t.Completed, colorGreen)
	add(t.Failed, colorRed)
	add(t.Timeout, colorOrange)
	add(t.Interrupted, colorYellow)
	add(t.Missed, colorGrey)
	add(t.Skipped, colorDimmed)
	add(t.CatchUp, colorBlue)
	add(t.Running, colorBlue)
	return segs
}

// durationSegments is the day's bar in the duration chart, bottom to top by
// status: completed, failed, timeout, interrupted, skipped, missed, running
// and any other. A missed run usually weighs nothing.
func (t dayTally) durationSegments() []chartSegment {
	var segs []chartSegment
	add := func(d time.Duration, c string) {
		if d > 0 {
			segs = append(segs, chartSegment{float64(d) / float64(time.Second), lipgloss.Color(c)})
		}
	}
	add(t.DurCompleted, colorGreen)
	add(t.DurFailed, colorRed)
	add(t.DurTimeout, colorOrange)
	add(t.DurInterrupted, colorYellow)
	add(t.DurSkipped, colorGrey)
	add(t.DurMissed, colorGrey)
	add(t.DurRunning, colorBlue)
	add(t.DurOther, colorDimmed)
	return segs
}

// successStats aggregates the window's due-slot outcomes for the success
// chart's stats line.
type successStats struct {
	Due       int
	Completed int
	Failed    int // failed and interrupted runs, as the agenda's échecs
	Timeout   int
	Missed    int
	Skipped   int
	Running   int
	Days      int // days with at least one due slot
}

// successSummary sums the window's tallies; a day without a due slot counts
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

// Percent is the rounded share of the window's due slots filled by a
// completed run; 0 when nothing was due.
func (s successStats) Percent() int {
	if s.Due == 0 {
		return 0
	}
	return int(math.Round(100 * float64(s.Completed) / float64(s.Due)))
}

// String renders the success chart's stats line in French: the rate and the
// days counted, then each non-zero category; "—" when no day had a due slot.
func (s successStats) String() string {
	if s.Due == 0 {
		return "réussite — · 0 j"
	}
	parts := []string{fmt.Sprintf("réussite %d %% · %d j", s.Percent(), s.Days)}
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
	add(s.Completed, "✓", "✓")
	add(s.Failed, "✗", "✗")
	add(s.Timeout, "⏱", "⏱")
	add(s.Missed, "manqué", "manqués")
	add(s.Skipped, "–", "–")
	if s.Running > 0 {
		parts = append(parts, fmt.Sprintf("%d en cours", s.Running))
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

// String renders the duration chart's stats line in French.
func (s durationStats) String() string {
	if s.Max == 0 {
		return "aucune durée"
	}
	runs := fmt.Sprintf("%d exécution", s.Runs)
	if s.Runs > 1 {
		runs += "s"
	}
	return fmt.Sprintf("durée max %s · moyenne %s · %s", runner.Delay(s.Max), runner.Delay(s.Average), runs)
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
// right padding, the percentage axis is five columns ("100%┤") and falls back
// to "┤" when the box is too narrow for it and all fourteen days; the days
// share what is left in columns of two-bar space when they fit, then two
// contiguous columns, then one. Two-column bars spend any slack on the gaps
// between days so the fourteen days fill the plot evenly.
func newChartGeometry(width int) chartGeometry {
	content := max(width-4, 0)
	axis := 5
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

// axisLabel is the y-axis label of row r of a plot plotH rows high: 100 %
// on the top row, 0 % on the bottom and 50 % halfway when there are at least
// three rows; the rows between keep just the tick, and a narrow box keeps
// only the tick everywhere.
func (g chartGeometry) axisLabel(r, plotH int) string {
	if g.axis < 5 {
		return subtleStyle.Render("┤")
	}
	label := "    "
	switch {
	case r == 0:
		label = "100%"
	case r == plotH-1:
		label = "  0%"
	case plotH >= 3 && r == max(plotH/2, 1) && r < plotH-1:
		label = " 50%"
	}
	return subtleStyle.Render(label + "┤")
}

// barCell is one day's cell on row r (0 at the top) of plotH: the bar's
// blocks fill the colour of the segment covering the cell, and the row
// where the bar's top edge falls takes the lower block of the fraction it
// fills. scale is the value a full-height bar stands for — the window's
// largest day for the duration chart, 0 for the success chart, where every
// day with a due slot fills its own height. A bar shorter than the row's
// bottom edge is blank.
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
// on a baseline under them and the bottom border. The stats line is drawn
// under the box by viewGraph, across the full terminal width, so it never
// fights the two side-by-side boxes for room.
func chartBox(title string, days [][]chartSegment, labels []string, selected, plotH, width int, scale float64) string {
	if width < 2 {
		return truncate(title, max(width, 0))
	}
	g := newChartGeometry(width)
	rows := barPlot(days, plotH, g, scale)
	lines := make([]string, 0, plotH+3)
	lines = append(lines, chartTop(title, width))
	for r := 0; r < plotH; r++ {
		lines = append(lines, boxLine(g.axisLabel(r, plotH)+rows[r], width))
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
// window's success sparkline, percentage and days counted; "—" when no day
// had a due slot. The line is clipped to the terminal.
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
	ratios, pct, days := m.successRates(a.Slug)
	var tail string
	if days == 0 {
		tail = subtleStyle.Render("—")
	} else {
		tail = subtleStyle.Render(sparkline(ratios)) + plain(fmt.Sprintf(" %d %% · %d j", pct, days))
	}
	return truncate(text+"  "+tail, m.width)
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
	title := state.WeekdayAbbr(day.Weekday()) + " " + day.Format("02") + " · " + a.Slug
	lines := []string{subtleStyle.Render(truncate(title, m.width))}
	if budget == 1 {
		return lines
	}
	return append(lines, m.graphDetail(entries, verdicts, budget-1)...)
}

// viewGraph is the graph: the fourteen days ending graphEnd, the selected
// automation's two stacked-bar charts — daily success rate by outcome, and
// daily total duration by status — over a compact list of every automation
// with its success sparkline, then the selected day's detail panel;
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
	var maxDuration float64
	for i := 0; i < graphDays; i++ {
		labels[i] = from.AddDate(0, 0, i).Format("02")
		successDays[i] = tallies[i].successSegments()
		durationDays[i] = tallies[i].durationSegments()
		for _, seg := range durationDays[i] {
			maxDuration = max(maxDuration, seg.weight)
		}
	}
	succStats, durStats := successSummary(tallies), durationSummary(tallies)
	successTitle := fmt.Sprintf("réussite / échec · %d j", graphDays)
	durationTitle := fmt.Sprintf("durée · %d j", graphDays)
	if side {
		// Both boxes need room for their borders, inner padding and the
		// full fourteen-day plot; the gap between them is only kept when
		// that fits, so at 100 columns the two boxes meet and each keeps
		// its inner padding.
		const minBoxWidth = 4 + 5 + graphDays*3 - 1
		gap := 0
		if m.width >= 2*minBoxWidth+1 {
			gap = 1
		}
		leftW := (m.width - gap) / 2
		rightW := m.width - gap - leftW
		left := chartBox(successTitle, successDays, labels, m.dayCursor, plot, leftW, 0)
		right := chartBox(durationTitle, durationDays, labels, m.dayCursor, plot, rightW, maxDuration)
		b.WriteString(joinBoxes(left, right, gap) + "\n")
		b.WriteString(truncate(succStats.String(), m.width) + "\n")
		b.WriteString(truncate(durStats.String(), m.width) + "\n")
	} else {
		b.WriteString(chartBox(successTitle, successDays, labels, m.dayCursor, plot, m.width, 0) + "\n")
		b.WriteString(truncate(succStats.String(), m.width) + "\n")
		b.WriteString(chartBox(durationTitle, durationDays, labels, m.dayCursor, plot, m.width, maxDuration) + "\n")
		b.WriteString(truncate(durStats.String(), m.width) + "\n")
	}

	if listRows > 0 {
		if len(m.items) == 0 {
			b.WriteString(subtleStyle.Render(truncate("  aucune automatisation", m.width)) + "\n")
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
