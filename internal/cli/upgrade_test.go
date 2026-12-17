package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/state"
)

func TestVersionString(t *testing.T) {
	const revision = "bc54610dd5188a8f70a3b5a1a2b3c4d5e6f7a8b9c"
	const pseudo = "v0.1.3-0.20261212222225-bc54610dd518"
	devel := func(settings ...debug.BuildSetting) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: settings}
	}
	for _, c := range []struct {
		name string
		bi   *debug.BuildInfo
		want string
	}{
		{"no build info", nil, "développement"},
		{"no version at all", &debug.BuildInfo{}, "développement"},
		{"devel without revision", devel(), "développement"},
		{"devel with a revision", devel(debug.BuildSetting{Key: "vcs.revision", Value: revision}), "développement (bc54610dd518)"},
		{"devel on a modified tree", devel(debug.BuildSetting{Key: "vcs.revision", Value: revision}, debug.BuildSetting{Key: "vcs.modified", Value: "true"}), "développement (bc54610dd518 modifié)"},
		{"release", &debug.BuildInfo{Main: debug.Module{Version: "v0.1.3"}}, "v0.1.3"},
		{"pseudo-version", &debug.BuildInfo{Main: debug.Module{Version: pseudo}}, pseudo},
	} {
		if got := versionString(c.bi); got != c.want {
			t.Errorf("%s: versionString = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestBuildVersion_injected(t *testing.T) {
	orig := injectedVersion
	t.Cleanup(func() { injectedVersion = orig })
	injectedVersion = "v0.1.9"
	stubBuildInfo(t, &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}})
	if got := buildVersion(); got != "v0.1.9" {
		t.Errorf("buildVersion = %q, want %q", got, "v0.1.9")
	}
}

// TestVersion goes through the subcommand with the build info the test
// chooses, since the one the test binary really carries depends on how go
// test built it.
func TestVersion(t *testing.T) {
	stubBuildInfo(t, &debug.BuildInfo{Main: debug.Module{Version: "v0.1.3"}})
	var out bytes.Buffer
	if code := version(&out); code != 0 || out.String() != "automation v0.1.3\n" {
		t.Errorf("version = %d, stdout = %q", code, out.String())
	}
}

// goScript is what the stubbed go tool answers: the version @latest resolves
// to (or the failure of that lookup), whether go install succeeds, and the
// JSON go env -json GOBIN GOPATH prints.
type goScript struct {
	latest     string
	listOut    string // a raw answer to the list call, when it names no version
	listErr    error
	installErr error
	env        string
	envErr     error
}

// stubGo replaces the go tool with script, recording every call's arguments
// in calls.
func stubGo(t *testing.T, calls *[][]string, script goScript) {
	t.Helper()
	orig := goRun
	t.Cleanup(func() { goRun = orig })
	goRun = func(_ context.Context, args ...string) (string, error) {
		*calls = append(*calls, args)
		switch args[0] {
		case "list":
			if script.listErr != nil {
				return "", script.listErr
			}
			if script.listOut != "" {
				return strings.TrimSpace(script.listOut), nil
			}
			b, err := json.Marshal(map[string]string{"Path": modulePath, "Version": script.latest, "Query": "latest"})
			if err != nil {
				t.Fatal(err)
			}
			return string(b), nil
		case "install":
			return "", script.installErr
		case "env":
			if script.envErr != nil {
				return "", script.envErr
			}
			return script.env, nil
		}
		t.Errorf("unexpected go call: %v", args)
		return "", errors.New("unexpected call")
	}
}

// stubBuildInfo makes version and upgrade read bi as the running build.
func stubBuildInfo(t *testing.T, bi *debug.BuildInfo) {
	t.Helper()
	orig := readBuildInfo
	t.Cleanup(func() { readBuildInfo = orig })
	readBuildInfo = func() (*debug.BuildInfo, bool) { return bi, bi != nil }
}

// installedBinary creates the file go install is said to have written
// (gobin/automation) and returns it with the go env JSON naming its folder.
func installedBinary(t *testing.T) (path, env string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "go", "bin", "automation")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("binaire"), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(map[string]string{"GOBIN": filepath.Dir(path), "GOPATH": filepath.Dir(filepath.Dir(path))})
	if err != nil {
		t.Fatal(err)
	}
	return path, string(b)
}

// goCallsLine renders every recorded go call by its subcommand, joined by
// "; ".
func goCallsLine(calls [][]string) string {
	verbs := make([]string, len(calls))
	for i, call := range calls {
		verbs[i] = call[0]
	}
	return strings.Join(verbs, "; ")
}

func TestUpgrade(t *testing.T) {
	domain := "gui/" + strconv.Itoa(os.Getuid())
	const pseudo = "v0.1.3-0.20261212222225-bc54610dd518"
	for _, c := range []struct {
		name string
		// before is the version of the running binary; nil for a build
		// Go stamped nothing into.
		before          *debug.BuildInfo
		script          goScript
		otherBinary     bool // the running binary is not the replaced file
		symlinkToIt     bool // the running binary is a link to the replaced file
		removeInstalled bool // the file go install wrote is gone
		missingBinary   bool // the running binary cannot be stat'ed
		launchAnswers   []error
		wantCode        int
		wantStdout      string
		// wantStderr builds the whole of stderr from the running binary's
		// path and the replaced file's; nil expects an empty stderr.
		wantStderr      func(exe, installed string) string
		wantGoCalls     string
		wantLaunchCalls string
	}{
		{
			name:            "installs the release and relaunches the clock",
			before:          &debug.BuildInfo{Main: debug.Module{Version: "v0.1.2"}},
			script:          goScript{latest: "v0.1.3"},
			wantStdout:      "automation mise à jour : v0.1.2 → v0.1.3\nhorloge relancée\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:        "already up to date installs nothing",
			before:      &debug.BuildInfo{Main: debug.Module{Version: "v0.1.3"}},
			script:      goScript{latest: "v0.1.3"},
			wantStdout:  "automation déjà à jour (v0.1.3)\n",
			wantGoCalls: "list",
		},
		{
			name:        "a build newer than the release is kept",
			before:      &debug.BuildInfo{Main: debug.Module{Version: pseudo}},
			script:      goScript{latest: "v0.1.2"},
			wantStdout:  "automation " + pseudo + " est plus récente que la dernière version publiée (v0.1.2) : mise à jour ignorée\n",
			wantGoCalls: "list",
		},
		{
			name:            "a build made before the tag is upgraded to the release",
			before:          &debug.BuildInfo{Main: debug.Module{Version: pseudo}},
			script:          goScript{latest: "v0.1.3"},
			wantStdout:      "automation mise à jour : " + pseudo + " → v0.1.3\nhorloge relancée\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:            "a build Go stamped nothing into is upgraded",
			before:          nil,
			script:          goScript{latest: "v0.1.3"},
			wantStdout:      "automation mise à jour : développement → v0.1.3\nhorloge relancée\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:   "go missing from PATH",
			before: &debug.BuildInfo{Main: debug.Module{Version: "v0.1.2"}},
			// What exec.Command reports when LookPath finds no go.
			script:   goScript{listErr: &exec.Error{Name: "go", Err: exec.ErrNotFound}},
			wantCode: 1,
			wantStderr: func(string, string) string {
				return "go introuvable dans le PATH : installe Go pour mettre à jour (exec: \"go\": executable file not found in $PATH)\n"
			},
			wantGoCalls: "list",
		},
		{
			name:     "latest version unreadable",
			script:   goScript{listErr: errors.New("exit status 1: go: lookup proxy.golang.org: no such host")},
			wantCode: 1,
			wantStderr: func(string, string) string {
				return "dernière version introuvable (exit status 1: go: lookup proxy.golang.org: no such host)\n"
			},
			wantGoCalls: "list",
		},
		{
			name:        "go install refused",
			script:      goScript{latest: "v0.1.3", installErr: errors.New("exit status 1: go: download failed")},
			wantCode:    1,
			wantStderr:  func(string, string) string { return "mise à jour impossible (exit status 1: go: download failed)\n" },
			wantGoCalls: "list; install",
		},
		{
			name:            "clock not loaded is left that way",
			script:          goScript{latest: "v0.1.3"},
			launchAnswers:   []error{errors.New("Could not find service \"" + state.LaunchdLabel + "\" in domain for user gui: 501")},
			wantStdout:      "automation mise à jour : développement → v0.1.3\nhorloge non chargée : rien à relancer\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:          "relaunch refused",
			script:        goScript{latest: "v0.1.3"},
			launchAnswers: []error{errors.New("Kickstart failed: 5: Input/output error")},
			wantCode:      1,
			wantStdout:    "automation mise à jour : développement → v0.1.3\n",
			wantStderr: func(string, string) string {
				return "relance de l'horloge refusée par launchctl (Kickstart failed: 5: Input/output error)\n"
			},
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:        "running binary is another file",
			script:      goScript{latest: "v0.1.3"},
			otherBinary: true,
			wantStdout:  "automation mise à jour : développement → v0.1.3\nhorloge relancée\n",
			wantStderr: func(exe, installed string) string {
				return "attention : « " + exe + " » n'est pas le binaire remplacé (« " + installed + " ») : vérifie le PATH et ProgramArguments[0] du plist\n"
			},
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:            "running binary linked to the replaced file warns nothing",
			script:          goScript{latest: "v0.1.3"},
			symlinkToIt:     true,
			wantStdout:      "automation mise à jour : développement → v0.1.3\nhorloge relancée\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:        "a local build of the release is up to date",
			before:      &debug.BuildInfo{Main: debug.Module{Version: "v0.1.3+dirty"}},
			script:      goScript{latest: "v0.1.3"},
			wantStdout:  "automation déjà à jour (v0.1.3+dirty)\n",
			wantGoCalls: "list",
		},
		{
			name:     "latest answer unreadable",
			script:   goScript{listOut: "{\"Path\":\"x\""},
			wantCode: 1,
			wantStderr: func(string, string) string {
				return fmt.Sprintf("dernière version introuvable (réponse de go inexploitable : %q)\n", "{\"Path\":\"x\"")
			},
			wantGoCalls: "list",
		},
		{
			name:     "latest answer without a version",
			script:   goScript{listOut: "{\"Path\":\"github.com/joyearnaud/automations\"}"},
			wantCode: 1,
			wantStderr: func(string, string) string {
				return fmt.Sprintf("dernière version introuvable (réponse de go sans version : %q)\n", "{\"Path\":\"github.com/joyearnaud/automations\"}")
			},
			wantGoCalls: "list",
		},
		{
			name:            "go env refused skips the replaced-file check",
			script:          goScript{latest: "v0.1.3", envErr: errors.New("exit status 1")},
			wantStdout:      "automation mise à jour : développement → v0.1.3\nhorloge relancée\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:            "replaced file gone warns nothing",
			script:          goScript{latest: "v0.1.3"},
			removeInstalled: true,
			wantStdout:      "automation mise à jour : développement → v0.1.3\nhorloge relancée\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
		{
			name:            "running binary gone warns nothing",
			script:          goScript{latest: "v0.1.3"},
			missingBinary:   true,
			wantStdout:      "automation mise à jour : développement → v0.1.3\nhorloge relancée\n",
			wantGoCalls:     "list; install; env",
			wantLaunchCalls: "launchctl kickstart -k " + domain + "/" + state.LaunchdLabel,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			installed, env := installedBinary(t)
			c.script.env = env
			stubBuildInfo(t, c.before)

			// The running binary: the replaced file by default.
			origExecutable, origLaunchctl := executablePath, launchctl
			t.Cleanup(func() { executablePath, launchctl = origExecutable, origLaunchctl })
			exe := installed
			switch {
			case c.otherBinary:
				exe = filepath.Join(t.TempDir(), "automation")
				if err := os.WriteFile(exe, []byte("ancien"), 0o755); err != nil {
					t.Fatal(err)
				}
			case c.symlinkToIt:
				exe = filepath.Join(t.TempDir(), "automation")
				if err := os.Symlink(installed, exe); err != nil {
					t.Fatal(err)
				}
			case c.removeInstalled:
				if err := os.Remove(installed); err != nil {
					t.Fatal(err)
				}
			case c.missingBinary:
				exe = filepath.Join(t.TempDir(), "absent")
			}
			executablePath = func() (string, error) { return exe, nil }
			var launchCalls [][]string
			answers := c.launchAnswers
			if len(answers) == 0 {
				answers = []error{nil} // launchctl accepts the kickstart
			}
			launchctl = launchctlScript(&launchCalls, answers...)

			var goCalls [][]string
			stubGo(t, &goCalls, c.script)

			var out, errb bytes.Buffer
			code := upgrade(&out, &errb)
			if code != c.wantCode {
				t.Errorf("upgrade = %d, want %d (stdout = %q, stderr = %q)", code, c.wantCode, out.String(), errb.String())
			}
			if got := out.String(); got != c.wantStdout {
				t.Errorf("stdout = %q, want %q", got, c.wantStdout)
			}
			wantStderr := ""
			if c.wantStderr != nil {
				wantStderr = c.wantStderr(exe, installed)
			}
			if got := errb.String(); got != wantStderr {
				t.Errorf("stderr = %q, want %q", got, wantStderr)
			}
			if got := goCallsLine(goCalls); got != c.wantGoCalls {
				t.Errorf("go calls = %q, want %q", got, c.wantGoCalls)
			}
			if got := callsLine(launchCalls); got != c.wantLaunchCalls {
				t.Errorf("launchctl calls = %q, want %q", got, c.wantLaunchCalls)
			}
		})
	}
}

// TestUpgrade_installsTheDocumentedTarget verifies the go invocations carry
// the module path and @latest, so the command installs what the
// documentation tells readers to type.
func TestUpgrade_installsTheDocumentedTarget(t *testing.T) {
	_, env := installedBinary(t)
	stubBuildInfo(t, &debug.BuildInfo{Main: debug.Module{Version: "v0.1.2"}})
	var goCalls [][]string
	stubGo(t, &goCalls, goScript{latest: "v0.1.3", env: env})
	origExecutable, origLaunchctl := executablePath, launchctl
	t.Cleanup(func() { executablePath, launchctl = origExecutable, origLaunchctl })
	// The running binary cannot be resolved: the informational check is
	// skipped, the upgrade still succeeds.
	executablePath = func() (string, error) { return "", errors.New("non vérifié") }
	var launchCalls [][]string
	launchctl = launchctlRecorder(&launchCalls, "", nil)

	var out, errb bytes.Buffer
	if code := upgrade(&out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("upgrade = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	want := "list -m -json " + modulePath + latestQuery + "; install " + modulePath + "/cmd/automation@v0.1.3" + "; env -json GOBIN GOPATH"
	if got := callsLine(goCalls); got != want {
		t.Errorf("go calls = %q, want %q", got, want)
	}
}

func TestHomebrewManaged(t *testing.T) {
	for _, c := range []struct {
		path string
		want bool
	}{
		{"/opt/homebrew/Cellar/automation/0.1.9/bin/automation", true},
		{"/usr/local/Cellar/automation/0.1.9/bin/automation", true},
		{"/opt/homebrew/Cellar/othertool/0.1.9/bin/othertool", false},
		{"/Users/x/go/bin/automation", false},
	} {
		if got := homebrewManaged(c.path); got != c.want {
			t.Errorf("homebrewManaged(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

// TestUpgrade_refusesHomebrewBinary verifies that a binary Homebrew manages
// is never overwritten by go install: the command refuses before touching go
// or the clock, whether the running path is the Cellar file or a link to it.
func TestUpgrade_refusesHomebrewBinary(t *testing.T) {
	const refusal = "automation est installé par Homebrew : lancez « brew upgrade automation »\n"
	cellar := filepath.Join(t.TempDir(), "Cellar", "automation", "0.1.9", "bin", "automation")
	if err := os.MkdirAll(filepath.Dir(cellar), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cellar, []byte("binaire"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "bin", "automation")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cellar, link); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, exe string }{
		{"cellar path", cellar},
		{"symlink to cellar", link},
	} {
		t.Run(c.name, func(t *testing.T) {
			stubBuildInfo(t, &debug.BuildInfo{Main: debug.Module{Version: "v0.1.9"}})
			origExecutable, origLaunchctl := executablePath, launchctl
			t.Cleanup(func() { executablePath, launchctl = origExecutable, origLaunchctl })
			executablePath = func() (string, error) { return c.exe, nil }
			var goCalls [][]string
			stubGo(t, &goCalls, goScript{latest: "v0.1.9"})
			var launchCalls [][]string
			launchctl = launchctlRecorder(&launchCalls, "", nil)

			var out, errb bytes.Buffer
			if code := upgrade(&out, &errb); code != 1 {
				t.Errorf("upgrade = %d, want 1 (stdout = %q, stderr = %q)", code, out.String(), errb.String())
			}
			if out.Len() != 0 {
				t.Errorf("stdout = %q, want empty", out.String())
			}
			if got := errb.String(); got != refusal {
				t.Errorf("stderr = %q, want %q", got, refusal)
			}
			if len(goCalls) != 0 {
				t.Errorf("go calls = %v, want none", goCalls)
			}
			if len(launchCalls) != 0 {
				t.Errorf("launchctl calls = %v, want none", launchCalls)
			}
		})
	}
}

func TestGoInstallBin(t *testing.T) {
	for _, c := range []struct {
		name    string
		env     string
		want    string
		wantErr bool
	}{
		{"GOBIN wins", `{"GOBIN":"/out/bin","GOPATH":"/gp:/other"}`, "/out/bin/automation", false},
		{"first GOPATH entry", `{"GOBIN":"","GOPATH":"/gp:/other"}`, "/gp/bin/automation", false},
		{"nothing defined", `{"GOBIN":"","GOPATH":""}`, "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var calls [][]string
			stubGo(t, &calls, goScript{env: c.env})
			got, err := goInstallBin(context.Background())
			if (err != nil) != c.wantErr || got != c.want {
				t.Errorf("goInstallBin = %q, %v; want %q, error %v", got, err, c.want, c.wantErr)
			}
		})
	}
}

// TestGoRun_shellsOutToTheTool exercises the real runner once: it returns
// what the go tool prints, and an error carrying that output when the tool
// refuses.
func TestGoRun_shellsOutToTheTool(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go tool on PATH")
	}
	out, err := goRun(context.Background(), "version")
	if err != nil || !strings.HasPrefix(out, "go version go") {
		t.Errorf("go version = %q, %v", out, err)
	}
	_, err = goRun(context.Background(), "version", "--bogus")
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("a refused call = %v, want an error naming what the tool printed", err)
	}
}
