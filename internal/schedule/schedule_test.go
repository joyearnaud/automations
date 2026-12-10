package schedule_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/schedule"
)

var paris *time.Location

func TestMain(m *testing.M) {
	var err error
	paris, err = time.LoadLocation("Europe/Paris")
	if err != nil {
		fmt.Fprintln(os.Stderr, "load Europe/Paris:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestParse_errors(t *testing.T) {
	for _, spec := range []string{
		"",
		"daily",
		"daily 9:00",
		"daily 25:00",
		"weekly sunx 09:00",
		"cron 0 9 * * * *",
		"cron 0 9 * *",
		"monthly 09:00",
		"Daily 09:00",
	} {
		if _, err := schedule.Parse(spec, paris); err == nil {
			t.Errorf("Parse(%q) = nil error, want error", spec)
		}
	}
}

func TestString_roundTrips(t *testing.T) {
	for _, spec := range []string{"hourly", "daily 09:00", "weekdays 09:00", "weekly sun 09:00", "cron 0 9 * * 1-5"} {
		s, err := schedule.Parse("  "+spec+"  ", paris)
		if err != nil {
			t.Fatalf("Parse(%q): %v", spec, err)
		}
		if got := s.String(); got != spec {
			t.Errorf("String() = %q, want %q", got, spec)
		}
	}
}

func TestNext_daily(t *testing.T) {
	s, err := schedule.Parse("daily 09:00", paris)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := s.Next(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 12, 4, 9, 0, 0, 0, paris)) {
		t.Errorf("at the slot -> %s, want next day 09:00", got)
	}
	if got := s.Next(time.Date(2026, 12, 3, 8, 59, 59, 0, paris)); !got.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) {
		t.Errorf("just before -> %s, want same day 09:00", got)
	}
	// DST end day: 2026-10-25 (last Sunday of October).
	if got := s.Next(time.Date(2026, 10, 24, 9, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 10, 25, 9, 0, 0, 0, paris)) {
		t.Errorf("across DST -> %s, want 2026-10-25 09:00+01:00", got)
	}
	// "after" given in UTC still lands in Paris (07:00 UTC = 08:00+01:00 Paris, before the slot).
	if got := s.Next(time.Date(2026, 12, 3, 7, 0, 0, 0, time.UTC)); !got.Equal(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)) || got.Location() != paris {
		t.Errorf("UTC after -> %s (%v), want 09:00+01:00 in Paris", got, got.Location())
	}
}

func TestNext_weekdays(t *testing.T) {
	s, err := schedule.Parse("weekdays 09:00", paris)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := s.Next(time.Date(2026, 12, 4, 9, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 12, 7, 9, 0, 0, 0, paris)) { // Fri -> Mon
		t.Errorf("Fri 09:00 -> %s, want Mon 2026-12-07 09:00", got)
	}
	if got := s.Next(time.Date(2026, 12, 5, 10, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 12, 7, 9, 0, 0, 0, paris)) { // Sat -> Mon
		t.Errorf("Sat 10:00 -> %s, want Mon 2026-12-07 09:00", got)
	}
}

func TestNext_weekly(t *testing.T) {
	s, err := schedule.Parse("weekly sat 09:00", paris)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := s.Next(time.Date(2026, 12, 3, 9, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 12, 5, 9, 0, 0, 0, paris)) {
		t.Errorf("Wed -> %s, want Sat 2026-12-05 09:00", got)
	}
	if got := s.Next(time.Date(2026, 12, 5, 9, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 12, 12, 9, 0, 0, 0, paris)) {
		t.Errorf("at the slot -> %s, want next Sat", got)
	}
}

func TestNext_hourly(t *testing.T) {
	s, err := schedule.Parse("hourly", paris)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := s.Next(time.Date(2026, 12, 3, 10, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 12, 3, 11, 0, 0, 0, paris)) {
		t.Errorf("at the hour -> %s, want 11:00", got)
	}
	if got := s.Next(time.Date(2026, 12, 3, 10, 0, 1, 0, paris)); !got.Equal(time.Date(2026, 12, 3, 11, 0, 0, 0, paris)) {
		t.Errorf("just after -> %s, want 11:00", got)
	}
}

func TestNext_cron(t *testing.T) {
	s, err := schedule.Parse("cron 0 9 * * 1-5", paris)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := s.Next(time.Date(2026, 12, 4, 9, 0, 0, 0, paris)); !got.Equal(time.Date(2026, 12, 7, 9, 0, 0, 0, paris)) {
		t.Errorf("Fri 09:00 -> %s, want Mon 2026-12-07 09:00", got)
	}
}
