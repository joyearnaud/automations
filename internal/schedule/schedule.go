// Package schedule parses schedule specs from the automation registry and
// computes the next run time.
//
// Spec grammar (whitespace-separated, keywords case-sensitive):
//
//	hourly
//	daily HH:MM
//	weekdays HH:MM
//	weekly ddd HH:MM   ddd = mon|tue|wed|thu|fri|sat|sun
//	cron EXPR          EXPR = standard 5-field cron expression
package schedule

import (
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// Kind identifies the schedule form.
type Kind int

// Schedule forms, in spec-keyword order.
const (
	Hourly Kind = iota
	Daily
	Weekdays
	Weekly
	Cron
)

// Schedule is a parsed spec; construct it with Parse.
type Schedule struct {
	Kind      Kind
	Hour, Min int
	Weekday   time.Weekday
	CronSpec  string // cron form: the 5-field expression, tokens joined by single spaces
	Loc       *time.Location

	cronSchedule cron.Schedule
}

var weekdayByAbbr = map[string]time.Weekday{
	"sun": time.Sunday,
	"mon": time.Monday,
	"tue": time.Tuesday,
	"wed": time.Wednesday,
	"thu": time.Thursday,
	"fri": time.Friday,
	"sat": time.Saturday,
}

var abbrByWeekday = [...]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// Parse parses a schedule spec in loc; loc == nil means time.Local.
func Parse(spec string, loc *time.Location) (*Schedule, error) {
	if loc == nil {
		loc = time.Local
	}
	fields := strings.Fields(strings.TrimSpace(spec))
	if len(fields) == 0 {
		return nil, fmt.Errorf("schedule: empty spec")
	}

	s := &Schedule{Loc: loc}
	switch fields[0] {
	case "hourly":
		if len(fields) != 1 {
			return nil, fmt.Errorf("schedule: hourly takes no time: %q", spec)
		}
		s.Kind = Hourly

	case "daily", "weekdays":
		if len(fields) != 2 {
			return nil, fmt.Errorf("schedule: %s expects HH:MM: %q", fields[0], spec)
		}
		hour, min, err := parseClock(fields[1])
		if err != nil {
			return nil, fmt.Errorf("schedule: %s: %w", fields[0], err)
		}
		if fields[0] == "daily" {
			s.Kind = Daily
		} else {
			s.Kind = Weekdays
		}
		s.Hour, s.Min = hour, min

	case "weekly":
		if len(fields) != 3 {
			return nil, fmt.Errorf("schedule: weekly expects ddd HH:MM: %q", spec)
		}
		weekday, ok := weekdayByAbbr[fields[1]]
		if !ok {
			return nil, fmt.Errorf("schedule: unknown weekday %q: %q", fields[1], spec)
		}
		hour, min, err := parseClock(fields[2])
		if err != nil {
			return nil, fmt.Errorf("schedule: weekly: %w", err)
		}
		s.Kind = Weekly
		s.Weekday = weekday
		s.Hour, s.Min = hour, min

	case "cron":
		if len(fields) != 6 {
			return nil, fmt.Errorf("schedule: cron expects exactly 5 fields: %q", spec)
		}
		expr := strings.Join(fields[1:], " ")
		sched, err := cron.ParseStandard(expr)
		if err != nil {
			return nil, fmt.Errorf("schedule: cron: %w", err)
		}
		s.Kind = Cron
		s.CronSpec = expr
		s.cronSchedule = sched

	default:
		return nil, fmt.Errorf("schedule: unknown form %q: %q", fields[0], spec)
	}
	return s, nil
}

// parseClock parses a strict two-digit HH:MM time of day.
func parseClock(s string) (int, int, error) {
	if len(s) != 5 || s[2] != ':' {
		return 0, 0, fmt.Errorf("clock %q: want HH:MM", s)
	}
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, 0, fmt.Errorf("clock %q: %w", s, err)
	}
	return t.Hour(), t.Minute(), nil
}

// String returns the canonical spec; Parse(s.String(), s.Loc) yields the same
// schedule.
func (s *Schedule) String() string {
	switch s.Kind {
	case Hourly:
		return "hourly"
	case Daily:
		return fmt.Sprintf("daily %02d:%02d", s.Hour, s.Min)
	case Weekdays:
		return fmt.Sprintf("weekdays %02d:%02d", s.Hour, s.Min)
	case Weekly:
		return fmt.Sprintf("weekly %s %02d:%02d", abbrByWeekday[s.Weekday], s.Hour, s.Min)
	case Cron:
		return "cron " + s.CronSpec
	default:
		return ""
	}
}

// Next returns the first run strictly after t, in s.Loc.
func (s *Schedule) Next(after time.Time) time.Time {
	a := after.In(s.Loc)

	if s.Kind == Cron {
		return s.cronSchedule.Next(a).In(s.Loc)
	}

	if s.Kind == Hourly {
		c := time.Date(a.Year(), a.Month(), a.Day(), a.Hour(), 0, 0, 0, s.Loc)
		for !c.After(a) {
			c = c.Add(time.Hour)
		}
		return c
	}

	c := time.Date(a.Year(), a.Month(), a.Day(), s.Hour, s.Min, 0, 0, s.Loc)
	for {
		if c.After(a) && s.matchesDay(c.Weekday()) {
			return c
		}
		c = time.Date(c.Year(), c.Month(), c.Day()+1, s.Hour, s.Min, 0, 0, s.Loc)
	}
}

// Between returns the occurrences strictly after from and at most to, in
// s.Loc, ascending, at most max of them; nil when max <= 0, when to is not
// after from, or when there is no occurrence. The !next.After(cur) guard
// stops the loop if Next ever stops advancing, so a caller can never hang
// the enumeration (an every-minute cron over a week is capped by max).
func (s *Schedule) Between(from, to time.Time, max int) []time.Time {
	from, to = from.In(s.Loc), to.In(s.Loc)
	if max <= 0 || !to.After(from) {
		return nil
	}
	var out []time.Time
	for cur := from; len(out) < max; {
		next := s.Next(cur)
		if next.IsZero() || !next.After(cur) || next.After(to) {
			break
		}
		out = append(out, next)
		cur = next
	}
	return out
}

// matchesDay reports whether a run may land on weekday w.
func (s *Schedule) matchesDay(w time.Weekday) bool {
	switch s.Kind {
	case Weekdays:
		return w >= time.Monday && w <= time.Friday
	case Weekly:
		return w == s.Weekday
	default:
		return true
	}
}
