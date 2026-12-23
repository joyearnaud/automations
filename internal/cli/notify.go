package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
)

// notifyHelp is what to look at when no banner appeared, for the notifier n:
// the text of the osascript fallback (cli.notify.scriptEditorHelp) or the
// one of the notifier app (cli.notify.helperHelp). osascript exits 0 whether
// macOS shows the banner or silences it, so the command cannot tell, and
// macOS leaves both silencings — a Focus mode, an app never allowed to
// notify — out of every log automation writes. The first one is told apart
// in Notification Center: a muted notification sits in its history, an
// unauthorized one never reaches it. The closing paragraph says what a
// click opens: Script Editor's opening panel under osascript, the default
// terminal on the interface with the notifier app.
func notifyHelp(n notify.Notifier) string {
	if _, ok := n.(notify.Helper); ok {
		return i18n.T(current, "cli.notify.helperHelp")
	}
	return i18n.T(current, "cli.notify.scriptEditorHelp")
}

// testNotification is the banner notify posts: the shape of the end
// notification of a scheduled run, so what the user sees is what the runs
// will show.
func testNotification() notify.Notification {
	return notify.Notification{
		Title:    "automation",
		Subtitle: i18n.T(current, "cli.notify.subtitle"),
		Message:  i18n.T(current, "cli.notify.message"),
	}
}

// notifyTest posts one notification the way a scheduled run does, through
// the production notifier, then prints what to check when no banner
// appeared. It exits 0 once osascript took the notification — whether macOS
// shows it is not something the command can know — and 1 when the post
// failed, the cause on stderr.
func notifyTest(stdout, stderr io.Writer) int {
	n := NewNotifier()
	if err := n.Notify(context.Background(), testNotification()); err != nil {
		fmt.Fprintln(stderr, i18n.T(current, "cli.notify.failed", err))
		return 1
	}
	fmt.Fprintf(stdout, "%s\n\n%s\n", i18n.T(current, "cli.notify.sent"), notifyHelp(n))
	return 0
}
