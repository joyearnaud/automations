package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/state"
)

// tallyDays tallies the window's due entries by outcome over the same rule as
// successRates — every recorded run counts, pending excluded, catch-up due
// but undecided, a slot past its window missed — and sums every recorded
// run's duration by status.
func TestTallyDays_countsOutcomesAndDurations(t *testing.T) {
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	now := day.AddDate(0, 0, 3).Add(10 * time.Hour)
	run := func(hour int, status string, seconds int) activityEntry {
		return activityEntry{
			at:   day.Add(time.Duration(hour) * time.Hour),
			kind: entryRun,
			slot: true,
			run:  state.RunMeta{Status: status, DurationSeconds: seconds},
		}
	}
	timeline := map[time.Time][]activityEntry{
		day: {
			run(13, state.StatusRunning, 10),
			run(9, state.StatusCompleted, 60),
			run(11, state.StatusTimeout, 120),
			// An unmatched manual run counts as one execution and adds its
			// duration.
			{at: day.Add(15 * time.Hour), kind: entryRun, run: state.RunMeta{Status: state.StatusCompleted, DurationSeconds: 7}},
			run(12, state.StatusInterrupted, 5),
			run(10, state.StatusFailed, 20),
			run(9, state.StatusSkippedPrecheck, 0),
			run(9, state.StatusMissed, 0),
		},
		day.AddDate(0, 0, 1): {
			{at: day.AddDate(0, 0, 1).Add(9 * time.Hour), kind: entryMissed, slot: true},
			{at: day.AddDate(0, 0, 1).Add(10 * time.Hour), kind: entryPending, slot: true},
			{at: day.AddDate(0, 0, 1).Add(11 * time.Hour), kind: entryCatchUp, slot: true},
			{at: day.AddDate(0, 0, 1).Add(12 * time.Hour), kind: entryCap},
		},
	}
	tallies := tallyDays(timeline, day, 3, now)
	first := tallies[0]
	if first.Due != 8 {
		t.Errorf("first day due = %d, want 8", first.Due)
	}
	if first.Completed != 2 || first.Failed != 1 || first.Timeout != 1 || first.Interrupted != 1 ||
		first.Skipped != 1 || first.Missed != 1 || first.Running != 1 {
		t.Errorf("first day outcomes = %+v", first)
	}
	if first.Total != 222*time.Second || first.Runs != 6 {
		t.Errorf("first day total = %v, runs %d; want 222 s over 6 positive runs", first.Total, first.Runs)
	}
	// One duration segment per recorded run, oldest first, zero-duration
	// runs left out.
	wantRuns := []struct {
		d      time.Duration
		status string
	}{
		{60 * time.Second, state.StatusCompleted},
		{20 * time.Second, state.StatusFailed},
		{120 * time.Second, state.StatusTimeout},
		{5 * time.Second, state.StatusInterrupted},
		{10 * time.Second, state.StatusRunning},
		{7 * time.Second, state.StatusCompleted},
	}
	if len(first.Durations) != len(wantRuns) {
		t.Fatalf("first day durations = %+v, want %d runs", first.Durations, len(wantRuns))
	}
	for i, want := range wantRuns {
		if got := first.Durations[i]; got.duration != want.d || got.status != want.status {
			t.Errorf("run %d = %+v, want %v %s", i, got, want.d, want.status)
		}
	}
	second := tallies[1]
	if second.Due != 2 || second.Missed != 1 || second.CatchUp != 1 || second.Skipped != 0 {
		t.Errorf("second day tally = %+v; pending and cap are not due, catch-up is due", second)
	}
	if third := tallies[2]; third.Due != 0 {
		t.Errorf("empty day = %+v", third)
	}
	// A due run with an unknown status still weighs one dimmed unit.
	unknown := tallyDays(map[time.Time][]activityEntry{
		day: []activityEntry{{at: day.Add(9 * time.Hour), kind: entryRun, slot: true, run: state.RunMeta{Status: "weird", DurationSeconds: 3}}},
	}, day, 1, now)[0]
	if unknown.Due != 1 || unknown.Other != 1 {
		t.Errorf("unknown-status day = %+v, want one due entry counted as other", unknown)
	}
	if got := unknown.successSegments(); len(got) != 1 || got[0].color != lipgloss.Color(colorDimmed) || got[0].weight != 1 {
		t.Errorf("unknown-status segments = %+v, want one dimmed unit", got)
	}
	// The execution bar stacks failures at the bottom and successes at the
	// top, each due entry weighing one unit: the completed bucket holds both
	// the matched and the manual run.
	segs := first.successSegments()
	wantSegs := []struct {
		color  lipgloss.Color
		weight float64
	}{
		{lipgloss.Color(colorRed), 1}, {lipgloss.Color(colorOrange), 1}, {lipgloss.Color(colorYellow), 1},
		{lipgloss.Color(colorGrey), 1}, {lipgloss.Color(colorDimmed), 1}, {lipgloss.Color(colorBlue), 1},
		{lipgloss.Color(colorGreen), 2},
	}
	if len(segs) != len(wantSegs) {
		t.Fatalf("success segments = %+v, want %d", segs, len(wantSegs))
	}
	for i, want := range wantSegs {
		if segs[i].color != want.color || segs[i].weight != want.weight {
			t.Errorf("success segment %d = %+v, want weight %v in %s", i, segs[i], want.weight, want.color)
		}
	}
	// The duration bar keeps a segment per run, chronological bottom to top.
	durs := first.durationSegments()
	wantDurWeights := []float64{60, 20, 120, 5, 10, 7}
	wantDurColors := []lipgloss.Color{
		lipgloss.Color(colorGreen), lipgloss.Color(colorRed), lipgloss.Color(colorOrange),
		lipgloss.Color(colorYellow), lipgloss.Color(colorBlue), lipgloss.Color(colorGreen),
	}
	if len(durs) != len(wantDurWeights) {
		t.Fatalf("duration segments = %+v, want %d", durs, len(wantDurWeights))
	}
	for i, want := range wantDurWeights {
		if durs[i].weight != want || durs[i].color != wantDurColors[i] {
			t.Errorf("duration segment %d = %+v, want %v %s", i, durs[i], want, wantDurColors[i])
		}
	}
}

// axisDuration formats a compact duration for the duration chart's
// y-axis; countAxis and durationAxis carry the busiest day's value at the
// top, about half in the middle and 0 at the bottom.
func TestAxisDuration_compactLabels(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "0"},
		{500 * time.Millisecond, "<1s"},
		{30 * time.Second, "30s"},
		{12 * time.Minute, "12min"},
		{time.Hour, "1h"},
		{5*time.Hour + 24*time.Minute, "5h24"},
		{24 * time.Hour, "1d"},
		{30 * time.Hour, "1d6h"},
	}
	for _, tc := range cases {
		if got := axisDuration(i18n.English, tc.d); got != tc.want {
			t.Errorf("axisDuration(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
	if a := countAxis(5); a.top != "5" || a.mid != "3" || a.bottom != "0" || a.width() != 2 {
		t.Errorf("countAxis(5) = %+v width %d, want 5/3/0 in two columns", a, a.width())
	}
	if a := countAxis(1); a.top != "1" || a.mid != "" || a.bottom != "0" {
		t.Errorf("countAxis(1) = %+v, want no repeated middle label", a)
	}
	if a := countAxis(0); a.top != "0" || a.mid != "" || a.bottom != "0" {
		t.Errorf("countAxis(0) = %+v, want 0 at top and bottom", a)
	}
	if a := durationAxis(i18n.English, 5*time.Hour+24*time.Minute); a.top != "5h24" || a.mid != "2h42" || a.bottom != "0" || a.width() != 5 {
		t.Errorf("durationAxis(5h24) = %+v width %d, want 5h24/2h42/0 in five columns", a, a.width())
	}
	if a := durationAxis(i18n.English, time.Hour); a.top != "1h" || a.mid != "30min" || a.bottom != "0" || a.width() != 6 {
		t.Errorf("durationAxis(1h) = %+v width %d, want 1h/30min/0 in six columns", a, a.width())
	}
}

// successSummary counts the window's due slots and days, folds interrupted
// runs into failures and leaves pending slots out; its summary shows each
// non-zero category, pluralising missed.
func TestSuccessStats_summary(t *testing.T) {
	tallies := []dayTally{
		{Due: 4, Completed: 2, Failed: 1, Timeout: 1},
		{},
		{Due: 3, Completed: 1, Interrupted: 1, Missed: 1},
	}
	s := successSummary(tallies)
	if s.Days != 2 || s.Due != 7 || s.Completed != 3 || s.Failed != 2 || s.Timeout != 1 || s.Missed != 1 {
		t.Errorf("summary = %+v", s)
	}
	if got := s.Percent(); got != 43 {
		t.Errorf("Percent = %d, want 43", got)
	}
	if got := s.summary(i18n.English); got != "success 43 % · 2 d · 3 ✓ · 2 ✗ · 1 ⏱ · 1 missed" {
		t.Errorf("String = %q", got)
	}
	// Skipped runs and runs in flight show only when non-zero; missed is
	// plural past one and nothing due reads an em dash.
	one := successStats{Due: 2, Completed: 1, Skipped: 1, Days: 1}.summary(i18n.English)
	if one != "success 50 % · 1 d · 1 ✓ · 1 –" {
		t.Errorf("skipped: %q", one)
	}
	running := successStats{Due: 2, Completed: 2, Running: 1, Days: 1}.summary(i18n.English)
	if running != "success 100 % · 1 d · 2 ✓ · 1 running" {
		t.Errorf("running: %q", running)
	}
	plural := successStats{Due: 4, Missed: 4, Days: 1}.summary(i18n.English)
	if !strings.Contains(plural, "4 missed") || strings.Contains(plural, "✓") || strings.Contains(plural, "✗") {
		t.Errorf("plural missed: %q", plural)
	}
	if got := (successStats{}).summary(i18n.English); got != "success — · 0 d" {
		t.Errorf("nothing due: %q", got)
	}
}

// A day with one scheduled completed run and two manual completed runs
// counts three executions and a 100 % day; a manual failed run counts as
// failed, in red, and never as a miss.
func TestTallyDays_manualRunsCountAsExecutions(t *testing.T) {
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	now := day.AddDate(0, 0, 3)
	run := func(at time.Time, slot bool, seconds int, status string) activityEntry {
		return activityEntry{at: at, kind: entryRun, slot: slot, run: state.RunMeta{Status: status, DurationSeconds: seconds}}
	}
	timeline := map[time.Time][]activityEntry{
		day: {
			run(day.Add(9*time.Hour), true, 10, state.StatusCompleted),
			run(day.Add(10*time.Hour), false, 5, state.StatusCompleted),
			run(day.Add(11*time.Hour), false, 5, state.StatusCompleted),
		},
		day.AddDate(0, 0, 1): {
			run(day.AddDate(0, 0, 1).Add(10*time.Hour), false, 1, state.StatusFailed),
			{at: day.AddDate(0, 0, 1).Add(9 * time.Hour), kind: entryMissed, slot: true},
		},
	}
	tallies := tallyDays(timeline, day, 2, now)
	first := tallies[0]
	if first.Due != 3 || first.Completed != 3 {
		t.Errorf("manual completed day = %+v, want 3 due and 3 completed", first)
	}
	if got := successSummary([]dayTally{first}); got.Percent() != 100 || got.Completed != 3 || got.Due != 3 {
		t.Errorf("manual completed summary = %+v, want 100 %% over 3 executions", got)
	}
	if segs := first.successSegments(); len(segs) != 1 || segs[0].color != lipgloss.Color(colorGreen) || segs[0].weight != 3 {
		t.Errorf("manual completed segments = %+v, want three green units", segs)
	}
	second := tallies[1]
	if second.Due != 2 || second.Failed != 1 || second.Missed != 1 {
		t.Errorf("manual failed day = %+v, want 2 due, 1 failed and 1 missed", second)
	}
	if segs := second.successSegments(); len(segs) != 2 ||
		segs[0].color != lipgloss.Color(colorRed) || segs[1].color != lipgloss.Color(colorGrey) {
		t.Errorf("manual failed segments = %+v, want a red failure above the missed slot", segs)
	}
}

// durationSummary reports the busiest day, the average over the days that
// recorded a duration and the number of such runs; its summary uses
// i18n.Delay's units and says no duration without one.
func TestDurationStats_summary(t *testing.T) {
	tallies := []dayTally{
		{Total: 3600 * time.Second, Runs: 1},
		{},
		{Total: 600 * time.Second, Runs: 2},
	}
	s := durationSummary(tallies)
	if s.Max != time.Hour || s.ActiveDays != 2 || s.Runs != 3 {
		t.Errorf("duration summary = %+v", s)
	}
	if s.Average != 35*time.Minute {
		t.Errorf("Average = %v, want 35 min", s.Average)
	}
	if got := s.summary(i18n.English); got != "longest 1 h · average 35 min · 3 runs" {
		t.Errorf("String = %q", got)
	}
	if got := (durationStats{Max: time.Second, Average: time.Second, Runs: 1}).summary(i18n.English); got != "longest 1 s · average 1 s · 1 run" {
		t.Errorf("singular: %q", got)
	}
	if got := (durationSummary([]dayTally{{}})).summary(i18n.English); got != "no duration" {
		t.Errorf("no duration: %q", got)
	}
}

// A success bar fills its day's full height with its stacking order bottom
// to top, and a duration bar fills its share of the window's largest day,
// ending in a lower block on the row of its top edge; a day without a
// segment stays blank.
func TestBarCell_stacksAndScales(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	segs := []chartSegment{{1, lipgloss.Color(colorGreen)}, {1, lipgloss.Color(colorGrey)}}
	// Each day is its own full scale: the top row is the missed half, the
	// bottom row the completed half.
	if got := barCell(segs, 2, 0, 2, 0); got != "\x1b[90m██\x1b[0m" {
		t.Errorf("top cell = %q, want the grey missed bar", got)
	}
	if got := barCell(segs, 2, 1, 2, 0); got != "\x1b[92m██\x1b[0m" {
		t.Errorf("bottom cell = %q, want the green completed bar", got)
	}
	if got := Strip(barCell(nil, 2, 0, 2, 0)); got != "  " {
		t.Errorf("blank day = %q, want two spaces", got)
	}
	// Scaled against a full height of 4: a value of 1 fills half the bottom
	// row (▄) and leaves the rows above blank.
	quarter := []chartSegment{{1, lipgloss.Color(colorGreen)}}
	if got := Strip(barCell(quarter, 2, 1, 1, 4)); got != "▄" {
		t.Errorf("scaled bottom cell = %q, want ▄", got)
	}
	if got := Strip(barCell(quarter, 2, 0, 1, 4)); got != " " {
		t.Errorf("scaled top cell = %q, want blank", got)
	}
	// A bar taller than the scale is clamped to the full height.
	full := []chartSegment{{8, lipgloss.Color(colorGreen)}}
	if got := Strip(barCell(full, 2, 0, 1, 4)); got != "█" {
		t.Errorf("clamped cell = %q, want █", got)
	}
}

// The execution chart's bars are as tall as the day's due count relative to
// the busiest day, with failures at the bottom and successes on top: one
// block per execution when the plot gives each execution a row.
func TestSuccessSegments_scaleByExecutionCountWithFailuresAtBottom(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	// Two failed runs and one completed on the busiest day's scale of five,
	// on a five-row plot: the bottom two rows are red, the third green and
	// the top two blank.
	day := dayTally{Failed: 2, Completed: 1}.successSegments()
	const plotH = 5
	for _, r := range []int{4, 3} {
		if got := barCell(day, plotH, r, 1, 5); got != "\x1b[91m█\x1b[0m" {
			t.Errorf("row %d = %q, want a red failed block", r, got)
		}
	}
	if got := barCell(day, plotH, 2, 1, 5); got != "\x1b[92m█\x1b[0m" {
		t.Errorf("row 2 = %q, want a green completed block", got)
	}
	if got := Strip(barCell(day, plotH, 1, 1, 5)); got != " " {
		t.Errorf("row 1 = %q, want blank above the bar", got)
	}
	// A day with five due entries fills the own scale completely.
	full := dayTally{Failed: 1, Completed: 4}.successSegments()
	if got := Strip(barCell(full, plotH, 0, 1, 5)); got != "█" {
		t.Errorf("full day top = %q, want █", got)
	}
	if got := barCell(full, plotH, 4, 1, 5); got != "\x1b[91m█\x1b[0m" {
		t.Errorf("full day bottom = %q, want the failed block at the bottom", got)
	}
}

// The graph draws two rounded boxes with their titles in the top border:
// side by side from 100 columns, stacked under it, with the success rate
// and duration stats under the boxes, the compact list and the selected
// day's detail panel.
func TestViewGraph_boxesStatsListAndDetail(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	m := newAgendaTestModel(t)
	m.Update(press('g'))
	m.width, m.height = 100, 24
	m.resize()
	raw := viewGraph(m)
	s := Strip(raw)
	for _, want := range []string{
		"╭─ success / failure · 14 d ", "╭─ duration · 14 d ",
		"│ 1┤", "1min┤", "30s┤", "0┤", "└27 28 29 30 01 02 03 04 05 06 07 08 09",
		"success 15 % · 13 d · 2 ✓ · 1 ✗ · 10 missed",
		"longest 1 min · average 1 min · 3 runs",
		"▌ backup    15 % · 13 d",
		"  inventory  0 % · 2 d",
		"  status    40 % · 10 d",
		"Thu 10 · backup",
		"23:00 · waiting",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("graph lacks %q:\n%s", want, s)
		}
	}
	// The compact list carries no sparkline blocks, and its percentage column
	// is right-aligned so every row's % and days label line up.
	percentAt := -1
	for _, slug := range []string{"backup", "inventory", "status"} {
		line := Strip(rawLineContaining(raw, " "+slug))
		if strings.ContainsAny(line, "▁▂▃▄▅▆▇█") {
			t.Errorf("compact list row %q still carries block glyphs", line)
		}
		at := strings.Index(line, "% · ")
		if at < 0 {
			t.Errorf("compact list row %q lacks a percentage and days label", line)
		} else if col := lipgloss.Width(line[:at]); percentAt < 0 {
			percentAt = col
		} else if col != percentAt {
			t.Errorf("compact list row %q has %% at column %d, want %d:\n%s", line, col, percentAt, s)
		}
	}
	// At 100 columns the two box titles share one line; at 80 they stack.
	lines := strings.Split(s, "\n")
	if !strings.Contains(lines[1], "success / failure") || !strings.Contains(lines[1], "duration · 14 d") {
		t.Errorf("the charts are not side by side at 100 columns:\n%s", s)
	}
	// Six plot rows stand between the success top border and the baseline:
	// the title, the box's rows and the stats lines fit 100x24 with room
	// for the list and two lines of detail.
	plotRows := 0
	for _, line := range lines[2:] {
		if strings.Contains(line, "└27") {
			break
		}
		if strings.Contains(line, "┤") {
			plotRows++
		}
	}
	if plotRows != 6 {
		t.Errorf("plot rows at 100x24 = %d, want 6:\n%s", plotRows, s)
	}

	m.width, m.height = 80, 24
	m.resize()
	stacked := strings.Split(Strip(viewGraph(m)), "\n")
	if strings.Contains(stacked[1], "duration · 14 d") || !strings.Contains(stacked[1], "success / failure") {
		t.Errorf("the charts are not stacked at 80 columns:\n%s", strings.Join(stacked, "\n"))
	}

	// Moving the day cursor moves the accent label to the selected day.
	m.width, m.height = 100, 24
	m.resize()
	m.Update(key(tea.KeyLeft))
	raw = viewGraph(m)
	if !strings.Contains(raw, "\x1b[38;5;212m09\x1b[0m") || !strings.Contains(Strip(raw), "Wed 09 · backup") {
		t.Errorf("the selected day's label or detail title did not move with the cursor:\n%s", Strip(raw))
	}
}

// A disabled automation's compact list line shows its slug dimmed and an em
// dash in the percentage column, and an empty registry still draws the two
// empty boxes and says there is no automation.
func TestViewGraph_disabledAndEmptyRegistry(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	a := wikiAutomation()
	a.Enabled = false
	m := activityFixtureModel(t, a, nil, nil, time.Date(2026, 12, 10, 10, 7, 0, 0, paris))
	m.openGraph()
	raw := viewGraph(m)
	if line := rawLineContaining(raw, " wiki"); !strings.Contains(line, "\x1b[38;5;241m wiki\x1b[0m") || Strip(line) != "▌ wiki    —" || strings.ContainsAny(Strip(line), "▁▂▃▄▅▆▇█") {
		t.Errorf("disabled row = %q, want a dimmed slug and an em dash in the percentage column", line)
	}
	if s := Strip(raw); !strings.Contains(s, "success — · 0 d") || !strings.Contains(s, "no duration") {
		t.Errorf("a disabled automation's charts are not empty:\n%s", s)
	}

	empty := newModelWith(nil, state.RunMeta{}, TickInfo{}, false, i18n.English)
	empty.loc = paris
	empty.now = func() time.Time { return time.Date(2026, 12, 10, 10, 7, 0, 0, paris) }
	empty.width, empty.height = 100, 24
	empty.resize()
	empty.mode = modeGraph
	empty.resetGraph()
	s := Strip(viewGraph(empty))
	for _, want := range []string{"success / failure · 14 d", "duration · 14 d", "no automations"} {
		if !strings.Contains(s, want) {
			t.Errorf("empty graph lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "Thu 10 ·") {
		t.Errorf("empty graph shows a detail panel:\n%s", s)
	}
}

// newChartGeometry spends a box's spare columns on the gaps between days so
// fourteen two-column bars fill the plot, spreading the remainder evenly and
// keeping every gap at least one column wide.
func TestNewChartGeometry_fillsThePlotWithGaps(t *testing.T) {
	for _, width := range []int{50, 58, 60, 80} {
		g := newChartGeometry(width, 5)
		content := width - 4
		used := g.axis + graphDays*g.bar
		minGap, maxGap := graphDays, 0
		for i := 1; i < graphDays; i++ {
			gap := g.gapBefore(i)
			used += gap
			minGap, maxGap = min(minGap, gap), max(maxGap, gap)
		}
		if g.bar != 2 || used != content {
			t.Errorf("width %d: geometry %+v uses %d columns, want content %d", width, g, used, content)
		}
		if minGap < 1 || maxGap-minGap > 1 {
			t.Errorf("width %d: gaps range %d..%d, want even gaps of at least one column", width, minGap, maxGap)
		}
	}
	g := newChartGeometry(60, 5)
	if g.gapBefore(1) != 1 && g.gapBefore(1) != 2 {
		t.Errorf("width 60: gap = %d, want the slack spent on gaps", g.gapBefore(1))
	}
	// A wider duration axis shifts the threshold: 52 columns still fit
	// two-column bars with one-column gaps, 50 fall back to contiguous bars.
	if g := newChartGeometry(52, 6); g.axis != 6 || g.bar != 2 || g.gapBefore(1) == 0 {
		t.Errorf("width 52 axis 6: geometry %+v, want two-column bars with gaps", g)
	}
	if g := newChartGeometry(50, 6); g.axis != 6 || g.bar != 2 || g.gapBefore(1) != 0 {
		t.Errorf("width 50 axis 6: geometry %+v, want two contiguous columns", g)
	}
}

// A one-line detail budget keeps the day's first entry and appends the
// count of the entries it leaves out, singular when one is left.
func TestGraphDetail_oneLineShowsFirstEntryAndOthersCount(t *testing.T) {
	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	var runs []state.RunMeta
	for _, minute := range []int{0, 5, 10} {
		runs = append(runs, demoRun(a, time.Date(2026, 12, 7, 9, minute, 0, 0, paris), 1, state.StatusCompleted, 0, ""))
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.openGraph()
	for i := 0; i < 3; i++ {
		m.Update(key(tea.KeyLeft))
	}
	entries := m.selectedCellEntries()
	lines := m.graphDetail(entries, m.verdictsFor(a.Slug), 1)
	if one := Strip(strings.Join(lines, "\n")); len(lines) != 1 || !strings.Contains(one, "09:00 ✓ completed") || !strings.Contains(one, " · … 2 others") {
		t.Errorf("one-line detail = %q, want the day's first entry with its others count", one)
	}
	lines = m.graphDetail(entries[:2], m.verdictsFor(a.Slug), 1)
	if one := Strip(strings.Join(lines, "\n")); len(lines) != 1 || !strings.Contains(one, " · … 1 other") || strings.Contains(one, "others") {
		t.Errorf("singular one-line detail = %q, want … 1 other", Strip(strings.Join(lines, "\n")))
	}
}

// At 80x24 the graph's detail panel of a five-entry day shows its first entry
// and the count of the entries left out.
func TestViewGraph_detailCountsOthersAt80x24(t *testing.T) {
	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	var runs []state.RunMeta
	for _, minute := range []int{0, 5, 10, 15, 20} {
		runs = append(runs, demoRun(a, time.Date(2026, 12, 7, 9, minute, 0, 0, paris), 1, state.StatusCompleted, 0, ""))
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.width, m.height = 80, 24
	m.resize()
	m.openGraph()
	for i := 0; i < 3; i++ {
		m.Update(key(tea.KeyLeft))
	}
	s := Strip(viewGraph(m))
	for _, want := range []string{"Mon 07 · wiki", "09:00 ✓ completed", "… 4 others"} {
		if !strings.Contains(s, want) {
			t.Errorf("80x24 graph detail lacks %q:\n%s", want, s)
		}
	}
}

// The execution chart's y-axis shows real daily counts scaled to the
// busiest day: an hourly schedule fills twenty-four due entries on past
// days, so the axis reads 24, 12 and 0.
func TestViewGraph_executionAxisCounts(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	a := wikiAutomation()
	a.Schedule = "hourly"
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	m := activityFixtureModel(t, a, nil, nil, now)
	m.openGraph()
	m.width, m.height = 120, 40
	m.resize()
	s := Strip(viewGraph(m))
	for _, want := range []string{"24┤", "12┤", "0┤"} {
		if !strings.Contains(s, want) {
			t.Errorf("execution axis lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "100%") || strings.Contains(s, "50%") {
		t.Errorf("the charts kept the percentage axis:\n%s", s)
	}
}

// The duration chart labels its y-axis in real durations and stacks one
// segment per execution: three runs of 10, 5 and 20 minutes on the same day
// draw green, red and orange segments against a 35min axis.
func TestViewGraph_durationSegmentsPerRunAndDurationAxis(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	a := wikiAutomation()
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	manual := func(start time.Time, seconds int, status string) state.RunMeta {
		r := demoRun(a, start, seconds, status, 0, "")
		r.Trigger = state.TriggerManual
		return r
	}
	runs := []state.RunMeta{
		manual(day.Add(10*time.Hour), 600, state.StatusCompleted),
		manual(day.Add(11*time.Hour), 300, state.StatusFailed),
		manual(day.Add(12*time.Hour), 1200, state.StatusTimeout),
	}
	m := activityFixtureModel(t, a, runs, nil, now)
	m.openGraph()
	m.width, m.height = 120, 40
	m.resize()
	raw, s := viewGraph(m), Strip(viewGraph(m))
	for _, want := range []string{"35min┤", "17min┤"} {
		if !strings.Contains(s, want) {
			t.Errorf("duration axis lacks %q:\n%s", want, s)
		}
	}
	// Both charts show the day's three manual runs: one unit per run in the
	// execution chart, one duration segment each in the duration chart.
	for _, color := range []string{"\x1b[92m", "\x1b[91m", "\x1b[38;5;214m"} {
		if !strings.Contains(raw, color) {
			t.Errorf("the charts lack a %q run:\n%s", color, s)
		}
	}
}
