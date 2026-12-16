package schedule_test

import (
	"fmt"
	"os"
	"strings"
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

// daily 02:30 on the two nights the clocks change in Europe/Paris: 02:30
// never happens on 2026-03-29 (the clocks jump from 02:00 to 03:00) and
// happens twice on 2026-10-25. Either night keeps exactly one occurrence
// — never none, never two — at 02:30 or at the time the missing one is
// normalised to.
func TestNext_dailyAcrossTheClockChange(t *testing.T) {
	s, err := schedule.Parse("daily 02:30", paris)
	if err != nil {
		t.Fatal(err)
	}
	for _, night := range []time.Time{
		time.Date(2026, 3, 29, 0, 0, 0, 0, paris),
		time.Date(2026, 10, 25, 0, 0, 0, 0, paris),
	} {
		var got []time.Time
		for at := night; ; {
			at = s.Next(at)
			if at.Day() != night.Day() {
				break
			}
			got = append(got, at)
		}
		if len(got) != 1 {
			t.Errorf("%s: %d occurrences that night: %v", night.Format("2006-01-02"), len(got), got)
			continue
		}
		if clock := got[0].Format("15:04"); clock != "02:30" && clock != "03:30" {
			t.Errorf("%s: the run is at %s, want 02:30 or 03:30", night.Format("2006-01-02"), clock)
		}
	}
}

func TestBetween_dailyWeekdaysWeeklyAndHourly(t *testing.T) {
	loc := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).Location()
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, loc) // Monday
	end := start.AddDate(0, 0, 7)
	cases := []struct {
		spec string
		want []string
	}{
		{"daily 09:00", []string{"2026-12-07 09:00", "2026-12-08 09:00", "2026-12-09 09:00", "2026-12-10 09:00", "2026-12-11 09:00", "2026-12-12 09:00", "2026-12-13 09:00"}},
		{"weekdays 09:00", []string{"2026-12-07 09:00", "2026-12-08 09:00", "2026-12-09 09:00", "2026-12-10 09:00", "2026-12-11 09:00"}},
		{"weekly mon 11:00", []string{"2026-12-07 11:00"}},
	}
	for _, c := range cases {
		s, err := schedule.Parse(c.spec, loc)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, at := range s.Between(start, end, 100) {
			got = append(got, at.Format("2006-01-02 15:04"))
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%s: got %v, want %v", c.spec, got, c.want)
		}
	}
	hourly, _ := schedule.Parse("hourly", loc)
	if got := hourly.Between(start, start.Add(3*time.Hour), 100); len(got) != 3 || !got[0].Equal(start.Add(time.Hour)) {
		t.Errorf("hourly: %v", got)
	}
}

func TestBetween_capAndBounds(t *testing.T) {
	loc := time.UTC
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 7)
	cron, err := schedule.Parse("cron * * * * *", loc)
	if err != nil {
		t.Fatal(err)
	}
	if got := cron.Between(start, end, 96); len(got) != 96 {
		t.Errorf("cap: got %d, want 96", len(got))
	}
	if got := cron.Between(start, end, 0); got != nil {
		t.Errorf("max 0: got %v", got)
	}
	daily, _ := schedule.Parse("daily 09:00", loc)
	if got := daily.Between(end, start, 10); got != nil {
		t.Errorf("to before from: %v", got)
	}
	// from is exclusive: a slot at 09:00 is excluded when from == 09:00.
	at9 := time.Date(2026, 12, 7, 9, 0, 0, 0, loc)
	if got := daily.Between(at9, end, 100); len(got) != 6 || !got[0].After(at9) {
		t.Errorf("from exclusive: %v", got)
	}
}
