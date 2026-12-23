package i18n

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	accepted := map[string]Language{"fr": French, "fr_FR": French, "fr-FR": French, "fr_CA": French,
		"fr_FR.UTF-8": French, "FR": French, " en ": English, "en_GB": English, "en_US": English,
		"en-US.UTF-8": English, "EN_us": English}
	for in, want := range accepted {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %q, %v; want %q, true", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "de", "de_DE", "C", "POSIX", "fre", "franglais", "_FR"} {
		if got, ok := Parse(in); ok {
			t.Errorf("Parse(%q) = %q, true; want false", in, got)
		}
	}
}

func TestDefault_startsEnglish(t *testing.T) {
	SetDefault("")
	if got := Default(); got != English {
		t.Fatalf("Default() after SetDefault(\"\") = %q, want %q", got, English)
	}
	SetDefault(French)
	t.Cleanup(func() { SetDefault(English) })
	if got := Default(); got != French {
		t.Errorf("Default() = %q, want %q", got, French)
	}
}

func TestWeekdayAbbrAndDateFormat(t *testing.T) {
	en := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	fr := []string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}
	for d := time.Sunday; d <= time.Saturday; d++ {
		if got := WeekdayAbbr(English, d); got != en[d] {
			t.Errorf("WeekdayAbbr(en, %v) = %q", d, got)
		}
		if got := WeekdayAbbr(French, d); got != fr[d] {
			t.Errorf("WeekdayAbbr(fr, %v) = %q", d, got)
		}
		if got := WeekdayAbbr("", d); got != en[d] {
			t.Errorf("WeekdayAbbr(zero, %v) = %q", d, got)
		}
	}
	// An unsupported language has no message table and renders English
	// everywhere, never a blank weekday.
	if got := WeekdayAbbr("de", time.Thursday); got != "Thu" {
		t.Errorf("WeekdayAbbr(de, Thursday) = %q, want Thu", got)
	}
	jan2 := time.Date(2026, 1, 2, 15, 4, 0, 0, time.UTC)
	if short, day, clock := DateFormat(English); jan2.Format(short) != "01/02" || jan2.Format(day) != "02" || jan2.Format(clock) != "15:04" {
		t.Errorf("DateFormat(en) = %q %q %q", short, day, clock)
	}
	if short, _, _ := DateFormat(French); jan2.Format(short) != "02/01" {
		t.Errorf("DateFormat(fr).short = %q", short)
	}
	if short, _, _ := DateFormat(""); jan2.Format(short) != "01/02" {
		t.Errorf("DateFormat(zero).short = %q", short)
	}
}

func TestDelay(t *testing.T) {
	cases := []struct {
		d      time.Duration
		en, fr string
	}{
		{30 * time.Second, "30 s", "30 s"},
		{2 * time.Minute, "2 min", "2 min"},
		{13 * time.Hour, "13 h", "13 h"},
		{5*time.Hour + 5*time.Minute, "5 h 5 min", "5 h 5 min"},
		{4 * 24 * time.Hour, "4 d", "4 j"},
		{4*24*time.Hour + 3*time.Hour, "4 d 3 h", "4 j 3 h"},
	}
	for _, c := range cases {
		if got := Delay(English, c.d); got != c.en {
			t.Errorf("Delay(en, %v) = %q, want %q", c.d, got, c.en)
		}
		if got := Delay(French, c.d); got != c.fr {
			t.Errorf("Delay(fr, %v) = %q, want %q", c.d, got, c.fr)
		}
		if got := Delay("", c.d); got != c.en {
			t.Errorf("Delay(zero, %v) = %q, want %q", c.d, got, c.en)
		}
	}
}

func TestT(t *testing.T) {
	if got := T(English, "status.completed"); got != "completed" {
		t.Errorf("T(en) = %q", got)
	}
	if got := T(French, "status.completed"); got != "réussie" {
		t.Errorf("T(fr) = %q", got)
	}
	if T("", "status.completed") != T(English, "status.completed") {
		t.Errorf("zero language is not English")
	}
	if got := T(French, "nope.missing"); got != "nope.missing" {
		t.Errorf("missing key: %q", got)
	}
	if got := T(English, "tui.agenda.slots.other", 3); got != "3 slots due" {
		t.Errorf("T with args = %q", got)
	}
}

func TestCount(t *testing.T) {
	for _, c := range []struct {
		lang Language
		n    int
		want string
	}{{English, 1, "1 slot due"}, {English, 3, "3 slots due"}, {French, 1, "1 slot dû"}, {French, 3, "3 slots dus"}, {"", 0, "0 slots due"}} {
		if got := Count(c.lang, c.n, "tui.agenda.slots"); got != c.want {
			t.Errorf("Count(%q, %d) = %q, want %q", c.lang, c.n, got, c.want)
		}
	}
}
