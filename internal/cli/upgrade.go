package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/joyearnaud/automations/internal/state"
)

// modulePath is the published module: upgrade installs its command at the
// latest tagged release, the target of the documented go install.
const (
	modulePath  = "github.com/joyearnaud/automations"
	latestQuery = "@latest"
)

// goRun runs the go tool with args and returns what it printed. The error
// carries that output when the tool exited non-zero, and wraps
// exec.ErrNotFound when there is no go on PATH. A test replaces it, so go
// test never shells out to go or the network.
var goRun = func(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "go", args...).CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil && text != "" {
		return text, fmt.Errorf("%w: %s", err, text)
	}
	return text, err
}

// goLatest returns the version the module proxy resolves @latest to.
func goLatest(ctx context.Context) (string, error) {
	out, err := goRun(ctx, "list", "-m", "-json", modulePath+latestQuery)
	if err != nil {
		return "", err
	}
	// go list prints one JSON object per matched version; the first is the
	// answer to @latest.
	var m struct{ Version string }
	if err := json.NewDecoder(strings.NewReader(out)).Decode(&m); err != nil {
		return "", fmt.Errorf("réponse de go inexploitable : %q", out)
	}
	if m.Version == "" {
		return "", fmt.Errorf("réponse de go sans version : %q", out)
	}
	return m.Version, nil
}

// goInstallBin returns the file go install writes the binary to: under
// GOBIN, or under the bin folder of the first GOPATH entry when GOBIN is
// empty.
func goInstallBin(ctx context.Context) (string, error) {
	out, err := goRun(ctx, "env", "-json", "GOBIN", "GOPATH")
	if err != nil {
		return "", err
	}
	var env struct{ GOBIN, GOPATH string }
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		return "", err
	}
	if env.GOBIN != "" {
		return filepath.Join(env.GOBIN, "automation"), nil
	}
	first, _, _ := strings.Cut(env.GOPATH, string(filepath.ListSeparator))
	if first == "" {
		return "", errors.New("ni GOBIN ni GOPATH défini")
	}
	return filepath.Join(first, "bin", "automation"), nil
}

// upgrade replaces the running binary with the latest published release and
// relaunches the loaded clock so the new version ticks right away. A binary
// Homebrew manages is refused before go is queried: overwriting a Cellar
// file would leave the formula stale and brew upgrade unable to repair it
// until a reinstall. The go tool is asked first which version @latest is: when the running build is
// that version or newer (a build from a checkout after the last tag, or one
// with uncommitted changes on the tag), nothing is installed and the command
// exits 0. Exit 0 with "automation mise à jour : <old> → <new>" once go
// install succeeded and the clock was relaunched, or is not loaded; 1 when
// go is missing, the latest version cannot be read, go install fails, or
// launchctl refuses the relaunch. The plist is never touched.
func upgrade(stdout, stderr io.Writer) int {
	if exe, err := executablePath(); err == nil && homebrewManaged(exe) {
		fmt.Fprintln(stderr, "automation est installé par Homebrew : lancez « brew upgrade automation »")
		return 1
	}
	before := buildVersion()
	latest, err := goLatest(context.Background())
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			fmt.Fprintf(stderr, "go introuvable dans le PATH : installe Go pour mettre à jour (%v)\n", err)
		} else {
			fmt.Fprintf(stderr, "dernière version introuvable (%v)\n", err)
		}
		return 1
	}
	// Build metadata (+dirty) does not count: a local build of the release
	// is that release. A version that is not semver ("développement") is
	// always replaced.
	if semver.IsValid(before) && semver.IsValid(latest) {
		switch cmp := semver.Compare(before, latest); {
		case cmp == 0:
			fmt.Fprintf(stdout, "automation déjà à jour (%s)\n", before)
			return 0
		case cmp > 0:
			fmt.Fprintf(stdout, "automation %s est plus récente que la dernière version publiée (%s) : mise à jour ignorée\n", before, latest)
			return 0
		}
	}
	// The version just read, not @latest again: a tag published in between
	// would otherwise make the announced version wrong.
	if _, err := goRun(context.Background(), "install", modulePath+"/cmd/automation@"+latest); err != nil {
		fmt.Fprintf(stderr, "mise à jour impossible (%v)\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "automation mise à jour : %s → %s\n", before, latest)
	warnIfNotReplaced(stderr)
	return relaunchCmd(stdout, stderr, state.LaunchdLabel, launchctl)
}

// homebrewManaged reports whether exe is a binary installed by a Homebrew
// formula: it lives in a Cellar folder for automation, usually reached
// through a symlink under the Homebrew prefix that os.Executable may return
// unresolved.
func homebrewManaged(exe string) bool {
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	parts := strings.Split(filepath.Clean(exe), string(filepath.Separator))
	for i := range parts {
		if parts[i] == "Cellar" && i+1 < len(parts) && parts[i+1] == "automation" {
			return true
		}
	}
	return false
}

// warnIfNotReplaced warns on stderr when the running binary is not the file
// go install just replaced: then neither this command nor a plist pointing
// at it runs the new version. The check is informational: a step that fails
// is skipped.
func warnIfNotReplaced(stderr io.Writer) {
	dest, err := goInstallBin(context.Background())
	if err != nil {
		return
	}
	exe, err := executablePath()
	if err != nil || runsInstalled(exe, dest) {
		return
	}
	fmt.Fprintf(stderr, "attention : « %s » n'est pas le binaire remplacé (« %s ») : vérifie le PATH et ProgramArguments[0] du plist\n", exe, dest)
}

// runsInstalled reports whether exe is the file go install wrote to dest,
// symlinks followed. When either cannot be stat'ed the answer is true: a
// warning must rest on a verified mismatch.
func runsInstalled(exe, dest string) bool {
	ia, errA := os.Stat(exe)
	ib, errB := os.Stat(dest)
	if errA != nil || errB != nil {
		return true
	}
	return os.SameFile(ia, ib)
}

// relaunchCmd restarts the loaded launchd agent with kickstart -k, so the
// binary just installed is the one ticking. An agent that is not loaded is
// left that way ("horloge non chargée : rien à relancer"); exit 1 with
// "relance de l'horloge refusée par launchctl (...)" when launchctl refuses
// for another reason.
func relaunchCmd(stdout, stderr io.Writer, label string, run func(name string, args ...string) (string, error)) int {
	out, err := run("launchctl", "kickstart", "-k", launchdDomain()+"/"+label)
	if err != nil {
		if !says(out, err, "could not find service") {
			fmt.Fprintf(stderr, "relance de l'horloge refusée par launchctl (%s)\n", launchctlDetail(out, err))
			return 1
		}
		fmt.Fprintln(stdout, "horloge non chargée : rien à relancer")
		return 0
	}
	fmt.Fprintln(stdout, "horloge relancée")
	return 0
}
