package tui

import (
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/state"
)

func TestActivityDays_matchesSlotsAndMarksPendingAndMissed(t *testing.T) {
	a := twoAutomations()[0]                           // status, weekdays 09:00, Paris, grace 720
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris) // Thu
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)  // Mon
	to := from.AddDate(0, 0, 7)
	runs := []state.RunMeta{
		demoRun(a, time.Date(2026, 12, 7, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		demoRun(a, time.Date(2026, 12, 8, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, ""),
		demoRun(a, time.Date(2026, 12, 9, 9, 0, 0, 0, paris), 1, state.StatusFailed, 1, "code de sortie 1"),
		// Manual run on a day with no slot day (Saturday) stays visible.
		{Slug: a.Slug, Trigger: state.TriggerManual, StartedAt: time.Date(2026, 12, 12, 15, 0, 0, 0, paris), Status: state.StatusCompleted},
	}
	days := activityDays(a, runs, from, to, paris, now)
	mon := days[dayKey(from, paris)]
	if len(mon) != 1 || mon[0].kind != entryRun || !mon[0].slot || mon[0].run.Status != state.StatusCompleted {
		t.Errorf("monday: %+v", mon)
	}
	thu := days[dayKey(time.Date(2026, 12, 10, 0, 0, 0, 0, paris), paris)]
	if len(thu) != 1 || !thu[0].slot || thu[0].kind != entryCatchUp {
		t.Errorf("thursday 09:00 (today 10:07, within grace, no run): %+v", thu)
	}
	fri := days[dayKey(time.Date(2026, 12, 11, 0, 0, 0, 0, paris), paris)]
	if len(fri) != 1 || fri[0].kind != entryPending {
		t.Errorf("friday (future): %+v", fri)
	}
	sat := days[dayKey(time.Date(2026, 12, 12, 0, 0, 0, 0, paris), paris)]
	if len(sat) != 1 || sat[0].slot || sat[0].kind != entryRun {
		t.Errorf("saturday manual run: %+v", sat)
	}
}

func TestActivityDays_disabledKeepsRunsWithoutSlots(t *testing.T) {
	a := twoAutomations()[0]
	a.Enabled = false
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	now := time.Date(2026, 12, 10, 10, 7, 0, 0, paris)
	runs := []state.RunMeta{demoRun(a, time.Date(2026, 12, 8, 9, 0, 0, 0, paris), 1, state.StatusCompleted, 0, "")}
	days := activityDays(a, runs, from, from.AddDate(0, 0, 7), paris, now)
	all := 0
	for _, entries := range days {
		for _, e := range entries {
			all++
			if e.slot {
				t.Errorf("disabled automation has a slot entry: %+v", e)
			}
		}
	}
	if all != 1 {
		t.Errorf("got %d entries, want only the recorded run", all)
	}
}

func TestActivityDays_capEveryMinuteCron(t *testing.T) {
	a := twoAutomations()[0]
	a.Schedule = "cron * * * * *"
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, paris)
	days := activityDays(a, nil, from, from.AddDate(0, 0, 1), paris, from)
	entries := days[dayKey(from, paris)]
	if len(entries) != maxSlotsPerDay+1 || entries[len(entries)-1].kind != entryCap {
		t.Errorf("cap: got %d entries, last %+v", len(entries), entries[len(entries)-1])
	}
}

func TestSummaryAndSparkline(t *testing.T) {
	c := agendaCounts{Due: 9, Completed: 7, Failed: 1, Missed: 1}
	if got := c.String(); got != "9 slots dus · 7 réussis · 1 échec · 1 manqué" {
		t.Errorf("summary: %q", got)
	}
	if got := sparkline([]float64{0, 0.5, 1}); got != "▁▅█" {
		t.Errorf("sparkline: %q", got)
	}
}
