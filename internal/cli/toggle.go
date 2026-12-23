package cli

import (
	"fmt"
	"io"

	"github.com/joyearnaud/automations/internal/i18n"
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
	if enabled {
		fmt.Fprintln(stdout, i18n.T(current, "cli.enable.done", slug))
	} else {
		fmt.Fprintln(stdout, i18n.T(current, "cli.disable.done", slug))
	}
	return 0
}
