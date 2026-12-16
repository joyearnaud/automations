package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/joyearnaud/automations/internal/state"
)

// tallyDays tallies the window's due slots by outcome over the agenda's
// matching rules — pending excluded, catch-up due but undecided, a slot past
// its window missed — and sums every recorded run's duration by status.
func TestTallyDays_countsOutcomesAndDurations(t *testing.T) {
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	now := day.AddDate(0, 0, 3).Add(10 * time.Hour)
	run := func(status string, seconds int) activityEntry {
		return activityEntry{
			at:   day.Add(9 * time.Hour),
			kind: entryRun,
			slot: true,
			run:  state.RunMeta{Status: status, DurationSeconds: seconds},
		}
	}
	timeline := map[time.Time][]activityEntry{
		day: {
			run(state.StatusCompleted, 60),
			run(state.StatusFailed, 20),
			run(state.StatusTimeout, 120),
			run(state.StatusInterrupted, 5),
			run(state.StatusSkippedPrecheck, 0),
			run(state.StatusMissed, 0),
			run(state.StatusRunning, 10),
			// An unmatched manual run adds its duration but no due slot.
			{at: day.Add(15 * time.Hour), kind: entryRun, run: state.RunMeta{Status: state.StatusCompleted, DurationSeconds: 7}},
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
	if first.Due != 7 {
		t.Errorf("first day due = %d, want 7", first.Due)
	}
	if first.Completed != 1 || first.Failed != 1 || first.Timeout != 1 || first.Interrupted != 1 ||
		first.Skipped != 1 || first.Missed != 1 || first.Running != 1 {
		t.Errorf("first day outcomes = %+v", first)
	}
	if first.Total != 222*time.Second || first.Runs != 6 {
		t.Errorf("first day total = %v, runs %d; want 222 s over 6 positive runs", first.Total, first.Runs)
	}
	if first.DurCompleted != 67*time.Second || first.DurFailed != 20*time.Second ||
		first.DurTimeout != 120*time.Second || first.DurInterrupted != 5*time.Second ||
		first.DurRunning != 10*time.Second || first.DurSkipped != 0 || first.DurMissed != 0 {
		t.Errorf("first day durations = %+v", first)
	}
	second := tallies[1]
	if second.Due != 2 || second.Missed != 1 || second.CatchUp != 1 || second.Skipped != 0 {
		t.Errorf("second day tally = %+v; pending and cap are not due, catch-up is due", second)
	}
	if third := tallies[2]; third.Due != 0 {
		t.Errorf("empty day = %+v", third)
	}
	// The segments of the first day stack completed first and running last.
	segs := first.successSegments()
	if len(segs) != 7 || segs[0].color != lipgloss.Color(colorGreen) || segs[len(segs)-1].color != lipgloss.Color(colorBlue) {
		t.Errorf("success segments = %+v", segs)
	}
	if durs := first.durationSegments(); len(durs) != 5 || durs[0].weight != 67 || durs[1].weight != 20 {
		t.Errorf("duration segments = %+v", durs)
	}
}

// successSummary counts the window's due slots and days, folds interrupted
// runs into failures and leaves pending slots out; its String shows each
// non-zero category in French, pluralising manqués.
func TestSuccessStats_string(t *testing.T) {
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
	if got := s.String(); got != "réussite 43 % · 2 j · 3 ✓ · 2 ✗ · 1 ⏱ · 1 manqué" {
		t.Errorf("String = %q", got)
	}
	// Skipped runs and runs in flight show only when non-zero; manqués is
	// plural past one and nothing due reads an em dash.
	one := successStats{Due: 2, Completed: 1, Skipped: 1, Days: 1}.String()
	if one != "réussite 50 % · 1 j · 1 ✓ · 1 –" {
		t.Errorf("skipped: %q", one)
	}
	running := successStats{Due: 2, Completed: 2, Running: 1, Days: 1}.String()
	if running != "réussite 100 % · 1 j · 2 ✓ · 1 en cours" {
		t.Errorf("running: %q", running)
	}
	plural := successStats{Due: 4, Missed: 4, Days: 1}.String()
	if !strings.Contains(plural, "4 manqués") || strings.Contains(plural, "✓") || strings.Contains(plural, "✗") {
		t.Errorf("plural missed: %q", plural)
	}
	if got := (successStats{}).String(); got != "réussite — · 0 j" {
		t.Errorf("nothing due: %q", got)
	}
}

// durationSummary reports the busiest day, the average over the days that
// recorded a duration and the number of such runs; its String uses
// runner.Delay's French units and says aucune durée without one.
func TestDurationStats_string(t *testing.T) {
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
	if got := s.String(); got != "durée max 1 h · moyenne 35 min · 3 exécutions" {
		t.Errorf("String = %q", got)
	}
	if got := (durationStats{Max: time.Second, Average: time.Second, Runs: 1}).String(); got != "durée max 1 s · moyenne 1 s · 1 exécution" {
		t.Errorf("singular: %q", got)
	}
	if got := (durationSummary([]dayTally{{}})).String(); got != "aucune durée" {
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
	s := Strip(viewGraph(m))
	for _, want := range []string{
		"╭─ réussite / échec · 14 j ", "╭─ durée · 14 j ",
		"│ 100%┤", "│  50%┤", "│   0%┤", "└27 28 29 30 01 02 03 04 05 06 07 08 09 10",
		"réussite 15 % · 13 j · 2 ✓ · 1 ✗ · 10 manqués",
		"durée max 1 min · moyenne 1 min · 3 exécutions",
		"▌ backup     ▁▁▁▁▁▁▁▁▁▁█▁█ 15 % · 13 j",
		"  inventory  ▁▁ 0 % · 2 j",
		"  status     ▁▁▁▁▁▁████ 40 % · 10 j",
		"jeu. 10 · backup",
		"23:00 · en attente",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("graph lacks %q:\n%s", want, s)
		}
	}
	// At 100 columns the two box titles share one line; at 80 they stack.
	lines := strings.Split(s, "\n")
	if !strings.Contains(lines[1], "réussite / échec") || !strings.Contains(lines[1], "durée · 14 j") {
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
	if strings.Contains(stacked[1], "durée · 14 j") || !strings.Contains(stacked[1], "réussite / échec") {
		t.Errorf("the charts are not stacked at 80 columns:\n%s", strings.Join(stacked, "\n"))
	}

	// Moving the day cursor moves the accent label to the selected day.
	m.width, m.height = 100, 24
	m.resize()
	m.Update(key(tea.KeyLeft))
	raw := viewGraph(m)
	if !strings.Contains(raw, "\x1b[38;5;212m09\x1b[0m") || !strings.Contains(Strip(raw), "mer. 09 · backup") {
		t.Errorf("the selected day's label or detail title did not move with the cursor:\n%s", Strip(raw))
	}
}

// A disabled automation's compact list line shows its slug dimmed and an em
// dash for the window's success sparkline, and an empty registry still
// draws the two empty boxes and says there is no automation.
func TestViewGraph_disabledAndEmptyRegistry(t *testing.T) {
	prev := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(prev)
	lipgloss.SetColorProfile(termenv.ANSI256)

	a := wikiAutomation()
	a.Enabled = false
	m := activityFixtureModel(t, a, nil, nil, time.Date(2026, 12, 10, 10, 7, 0, 0, paris))
	m.openGraph()
	raw := viewGraph(m)
	if line := rawLineContaining(raw, " wiki"); !strings.Contains(line, "\x1b[38;5;241m wiki\x1b[0m") || !strings.Contains(Strip(line), "—") {
		t.Errorf("disabled row = %q, want a dimmed slug and an em dash", line)
	}
	if s := Strip(raw); !strings.Contains(s, "réussite — · 0 j") || !strings.Contains(s, "aucune durée") {
		t.Errorf("a disabled automation's charts are not empty:\n%s", s)
	}

	empty := newModelWith(nil, state.RunMeta{}, TickInfo{}, false)
	empty.loc = paris
	empty.now = func() time.Time { return time.Date(2026, 12, 10, 10, 7, 0, 0, paris) }
	empty.width, empty.height = 100, 24
	empty.resize()
	empty.mode = modeGraph
	empty.resetGraph()
	s := Strip(viewGraph(empty))
	for _, want := range []string{"réussite / échec · 14 j", "durée · 14 j", "aucune automatisation"} {
		if !strings.Contains(s, want) {
			t.Errorf("empty graph lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "jeu. 10 ·") {
		t.Errorf("empty graph shows a detail panel:\n%s", s)
	}
}

// newChartGeometry spends a box's spare columns on the gaps between days so
// fourteen two-column bars fill the plot, spreading the remainder evenly and
// keeping every gap at least one column wide.
func TestNewChartGeometry_fillsThePlotWithGaps(t *testing.T) {
	for _, width := range []int{50, 58, 60, 80} {
		g := newChartGeometry(width)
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
	g := newChartGeometry(60)
	if g.gapBefore(1) != 1 && g.gapBefore(1) != 2 {
		t.Errorf("width 60: gap = %d, want the slack spent on gaps", g.gapBefore(1))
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
	if one := Strip(strings.Join(lines, "\n")); len(lines) != 1 || !strings.Contains(one, "09:00 ✓ réussie") || !strings.Contains(one, " · … 2 autres") {
		t.Errorf("one-line detail = %q, want the day's first entry with its others count", one)
	}
	lines = m.graphDetail(entries[:2], m.verdictsFor(a.Slug), 1)
	if one := Strip(strings.Join(lines, "\n")); len(lines) != 1 || !strings.Contains(one, " · … 1 autre") || strings.Contains(one, "autres") {
		t.Errorf("singular one-line detail = %q, want … 1 autre", Strip(strings.Join(lines, "\n")))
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
	for _, want := range []string{"lun. 07 · wiki", "09:00 ✓ réussie", "… 4 autres"} {
		if !strings.Contains(s, want) {
			t.Errorf("80x24 graph detail lacks %q:\n%s", want, s)
		}
	}
}
