package cli

import (
	"fmt"
	"io"
)

// toggle enables or disables slug: the registry file is rewritten, then the
// state follows through AfterSave — a re-enabled automation starts from now,
// disabling leaves its next slot alone.
func toggle(slug string, enabled bool, stdout, stderr io.Writer) int {
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	old, err := e.st.Load(slug)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	updated := old
	updated.Enabled = enabled
	if err := e.st.Save(updated); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := e.runner().AfterSave(old, updated); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	verb := "désactivée"
	if enabled {
		verb = "activée"
	}
	fmt.Fprintln(stdout, slug+" "+verb)
	return 0
}
