package notify

import (
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
)

// The zero Timeout is the ten-second guard delay, as for osascript; an
// explicit one is kept.
func TestHelper_timeout(t *testing.T) {
	if got := (Helper{}).timeout(); got != DefaultTimeout {
		t.Errorf("zero Helper timeout = %s, want %s", got, DefaultTimeout)
	}
	if got := (Helper{Timeout: time.Second}).timeout(); got != time.Second {
		t.Errorf("explicit timeout = %s, want 1s", got)
	}
}

// ShellQuote wraps in single quotes and escapes inner ones.
func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{
		"/opt/bin/automation":        `'/opt/bin/automation'`,
		"/Users/John Doe/automation": `'/Users/John Doe/automation'`,
		"/x/it's/automation":         `'/x/it'\''s/automation'`,
	} {
		if got := ShellQuote(in); got != want {
			t.Errorf("ShellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

// The helper source carries the command path, posts on four arguments and
// opens the .command file on a notification response.
func TestHelperSource_containsTheCommandPathAndHandlers(t *testing.T) {
	const path = "/Users/x/.local/state/automations/open-automation.command"
	src := HelperSource(path, "/opt/bin/automation")
	if !strings.Contains(src, `let commandFile = "`+path+`"`) {
		t.Errorf("source lacks the command file path:\n%s", src)
	}
	for _, want := range []string{"didReceive", "openAutomation()", "requestAuthorization", "UNNotificationRequest", "writeStatus(statusPath, \"ok\")"} {
		if !strings.Contains(src, want) {
			t.Errorf("source lacks %q:\n%s", want, src)
		}
	}
}

// The plist names the Automation bundle and its identifier, and carries
// the usage description — the consent sentence macOS shows the user — as
// its NSAppleEventsUsageDescription.
func TestHelperPlist_namesTheBundle(t *testing.T) {
	desc := i18n.T(i18n.Default(), "notify.helper.usageDescription")
	plist := HelperPlist(desc)
	for _, want := range []string{HelperBundleID, HelperExecutable, "<string>Automation</string>", "<key>LSUIElement</key>", "<string>" + desc + "</string>"} {
		if !strings.Contains(plist, want) {
			t.Errorf("plist lacks %q:\n%s", want, plist)
		}
	}
}

// The usage description is XML-escaped, so a sentence holding markup
// characters keeps the plist valid XML.
func TestHelperPlist_escapesTheUsageDescription(t *testing.T) {
	plist := HelperPlist(`Tom & Jerry <3`)
	for _, want := range []string{"Tom &amp; Jerry", "&lt;3"} {
		if !strings.Contains(plist, want) {
			t.Errorf("plist lacks %q:\n%s", want, plist)
		}
	}
	if strings.Contains(plist, "Tom & Jerry") {
		t.Errorf("plist holds the raw ampersand:\n%s", plist)
	}
}
