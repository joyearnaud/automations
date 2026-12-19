package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/state"
	"github.com/joyearnaud/automations/internal/tui"
)

// list prints the registry as a table, one line per automation and cells
// joined by two spaces: slug, name, agent, canonical schedule, enabled, the
// next slot in the file's timezone (— without a state) and the latest run's
// glyph and start (∅ without a run), the glyph in tui.RunColor's colour
// for the run on a terminal. A broken registry file leaves the other
// automations listed and is named on stderr, exit 1; an unreadable registry
// or state prints no table. The header, the yes/no of the enabled column,
// the weekdays and the dates are in the user's language.
func list(stdout, stderr io.Writer) int {
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	autos, listErr := e.st.List()
	if listErr != nil {
		// List joins one error per broken file; anything else is the
		// directory itself, and then there is nothing to list.
		joined, ok := listErr.(interface{ Unwrap() []error })
		if !ok {
			fmt.Fprintln(stderr, listErr)
			return 1
		}
		for _, err := range joined.Unwrap() {
			fmt.Fprintln(stderr, i18n.T(current, "cli.list.invalidFile", err))
		}
	}
	// The colours go to a terminal only, never under NO_COLOR.
	color := colorsOn(stdout)
	// Every row is built before any is printed, so an unreadable state
	// leaves no half table behind.
	rows := make([]string, 0, len(autos))
	for _, a := range autos {
		sched, err := a.ParsedSchedule()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		next, err := nextSlot(e.sd, a.Slug, sched.Loc)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		last, err := lastRun(e.sd, a.Slug, sched.Loc, color)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		rows = append(rows, strings.Join([]string{a.Slug, a.Name, a.Agent, sched.String(), yesNo(a.Enabled), next, last}, "  "))
	}
	fmt.Fprintln(stdout, i18n.T(current, "cli.list.header"))
	for _, row := range rows {
		fmt.Fprintln(stdout, row)
	}
	if listErr != nil {
		return 1
	}
	return 0
}

// nextSlot renders the state's next_at as "Tue 12/08 09:00" in loc, or —
// without a state file or before the clock filled it (a zero next_at); the
// weekday and the date layout are the user's language's.
func nextSlot(sd state.Dir, slug string, loc *time.Location) (string, error) {
	st, err := sd.LoadAutomationState(slug)
	if errors.Is(err, fs.ErrNotExist) {
		return "—", nil
	}
	if err != nil {
		return "", err
	}
	if st.NextAt.IsZero() {
		return "—", nil
	}
	t := st.NextAt.In(loc)
	short, _, clock := i18n.DateFormat(current)
	return i18n.WeekdayAbbr(current, t.Weekday()) + " " + t.Format(short+" "+clock), nil
}

// lastRun renders the slug's latest run as "✓ 12/03 09:00" in loc, or ∅
// without a run: the status glyph of the run and when it started; with
// color, the glyph takes tui.RunColor's colour for the run — that of its
// verdict when it completed with a signed one, else of its status — as the
// interface does at the end of the same run's row.
func lastRun(sd state.Dir, slug string, loc *time.Location, color bool) (string, error) {
	m, ok, err := sd.LatestRun(slug)
	if err != nil {
		return "", err
	}
	glyph, facts, verdict := "∅", "", ""
	if ok {
		verdict = runVerdict(sd, slug, m)
		glyph = state.Glyph(m.Status)
		short, _, clock := i18n.DateFormat(current)
		facts = " " + m.StartedAt.In(loc).Format(short+" "+clock)
	}
	if color {
		glyph = lipgloss.NewStyle().Foreground(tui.RunColor(m.Status, verdict)).Render(glyph)
	}
	return glyph + facts, nil
}

// runVerdict is the verdict of the report of m, a run of slug; "" when the
// report cannot be read.
func runVerdict(sd state.Dir, slug string, m state.RunMeta) string {
	data, err := sd.ReadReport(slug, m.ID)
	if err != nil {
		return ""
	}
	return state.Verdict(data)
}

// yesNo renders a flag for the ENABLED column, in the user's language.
func yesNo(b bool) string {
	if b {
		return i18n.T(current, "cli.list.yes")
	}
	return i18n.T(current, "cli.list.no")
}
