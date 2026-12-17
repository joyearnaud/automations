package cli_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/cli"
	"github.com/joyearnaud/automations/internal/notify"
)

// spyNotifier records what it is asked to post and answers err.
type spyNotifier struct {
	got []notify.Notification
	err error
}

func (s *spyNotifier) Notify(_ context.Context, n notify.Notification) error {
	s.got = append(s.got, n)
	return s.err
}

// notify posts one notification, with a title, a subtitle and a message,
// through the production notifier, then prints what to check when no banner
// appeared: the command cannot know whether macOS showed it.
func TestNotify_postsOneNotificationAndExplains(t *testing.T) {
	freshDirs(t)
	spy := &spyNotifier{}
	cli.NewNotifier = func() notify.Notifier { return spy }
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"notify"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("notify = %d, stderr = %q", code, errb.String())
	}
	if len(spy.got) != 1 {
		t.Fatalf("posted %d notifications, want 1", len(spy.got))
	}
	if n := spy.got[0]; n.Title == "" || n.Subtitle == "" || n.Message == "" {
		t.Errorf("posted %+v, want a title, a subtitle and a message", n)
	}
	// The notification itself must be a script osascript accepts.
	if script := notify.Script(spy.got[0]); !strings.HasPrefix(script, `display notification "`) {
		t.Errorf("script = %q", script)
	}
	if !strings.HasPrefix(out.String(), "notification de test envoyée\n") {
		t.Errorf("stdout must open on the confirmation:\n%s", out.String())
	}
	// The two silencings and their two fixes, each named, and what a click opens.
	for _, want := range []string{
		"Centre de notifications", "concentration", "Concentration",
		"Éditeur de script", "display notification \"Bonjour\"", "Notifications", "Alertes", "« Afficher »",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout lacks %q:\n%s", want, out.String())
		}
	}
}

// A post that fails names the cause on stderr, the way the runner logs it,
// and exits 1: nothing was sent, so there is nothing to check.
func TestNotify_failureNamesTheCause(t *testing.T) {
	freshDirs(t)
	spy := &spyNotifier{err: errors.New("osascript a échoué (test)")}
	cli.NewNotifier = func() notify.Notifier { return spy }
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"notify"}, &out, &errb); code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if want := "notification impossible (osascript a échoué (test))\n"; errb.String() != want {
		t.Errorf("stderr = %q, want %q", errb.String(), want)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
}

// The spy freshDirs installs keeps the other commands from ever reaching
// osascript: a scheduled execute under go test posts to it, not to the Mac.
func TestFreshDirs_neverPostsARealBanner(t *testing.T) {
	freshDirs(t)
	if _, ok := cli.NewNotifier().(*spyNotifier); !ok {
		t.Errorf("NewNotifier() = %T, want a spy", cli.NewNotifier())
	}
}

// With the notifier app installed, notify explains the Automation identity
// and that a click opens the default terminal, not Script Editor's opening
// panel.
func TestNotify_helperHelpTalksAboutTheTerminalAndAutomation(t *testing.T) {
	freshDirs(t)
	app := filepath.Join(t.TempDir(), notify.HelperName)
	fakeOpen := filepath.Join(t.TempDir(), "open")
	// The fake open stands in for /usr/bin/open: its last argument is the
	// status file the helper writes "ok" into.
	script := "#!/bin/sh\nprintf ok > \"$5\"\n"
	if err := os.WriteFile(fakeOpen, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	prev := cli.NewNotifier
	t.Cleanup(func() { cli.NewNotifier = prev })
	cli.NewNotifier = func() notify.Notifier { return notify.Helper{Path: app, OpenPath: fakeOpen} }
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"notify"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("notify = %d, stderr = %q", code, errb.String())
	}
	for _, want := range []string{"« Automation »", "terminal par défaut", ".command"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout lacks %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "Éditeur de script") {
		t.Errorf("stdout still speaks of Script Editor with the helper notifier:\n%s", out.String())
	}
}
