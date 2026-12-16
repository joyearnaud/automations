package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// prune deletes old runs of one automation: --keep N keeps the N newest
// runs, --older-than DAYS deletes the runs started more than DAYS days ago.
// Exactly one of the two flags is required, and the newest run is never
// deleted. Each deleted run ID is printed on stdout; a usage error exits 2.
func prune(args []string, stdout, stderr io.Writer) int {
	slug, keep, days := "", 0, 0
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--keep" || args[i] == "--older-than":
			if i+1 >= len(args) {
				return usage(stderr)
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 || keep != 0 || days != 0 {
				return usage(stderr)
			}
			if args[i] == "--keep" {
				keep = n
			} else {
				days = n
			}
			i++
		case strings.HasPrefix(args[i], "-"):
			return usage(stderr)
		case slug == "":
			slug = args[i]
		default:
			return usage(stderr)
		}
	}
	if slug == "" || (keep == 0) == (days == 0) {
		return usage(stderr)
	}
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	runs, err := e.sd.ListRuns(slug)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	now := time.Now()
	for i, r := range runs {
		if i == 0 { // the latest run always stays
			continue
		}
		remove := i >= keep
		if days > 0 {
			remove = now.Sub(r.StartedAt) >= time.Duration(days)*24*time.Hour
		}
		if !remove {
			continue
		}
		if err := e.sd.DeleteRun(slug, r.ID); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, r.ID)
	}
	return 0
}
