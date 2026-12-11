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
// instead, so the configured binary is the one running. Exit 0 with "horloge
// installée" once the agent is bootstrapped, or kickstarted after a refused
// bootstrap; 1 when generating or writing the plist fails, when launchctl
// refuses the bootstrap, or when the kickstart that follows is refused as
// well: then nothing runs the agent, and both answers are reported.
func installCmd(stdout, stderr io.Writer, plistPath, label, pathEnv string, resolveBinary func() (string, error), run func(name string, args ...string) (string, error)) int {
	root, err := state.DefaultRoot()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if _, err := os.Stat(plistPath); errors.Is(err, fs.ErrNotExist) {
		binaryPath, err := resolveBinary()
		if err != nil {
			fmt.Fprintf(stderr, "chemin du binaire introuvable (%v)\n", err)
			return 1
		}
		if pathEnv == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				fmt.Fprintf(stderr, "dossier personnel introuvable (%v)\n", err)
				return 1
			}
			pathEnv = defaultLaunchdPath(home)
		}
		data, err := renderLaunchdPlist(label, binaryPath, pathEnv, filepath.Join(root, "launchd.log"))
		if err != nil {
			fmt.Fprintf(stderr, "écriture du plist « %s » impossible (%v)\n", plistPath, err)
			return 1
		}
		if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
			fmt.Fprintf(stderr, "écriture du plist « %s » impossible (%v)\n", plistPath, err)
			return 1
		}
		if err := os.WriteFile(plistPath, data, 0o644); err != nil {
			fmt.Fprintf(stderr, "écriture du plist « %s » impossible (%v)\n", plistPath, err)
			return 1
		}
		fmt.Fprintf(stdout, "plist généré : %s — ajustable à la main\n", plistPath)
	} else if err != nil {
		fmt.Fprintf(stderr, "écriture du plist « %s » impossible (%v)\n", plistPath, err)
		return 1
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		fmt.Fprintf(stderr, "création du dossier d'état « %s » impossible (%v)\n", root, err)
		return 1
	}
	domain := launchdDomain()
	out, err := run("launchctl", "bootstrap", domain, plistPath)
	if err != nil {
		// Already loaded: launchctl says so, or answers with its code 5
		// ("Bootstrap failed: 5: Input/output error").
		if !says(out, err, "already") && !says(out, err, ": 5: ") {
			fmt.Fprintf(stderr, "chargement de l'horloge refusé par launchctl (%s)\n", launchctlDetail(out, err))
			return 1
		}
		if ksOut, ksErr := run("launchctl", "kickstart", "-k", domain+"/"+label); ksErr != nil {
			// Neither loaded nor restarted from the current binary: a failure,
			// not a warning.
			fmt.Fprintf(stderr, "chargement de l'horloge refusé par launchctl (%s), redémarrage impossible (%s)\n", launchctlDetail(out, err), launchctlDetail(ksOut, ksErr))
			return 1
		}
	}
	fmt.Fprintln(stdout, "horloge installée")
	return 0
}

// uninstallCmd unloads the launchd agent label with launchctl bootout. An
// agent that is not loaded is as good as uninstalled ("horloge déjà
// absente"), so the command can be repeated. Exit 0 with "horloge
// désinstallée", 1 when launchctl refuses otherwise.
func uninstallCmd(stdout, stderr io.Writer, label string, run func(name string, args ...string) (string, error)) int {
	out, err := run("launchctl", "bootout", launchdDomain()+"/"+label)
	if err != nil {
		if !says(out, err, "could not find service") {
			fmt.Fprintf(stderr, "déchargement de l'horloge refusé par launchctl (%s)\n", launchctlDetail(out, err))
			return 1
		}
		fmt.Fprintln(stdout, "horloge déjà absente")
		return 0
	}
	fmt.Fprintln(stdout, "horloge désinstallée")
	return 0
}

// install loads the production agent: the plist under the launchd label,
// through the real launchctl.
func install(stdout, stderr io.Writer) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(stderr, "dossier personnel introuvable (%v)\n", err)
		return 1
	}
	plistPath := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	return installCmd(stdout, stderr, plistPath, state.LaunchdLabel, os.Getenv("PATH"), executablePath, launchctl)
}

// uninstall unloads the production agent through the real launchctl.
func uninstall(stdout, stderr io.Writer) int {
	return uninstallCmd(stdout, stderr, state.LaunchdLabel, launchctl)
}
