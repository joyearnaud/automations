package cli

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/state"
)

// executablePath returns the absolute path of the running binary. A test
// replaces it so plist generation is deterministic without touching the host.
var executablePath func() (string, error) = os.Executable

// launchctl runs launchctl and returns what it printed on stdout and
// stderr; the error is non-nil when it exited non-zero. A test replaces it,
// so the real launchd is never touched.
var launchctl = func(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}

// swiftc, codesign and lsregister build and register the notifier app under
// the state root; tests replace them so go test never compiles an app on the
// host.
var (
	swiftc = func(args ...string) (string, error) {
		out, err := exec.Command("swiftc", args...).CombinedOutput()
		return string(out), err
	}
	codesign = func(args ...string) (string, error) {
		out, err := exec.Command("codesign", args...).CombinedOutput()
		return string(out), err
	}
	lsregister = func(args ...string) (string, error) {
		out, err := exec.Command("/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister", args...).CombinedOutput()
		return string(out), err
	}
)

// toolDetail names the output of a failed build tool, or its error when it
// printed nothing.
func toolDetail(out string, err error) string {
	if detail := strings.TrimSpace(out); detail != "" {
		return detail
	}
	return err.Error()
}

// buildNotifier writes the .command file that opens the terminal on
// automation, then compiles the Swift notifier app beside it and registers
// it with LaunchServices: macOS validates a notification client by its
// application identity, so the app must be built, signed (ad hoc) and
// registered before it can post. The app is built in a temporary bundle and
// swapped in, so a failed build leaves a previous one intact. Errors are in
// the user's language: install prints them as a warning and keeps osascript
// as the notifier.
func buildNotifier(root, binaryPath string) error {
	commandFile := filepath.Join(root, notify.HelperCommandName)
	body := "#!/bin/sh\nexec " + notify.ShellQuote(binaryPath) + "\n"
	if err := os.WriteFile(commandFile, []byte(body), 0o755); err != nil {
		return errors.New(i18n.T(current, "cli.install.write", commandFile, err))
	}
	appPath := filepath.Join(root, notify.HelperName)
	tmpApp := appPath + ".tmp"
	if err := os.RemoveAll(tmpApp); err != nil {
		return errors.New(i18n.T(current, "cli.install.write", appPath, err))
	}
	defer os.RemoveAll(tmpApp)
	macOS := filepath.Join(tmpApp, "Contents", "MacOS")
	if err := os.MkdirAll(macOS, 0o755); err != nil {
		return errors.New(i18n.T(current, "cli.install.write", appPath, err))
	}
	// The usage description is in the process default language, which
	// Run set from the user's language.
	if err := os.WriteFile(filepath.Join(tmpApp, "Contents", "Info.plist"),
		[]byte(notify.HelperPlist(i18n.T(i18n.Default(), "notify.helper.usageDescription"))), 0o644); err != nil {
		return errors.New(i18n.T(current, "cli.install.write", appPath, err))
	}
	src, err := os.CreateTemp(root, "notifier-*.swift")
	if err != nil {
		return errors.New(i18n.T(current, "cli.install.writeApp", err))
	}
	srcPath := src.Name()
	defer os.Remove(srcPath)
	if _, err := src.WriteString(notify.HelperSource(commandFile, binaryPath)); err != nil {
		src.Close()
		return errors.New(i18n.T(current, "cli.install.writeApp", err))
	}
	if err := src.Close(); err != nil {
		return errors.New(i18n.T(current, "cli.install.writeApp", err))
	}
	exe := filepath.Join(macOS, notify.HelperExecutable)
	if out, err := swiftc("-O", srcPath, "-o", exe, "-framework", "UserNotifications"); err != nil {
		return errors.New(i18n.T(current, "cli.install.swiftcFailed", toolDetail(out, err)))
	}
	if out, err := codesign("--force", "--sign", "-", tmpApp); err != nil {
		return errors.New(i18n.T(current, "cli.install.codesignFailed", toolDetail(out, err)))
	}
	if err := os.RemoveAll(appPath); err != nil {
		return errors.New(i18n.T(current, "cli.install.write", appPath, err))
	}
	if err := os.Rename(tmpApp, appPath); err != nil {
		return errors.New(i18n.T(current, "cli.install.write", appPath, err))
	}
	if out, err := lsregister("-f", appPath); err != nil {
		return errors.New(i18n.T(current, "cli.install.register", appPath, toolDetail(out, err)))
	}
	return nil
}

// defaultLaunchdPath is the static PATH fallback used when generating a plist
// under an empty PATH environment; launchd expands neither ~ nor $HOME, so
// every entry is absolute.
func defaultLaunchdPath(home string) string {
	return strings.Join([]string{
		"/opt/homebrew/bin",
		"/usr/local/bin",
		filepath.Join(home, ".pi", "agent", "bin"),
		filepath.Join(home, ".ante", "bin"),
		filepath.Join(home, "bin"),
		"/usr/bin",
		"/bin",
	}, ":")
}

// renderLaunchdPlist renders the launchd agent plist XML, escaping every
// interpolated string value so special characters in HOME or PATH still yield
// valid XML accepted by plutil.
func renderLaunchdPlist(label, binaryPath, pathEnv, logPath string) ([]byte, error) {
	var buf bytes.Buffer
	writeEscaped := func(s string) error {
		return xml.EscapeText(&buf, []byte(s))
	}
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n" +
		`<plist version="1.0">` + "\n" +
		`<dict>` + "\n" +
		`    <key>Label</key>` + "\n" +
		`    <string>`)
	if err := writeEscaped(label); err != nil {
		return nil, err
	}
	buf.WriteString(`</string>` + "\n\n" +
		`    <key>ProgramArguments</key>` + "\n" +
		`    <array>` + "\n" +
		`        <string>`)
	if err := writeEscaped(binaryPath); err != nil {
		return nil, err
	}
	buf.WriteString(`</string>` + "\n" +
		`        <string>tick</string>` + "\n" +
		`    </array>` + "\n\n" +
		`    <key>StartInterval</key>` + "\n" +
		`    <integer>60</integer>` + "\n\n" +
		`    <key>RunAtLoad</key>` + "\n" +
		`    <true/>` + "\n\n" +
		`    <key>AbandonProcessGroup</key>` + "\n" +
		`    <true/>` + "\n\n" +
		`    <key>EnvironmentVariables</key>` + "\n" +
		`    <dict>` + "\n" +
		`        <key>PATH</key>` + "\n" +
		`        <string>`)
	if err := writeEscaped(pathEnv); err != nil {
		return nil, err
	}
	buf.WriteString(`</string>` + "\n" +
		`    </dict>` + "\n\n" +
		`    <key>StandardOutPath</key>` + "\n" +
		`    <string>`)
	if err := writeEscaped(logPath); err != nil {
		return nil, err
	}
	buf.WriteString(`</string>` + "\n\n" +
		`    <key>StandardErrorPath</key>` + "\n" +
		`    <string>`)
	if err := writeEscaped(logPath); err != nil {
		return nil, err
	}
	buf.WriteString(`</string>` + "\n" +
		`</dict>` + "\n" +
		`</plist>` + "\n")
	return buf.Bytes(), nil
}

// launchdDomain is the launchd domain of the current user: gui/<uid>.
func launchdDomain() string {
	return "gui/" + strconv.Itoa(os.Getuid())
}

// says reports whether launchctl's answer (its output, or the error of the
// run when it printed nothing) contains text, regardless of case.
func says(out string, err error, text string) bool {
	detail := out
	if err != nil {
		detail += "\n" + err.Error()
	}
	return strings.Contains(strings.ToLower(detail), strings.ToLower(text))
}

// launchctlDetail is what a refused launchctl call reported: its output, or
// the error of the run when it printed nothing.
func launchctlDetail(out string, err error) string {
	if detail := strings.TrimSpace(out); detail != "" {
		return detail
	}
	return err.Error()
}

// installCmd loads the launchd agent described by plistPath under label.
// When plistPath does not exist yet, it is generated (resolving the current
// binary path only in that branch); an existing plist is left untouched.
// The state root is created for the tick and launchd's log, then launchd is
// asked to bootstrap the agent. An agent that is already loaded is kickstarted
// instead, so the configured binary is the one running. Exit 0 with "clock
// installed" once the agent is bootstrapped, or kickstarted after a refused
// bootstrap; 1 when generating or writing the plist fails, when launchctl
// refuses the bootstrap, or when the kickstart that follows is refused as
// well: then nothing runs the agent, and both answers are reported.
func installCmd(stdout, stderr io.Writer, plistPath, label, pathEnv string, resolveBinary func() (string, error), run func(name string, args ...string) (string, error)) int {
	root, err := state.DefaultRoot()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	binaryPath, err := resolveBinary()
	if err != nil {
		fmt.Fprintln(stderr, i18n.T(current, "cli.install.binaryPath", err))
		return 1
	}
	if _, err := os.Stat(plistPath); errors.Is(err, fs.ErrNotExist) {
		if pathEnv == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				fmt.Fprintln(stderr, i18n.T(current, "cli.install.homeDir", err))
				return 1
			}
			pathEnv = defaultLaunchdPath(home)
		}
		data, err := renderLaunchdPlist(label, binaryPath, pathEnv, filepath.Join(root, "launchd.log"))
		if err != nil {
			fmt.Fprintln(stderr, i18n.T(current, "cli.install.plistWrite", plistPath, err))
			return 1
		}
		if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
			fmt.Fprintln(stderr, i18n.T(current, "cli.install.plistWrite", plistPath, err))
			return 1
		}
		if err := os.WriteFile(plistPath, data, 0o644); err != nil {
			fmt.Fprintln(stderr, i18n.T(current, "cli.install.plistWrite", plistPath, err))
			return 1
		}
		fmt.Fprintln(stdout, i18n.T(current, "cli.install.plistGenerated", plistPath))
	} else if err != nil {
		fmt.Fprintln(stderr, i18n.T(current, "cli.install.plistWrite", plistPath, err))
		return 1
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		fmt.Fprintln(stderr, i18n.T(current, "cli.install.stateDirCreate", root, err))
		return 1
	}
	domain := launchdDomain()
	out, err := run("launchctl", "bootstrap", domain, plistPath)
	if err != nil {
		// Already loaded: launchctl says so, or answers with its code 5
		// ("Bootstrap failed: 5: Input/output error").
		if !says(out, err, "already") && !says(out, err, ": 5: ") {
			fmt.Fprintln(stderr, i18n.T(current, "cli.install.loadRefused", launchctlDetail(out, err)))
			return 1
		}
		if ksOut, ksErr := run("launchctl", "kickstart", "-k", domain+"/"+label); ksErr != nil {
			// Neither loaded nor restarted from the current binary: a failure,
			// not a warning.
			fmt.Fprintln(stderr, i18n.T(current, "cli.install.loadRefusedNoRestart", launchctlDetail(out, err), launchctlDetail(ksOut, ksErr)))
			return 1
		}
	}
	// The notifier app is what makes a click on a banner open the terminal;
	// when it cannot be built, osascript still posts the notifications, so
	// the clock stays installed and the warning names the fallback.
	if err := buildNotifier(root, binaryPath); err != nil {
		fmt.Fprintln(stderr, i18n.T(current, "cli.install.notifierUnavailable", err))
	} else {
		fmt.Fprintln(stdout, i18n.T(current, "cli.install.notifierInstalled", filepath.Join(root, notify.HelperName)))
	}
	fmt.Fprintln(stdout, i18n.T(current, "cli.install.installed"))
	return 0
}

// uninstallCmd unloads the launchd agent label with launchctl bootout. An
// agent that is not loaded is as good as uninstalled ("clock already
// absent"), so the command can be repeated. Exit 0 with "clock
// uninstalled", 1 when launchctl refuses otherwise.
func uninstallCmd(stdout, stderr io.Writer, label string, run func(name string, args ...string) (string, error)) int {
	out, err := run("launchctl", "bootout", launchdDomain()+"/"+label)
	if err != nil {
		if !says(out, err, "could not find service") {
			fmt.Fprintln(stderr, i18n.T(current, "cli.uninstall.unloadRefused", launchctlDetail(out, err)))
			return 1
		}
		fmt.Fprintln(stdout, i18n.T(current, "cli.uninstall.alreadyAbsent"))
		return 0
	}
	fmt.Fprintln(stdout, i18n.T(current, "cli.uninstall.uninstalled"))
	return 0
}

// install loads the production agent: the plist under the launchd label,
// through the real launchctl.
func install(stdout, stderr io.Writer) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, i18n.T(current, "cli.install.homeDir", err))
		return 1
	}
	plistPath := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	return installCmd(stdout, stderr, plistPath, state.LaunchdLabel, os.Getenv("PATH"), executablePath, launchctl)
}

// uninstall unloads the production agent through the real launchctl.
func uninstall(stdout, stderr io.Writer) int {
	return uninstallCmd(stdout, stderr, state.LaunchdLabel, launchctl)
}
