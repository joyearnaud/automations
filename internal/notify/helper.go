package notify

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
)

// HelperName is the .app bundle `automation install` builds under the state
// root. Posting from it makes macOS attribute the banner to it (bundle name
// "Automation") instead of Script Editor, so clicking the banner launches
// the helper, whose notification delegate opens the terminal on `automation`.
//
// An AppleScript applet compiled by osacompile was tried first and rejected:
// on macOS 26 its legacy connection is denied by usernoted, so no banner
// ever appears. A compiled helper launched through LaunchServices is
// validated and gets its own notification identity.
const HelperName = "AutomationNotifier.app"

// HelperExecutable is the Mach-O binary inside HelperName, written by swiftc.
const HelperExecutable = "AutomationNotifier"

// HelperBundleID is the bundle identifier of HelperName.
const HelperBundleID = "io.github.joyearnaud.automations.notifier"

// HelperCommandName is the .command file, next to the helper under the state
// root, that a click opens: the default handler of .command files — the
// user's default terminal — runs it.
const HelperCommandName = "open-automation.command"

// Helper posts notifications through the app bundle at Path. It must be
// launched through LaunchServices (`open -W -a`), never by executing its
// binary directly: macOS validates the client by its application identity,
// and a direct run is refused with "Notifications are not allowed".
type Helper struct {
	Path    string        // the .app bundle; empty posts nothing
	Timeout time.Duration // the guard delay of one post; zero means DefaultTimeout
	// OpenPath is the launch-services tool; empty means /usr/bin/open. Tests
	// point it at a script of their own instead.
	OpenPath string
}

func (h Helper) openPath() string {
	if h.OpenPath != "" {
		return h.OpenPath
	}
	return "/usr/bin/open"
}

func (h Helper) timeout() time.Duration {
	if h.Timeout > 0 {
		return h.Timeout
	}
	return DefaultTimeout
}

// Notify writes n into a status file, launches the helper with that file and
// the message, title and subtitle as arguments, and waits (open -W) for it to
// quit or for the guard delay. The helper writes "ok" once macOS accepted the
// notification, or the refusal it got; Notify reads it back and returns the
// user-language error of a refusal.
func (h Helper) Notify(ctx context.Context, n Notification) error {
	if h.Path == "" {
		return errors.New(i18n.T(i18n.Default(), "error.notify.helperAppMissing"))
	}
	statusFile, err := os.CreateTemp("", "automation-notify-*.status")
	if err != nil {
		return errors.New(i18n.T(i18n.Default(), "error.notify.helperStatusFile", err))
	}
	statusPath := statusFile.Name()
	statusFile.Close()
	os.Remove(statusPath)
	defer os.Remove(statusPath)

	runCtx, cancel := context.WithTimeout(ctx, h.timeout())
	defer cancel()
	cmd := exec.CommandContext(runCtx, h.openPath(), "-W", "-a", h.Path, "--args", statusPath,
		clip(n.Message, maxMessage), clip(n.Title, maxTitle), clip(n.Subtitle, maxTitle))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	switch {
	case runCtx.Err() != nil && ctx.Err() == nil:
		return errors.New(i18n.T(i18n.Default(), "error.notify.helperTimeout", seconds(h.timeout())))
	case ctx.Err() != nil:
		return errors.New(i18n.T(i18n.Default(), "error.notify.helperCancelled", ctx.Err()))
	case err != nil:
		if detail := strings.TrimSpace(string(out)); detail != "" {
			return errors.New(i18n.T(i18n.Default(), "error.notify.helperFailed", detail))
		}
		return errors.New(i18n.T(i18n.Default(), "error.notify.helperFailed", err))
	}
	raw, err := os.ReadFile(statusPath)
	if err != nil {
		return errors.New(i18n.T(i18n.Default(), "error.notify.helperResponseMissing", err))
	}
	status := strings.TrimSpace(string(raw))
	if status != "ok" {
		if status == "" {
			status = i18n.T(i18n.Default(), "error.notify.emptyRefusal")
		}
		return errors.New(i18n.T(i18n.Default(), "error.notify.helperFailed", status))
	}
	return nil
}

// HelperSource is the Swift program of the helper. With four arguments after
// the executable — status file, message, title, subtitle — it asks macOS for
// notification permission, schedules the banner, writes "ok" (or the
// refusal) to the status file, and quits. Launched with none — a click on a
// banner — it waits for the notification response and opens commandFile,
// which the default terminal runs.
func HelperSource(commandFile, automationBinary string) string {
	s := strings.ReplaceAll(helperSwift, "__COMMAND_FILE__", swiftString(commandFile))
	return strings.ReplaceAll(s, "__AUTOMATION_BINARY__", swiftString(automationBinary))
}

const helperSwift = `import AppKit
import UserNotifications

let commandFile = __COMMAND_FILE__
let automationBinary = __AUTOMATION_BINARY__

func writeStatus(_ path: String, _ text: String) {
    try? text.write(toFile: path, atomically: true, encoding: .utf8)
}

func appleScriptString(_ s: String) -> String {
    return s.replacingOccurrences(of: "\\", with: "\\\\").replacingOccurrences(of: "\"", with: "\\\"")
}

func openAutomation() {
    let url = URL(fileURLWithPath: commandFile)
    // Ghostty asks for confirmation before executing a .command script. Its
    // scripting dictionary creates a window running the binary directly, so
    // the default handler being Ghostty opens without that prompt.
    if let app = NSWorkspace.shared.urlForApplication(toOpen: url),
       let id = Bundle(url: app)?.bundleIdentifier, id == "com.mitchellh.ghostty" {
        let source = """
        tell application "Ghostty"
            set cfg to new surface configuration
            set command of cfg to "\(appleScriptString(automationBinary))"
            new window with configuration cfg
        end tell
        """
        if let script = NSAppleScript(source: source) {
            var scriptError: NSDictionary?
            _ = script.executeAndReturnError(&scriptError)
            if scriptError == nil { return }
        }
    }
    NSWorkspace.shared.open(url)
}

final class Delegate: NSObject, UNUserNotificationCenterDelegate {
    func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent notification: UNNotification,
                                withCompletionHandler completionHandler: @escaping (UNNotificationPresentationOptions) -> Void) {
        completionHandler([.banner, .sound])
    }

    func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
                                withCompletionHandler completionHandler: @escaping () -> Void) {
        openAutomation()
        completionHandler()
        exit(0)
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let delegate = Delegate()
let center = UNUserNotificationCenter.current()
center.delegate = delegate

let args = CommandLine.arguments
if args.count >= 5 {
    let statusPath = args[1]
    let message = args[2]
    let title = args[3]
    let subtitle = args[4]
    center.requestAuthorization(options: [.alert, .sound]) { granted, requestError in
        guard granted else {
            let reason = requestError.map { "\($0.localizedDescription)" } ?? "notifications denied for Automation"
            writeStatus(statusPath, reason)
            exit(1)
        }
        let content = UNMutableNotificationContent()
        content.title = title
        content.subtitle = subtitle
        content.body = message
        content.sound = .default
        let request = UNNotificationRequest(identifier: UUID().uuidString, content: content, trigger: nil)
        center.add(request) { addError in
            if let addError {
                writeStatus(statusPath, addError.localizedDescription)
                exit(1)
            }
            writeStatus(statusPath, "ok")
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) { exit(0) }
        }
    }
    app.run()
} else {
    // Launched by a click on the banner (or its Show button): the response is
    // delivered to the delegate shortly after launch.
    DispatchQueue.main.asyncAfter(deadline: .now() + 5) { exit(0) }
    app.run()
}
`

// swiftString is s as a Swift string literal, with backslashes and quotes
// escaped — no clipping, for paths.
func swiftString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

// ShellQuote is s as one POSIX shell word, for the .command file install
// writes: single-quoted, inner single quotes as '\”.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// HelperPlist is the Info.plist of the helper bundle: an accessory app (no
// Dock icon, launchable and activatable by a notification click) named
// Automation, under HelperBundleID. usageDescription fills the
// NSAppleEventsUsageDescription — the sentence macOS shows the user in the
// consent dialog of the helper's Apple event — XML-escaped; the caller
// passes it in the user's language.
func HelperPlist(usageDescription string) string {
	return strings.ReplaceAll(helperPlistTemplate, "__USAGE_DESCRIPTION__", xmlText(usageDescription))
}

// helperPlistTemplate is the plist of HelperPlist with a
// __USAGE_DESCRIPTION__ placeholder for the usage description; the two
// constants it interpolates hold no user text.
const helperPlistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>` + HelperExecutable + `</string>
	<key>CFBundleIdentifier</key>
	<string>` + HelperBundleID + `</string>
	<key>CFBundleName</key>
	<string>Automation</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>1.0</string>
	<key>LSUIElement</key>
	<true/>
	<key>NSAppleEventsUsageDescription</key>
	<string>__USAGE_DESCRIPTION__</string>
</dict>
</plist>
`

// xmlText is s as the text of an XML element — the ampersand and the angle
// brackets escaped — so a usage description holding them keeps the plist
// valid XML.
func xmlText(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

// HelperExecutablePath is the Mach-O binary inside the helper bundle at app.
func HelperExecutablePath(app string) string {
	return filepath.Join(app, "Contents", "MacOS", HelperExecutable)
}
