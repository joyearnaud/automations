package i18n

import (
	"fmt"
	"time"
)

// weekdayAbbr maps each language to the abbreviated names of time.Weekday,
// indexed from time.Sunday.
var weekdayAbbr = map[Language][7]string{
	English: {"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
	French:  {"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."},
}

// dayUnit maps each language to the abbreviation of a day in durations.
var dayUnit = map[Language]string{
	English: "d",
	French:  "j",
}

// WeekdayAbbr returns the abbreviated name of d in lang.
func WeekdayAbbr(lang Language, d time.Weekday) string {
	return weekdayAbbr[orEnglish(lang)][d]
}

// DateFormat returns the time.Format layouts of lang: the short date
// (day and month), the day of month, and the clock.
func DateFormat(lang Language) (short, day, clock string) {
	if orEnglish(lang) == French {
		return "02/01", "02", "15:04"
	}
	return "01/02", "02", "15:04"
}

// Delay renders d compactly in lang — seconds, minutes, hours, then
// days — with a per-language day unit.
func Delay(lang Language, d time.Duration) string {
	day := dayUnit[orEnglish(lang)]
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d s", d/time.Second)
	case d < time.Hour:
		return fmt.Sprintf("%d min", d/time.Minute)
	case d < 24*time.Hour:
		if m := d % time.Hour / time.Minute; m != 0 {
			return fmt.Sprintf("%d h %d min", d/time.Hour, m)
		}
		return fmt.Sprintf("%d h", d/time.Hour)
	default:
		if h := d % (24 * time.Hour) / time.Hour; h != 0 {
			return fmt.Sprintf("%d %s %d h", d/(24*time.Hour), day, h)
		}
		return fmt.Sprintf("%d %s", d/(24*time.Hour), day)
	}
}
