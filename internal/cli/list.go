package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/joyearnaud/automations/internal/state"
	"github.com/joyearnaud/automations/internal/tui"
)

// list prints the registry as a table, one line per automation and cells
// joined by two spaces: slug, name, agent, canonical schedule, enabled, the
// next slot in the file's timezone (— without a state) and the latest run's
// mark and start (∅ without a run), the mark in tui.RunColor's colour for
// the run on a terminal. A broken registry file leaves the other
// automations listed and is named on stderr, exit 1; an unreadable registry
// or state prints no table.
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
			fmt.Fprintf(stderr, "fichier invalide: %v\n", err)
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
		rows = append(rows, strings.Join([]string{a.Slug, a.Name, a.Agent, sched.String(), ouiNon(a.Enabled), next, last}, "  "))
	}
	fmt.Fprintln(stdout, "SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER")
	for _, row := range rows {
		fmt.Fprintln(stdout, row)
	}
	if listErr != nil {
		return 1
	}
	return 0
}

// clockLayout is the date and time of both time cells, in the file's timezone.
const clockLayout = "02/01 15:04"

// nextSlot renders the state's next_at as "mar. 08/12 09:00" in loc, or —
// without a state file or before the clock filled it (a zero next_at).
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
	return state.WeekdayAbbr(t.Weekday()) + " " + t.Format(clockLayout), nil
}

// lastRun renders the slug's latest run as "✓ 03/12 09:00" in loc, or ∅
// without a run: the mark of the run (tui.RunMark — the sign of its
// verdict when it completed with one, else the glyph of its status) and
// when it started; with color, the mark takes tui.RunColor's colour for
// the run, as the interface does at the end of the same run's row.
func lastRun(sd state.Dir, slug string, loc *time.Location, color bool) (string, error) {
	m, ok, err := sd.LatestRun(slug)
	if err != nil {
		return "", err
	}
	mark, facts, verdict := "∅", "", ""
	if ok {
		verdict = runVerdict(sd, slug, m)
		mark = tui.RunMark(m.Status, verdict)
		facts = " " + m.StartedAt.In(loc).Format(clockLayout)
	}
	if color {
		mark = lipgloss.NewStyle().Foreground(tui.RunColor(m.Status, verdict)).Render(mark)
	}
	return mark + facts, nil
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

// ouiNon renders a flag for the ACTIVÉE column.
func ouiNon(b bool) string {
	if b {
		return "oui"
	}
	return "non"
}
