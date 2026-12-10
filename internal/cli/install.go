package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joyearnaud/automations/internal/state"
)

// launchdLabel is the launchd agent's label; its plist, copied from
// examples/launchd and adapted, lives in ~/Library/LaunchAgents/<label>.plist.
const launchdLabel = "fr.arnaudjoye.automations"

// launchctl runs launchctl and returns what it printed on stdout and
// stderr; the error is non-nil when it exited non-zero. A test replaces it,
// so the real launchd is never touched.
var launchctl = func(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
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
// The plist must exist: the model of examples/launchd is copied to
// ~/Library/LaunchAgents and adapted, the state root is created for the tick
// and launchd's log, then launchd is asked to bootstrap the agent. An agent
// that is already loaded is kickstarted instead, so the current binary is
// the one running. Exit 0 with "horloge
// installée" once the agent is bootstrapped, or kickstarted after a
// refused bootstrap; 1 when the plist is missing, when launchctl refuses the
// bootstrap, or when the kickstart that follows is refused as well: then
// nothing runs the current binary, and both answers are reported.
func installCmd(stdout, stderr io.Writer, plistPath, label string, run func(name string, args ...string) (string, error)) int {
	if _, err := os.Stat(plistPath); err != nil {
		fmt.Fprintf(stderr, "plist « %s » introuvable: recopier le modèle `examples/launchd/%s` dans `~/Library/LaunchAgents` en adaptant les chemins (launchd ne développe ni `~` ni `$HOME`), puis relancer `automation install`\n", plistPath, label+".plist")
		return 1
	}
	root, err := state.DefaultRoot()
	if err != nil {
		fmt.Fprintln(stderr, err)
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
	plistPath := filepath.Join(home, "Library", "LaunchAgents", launchdLabel+".plist")
	return installCmd(stdout, stderr, plistPath, launchdLabel, launchctl)
}

// uninstall unloads the production agent through the real launchctl.
func uninstall(stdout, stderr io.Writer) int {
	return uninstallCmd(stdout, stderr, launchdLabel, launchctl)
}
