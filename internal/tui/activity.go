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
		return end.AddDate(0, 0, -13), end.AddDate(0, 0, 1)
	}
	return m.weekStart, m.weekStart.AddDate(0, 0, 7)
}
