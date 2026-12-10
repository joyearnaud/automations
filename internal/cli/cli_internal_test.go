package cli

import (
	"testing"

	"github.com/joyearnaud/automations/internal/notify"
)

// The production runner carries the osascript notifier, with its defaults:
// the scheduled runs it executes post their banners. The interface builds
// its own runner, without one.
func TestEnv_runnerCarriesANotifier(t *testing.T) {
	t.Setenv("AUTOMATIONS_CONFIG_DIR", t.TempDir())
	t.Setenv("AUTOMATIONS_STATE_DIR", t.TempDir())
	e, err := prodEnv()
	if err != nil {
		t.Fatal(err)
	}
	n, ok := e.runner().Notifier().(notify.OsaScript)
	if !ok || n != (notify.OsaScript{}) {
		t.Errorf("Notifier() = %#v, want the zero notify.OsaScript", e.runner().Notifier())
	}
}
