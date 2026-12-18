package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/state"
)

// buildNotifier writes the .command file that opens automation with the
// default terminal, then the notifier app beside it.
func TestBuildNotifier_writesCommandFileAndApp(t *testing.T) {
	root := t.TempDir()
	wantCmd := "#!/bin/sh\nexec '/opt/test/bin/automation'\n"
	if err := buildNotifier(root, "/opt/test/bin/automation"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, notify.HelperCommandName))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantCmd {
		t.Errorf("command file = %q, want %q", got, wantCmd)
	}
	info, err := os.Stat(filepath.Join(root, notify.HelperCommandName))
	if err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Errorf("command file is not executable: %v, %v", info, err)
	}
	app := filepath.Join(root, notify.HelperName)
	if info, err := os.Stat(notify.HelperExecutablePath(app)); err != nil || info.IsDir() {
		t.Errorf("notifier executable missing: %v, %v", info, err)
	}
	plist, err := os.ReadFile(filepath.Join(app, "Contents", "Info.plist"))
	if err != nil {
		t.Fatalf("notifier Info.plist missing: %v", err)
	}
	if string(plist) != notify.HelperPlist(i18n.T(i18n.Default(), "notify.helper.usageDescription")) {
		t.Errorf("Info.plist = %q, want the helper plist", plist)
	}
}

// defaultNotifier chooses the helper app when install built it, osascript
// otherwise.
func TestDefaultNotifier_prefersTheHelper(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	t.Setenv("AUTOMATIONS_STATE_DIR", root)
	if _, ok := defaultNotifier().(notify.OsaScript); !ok {
		t.Errorf("defaultNotifier() = %T without a helper, want OsaScript", defaultNotifier())
	}
	app := filepath.Join(root, notify.HelperName)
	if err := os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(notify.HelperExecutablePath(app), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	n := defaultNotifier()
	got, ok := n.(notify.Helper)
	if !ok || got.Path != app {
		t.Errorf("defaultNotifier() = %#v, want Helper at %q", n, app)
	}
}

// A failed build warns on stderr and keeps osascript's notifications: the
// clock still installs and exits 0.
func TestInstall_notifierBuildFailureWarnsAndFallsBack(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))
	origSwiftc := swiftc
	t.Cleanup(func() { swiftc = origSwiftc })
	swiftc = func(args ...string) (string, error) {
		return "error: no such module", errors.New("exit status 1")
	}
	plist := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	var calls [][]string
	var out, errb bytes.Buffer
	code := installCmd(&out, &errb, plist, state.LaunchdLabel, "/usr/bin:/bin",
		func() (string, error) { return "/opt/test/bin/automation", nil },
		launchctlRecorder(&calls, "", nil))
	if code != 0 {
		t.Fatalf("installCmd = %d, want 0", code)
	}
	if !strings.Contains(errb.String(), "notificateur indisponible") || !strings.Contains(errb.String(), "no such module") {
		t.Errorf("stderr = %q, want the notifier warning with the compiler detail", errb.String())
	}
	if !strings.Contains(out.String(), "horloge installée") {
		t.Errorf("stdout = %q, want the clock installed", out.String())
	}
	if strings.Contains(out.String(), "notificateur installé") {
		t.Errorf("stdout = %q, must not claim the notifier was installed", out.String())
	}
}
