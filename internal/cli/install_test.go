package cli

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/state"
)

// launchctlRecorder returns a launchctl runner that appends every call to
// calls and always answers out, err.
func launchctlRecorder(calls *[][]string, out string, err error) func(name string, args ...string) (string, error) {
	return func(name string, args ...string) (string, error) {
		*calls = append(*calls, append([]string{name}, args...))
		return out, err
	}
}

// launchctlScript returns a launchctl runner that appends every call to
// calls and answers the nth call with answers[n-1] and no output (the last
// answer again afterwards).
func launchctlScript(calls *[][]string, answers ...error) func(name string, args ...string) (string, error) {
	return func(name string, args ...string) (string, error) {
		*calls = append(*calls, append([]string{name}, args...))
		answer := answers[len(answers)-1]
		if len(*calls) <= len(answers) {
			answer = answers[len(*calls)-1]
		}
		return "", answer
	}
}

// callsLine renders every recorded call as a command line, joined by "; ".
func callsLine(calls [][]string) string {
	lines := make([]string, len(calls))
	for i, call := range calls {
		lines[i] = strings.Join(call, " ")
	}
	return strings.Join(lines, "; ")
}

func TestInstallUninstall(t *testing.T) {
	// install creates the state root: keep it inside the test directory.
	stateRoot := filepath.Join(t.TempDir(), "state")
	t.Setenv("AUTOMATIONS_STATE_DIR", stateRoot)
	plist := filepath.Join(t.TempDir(), "x.plist")
	if err := os.WriteFile(plist, []byte("<plist/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	domain := "gui/" + strconv.Itoa(os.Getuid())
	resolveBin := func() (string, error) { return "/opt/test/bin/automation", nil }

	// First install: the plist is bootstrapped, once.
	var calls [][]string
	var out, errb bytes.Buffer
	code := installCmd(&out, &errb, plist, "fr.test", "/usr/bin:/bin", resolveBin, launchctlRecorder(&calls, "", nil))
	if code != 0 || !strings.Contains(out.String(), "horloge installée") {
		t.Errorf("install = %d %q %q", code, out.String(), errb.String())
	}
	if want := "launchctl bootstrap " + domain + " " + plist; len(calls) != 1 || strings.Join(calls[0], " ") != want {
		t.Errorf("calls = %v, want only %q", calls, want)
	}
	if _, err := os.Stat(stateRoot); err != nil {
		t.Errorf("state root not created: %v", err)
	}

	// Already loaded, by launchctl's code or by its word: the agent is
	// kickstarted instead, and the install succeeds once the kickstart did.
	for _, answer := range []string{"Bootstrap failed: 5: Input/output error", "service already loaded"} {
		calls = nil
		out.Reset()
		errb.Reset()
		code = installCmd(&out, &errb, plist, "fr.test", "/usr/bin:/bin", resolveBin, launchctlScript(&calls, errors.New(answer), nil))
		if code != 0 || !strings.Contains(out.String(), "horloge installée") || errb.Len() != 0 {
			t.Errorf("re-install after %q = %d %q %q", answer, code, out.String(), errb.String())
		}
		if got := callsLine(calls); got != "launchctl bootstrap "+domain+" "+plist+"; launchctl kickstart -k "+domain+"/fr.test" {
			t.Errorf("after %q: calls = %q", answer, got)
		}
	}

	// The kickstart is refused as well: nothing runs the current binary, so
	// the install fails with both answers and nothing on stdout.
	calls = nil
	out.Reset()
	errb.Reset()
	code = installCmd(&out, &errb, plist, "fr.test", "/usr/bin:/bin", resolveBin, launchctlScript(&calls,
		errors.New("Bootstrap failed: 5: Input/output error"), errors.New("Could not find service \"fr.test\" in domain for uid: 501")))
	want := "chargement de l'horloge refusé par launchctl (Bootstrap failed: 5: Input/output error), redémarrage impossible (Could not find service \"fr.test\" in domain for uid: 501)\n"
	if code != 1 || len(calls) != 2 || out.Len() != 0 || errb.String() != want {
		t.Errorf("refused kickstart = %d, calls = %v, stdout = %q, stderr = %q", code, calls, out.String(), errb.String())
	}

	// Any other refusal is a failure: no kickstart, nothing on stdout.
	calls = nil
	out.Reset()
	errb.Reset()
	code = installCmd(&out, &errb, plist, "fr.test", "/usr/bin:/bin", resolveBin, launchctlRecorder(&calls, "", errors.New("Bootstrap failed: 2: No such file or directory")))
	if code != 1 || len(calls) != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "Bootstrap failed: 2") {
		t.Errorf("refused bootstrap = %d, calls = %v, stdout = %q, stderr = %q", code, calls, out.String(), errb.String())
	}

	// uninstall of an agent that is not loaded is a success, whether
	// launchctl's text came through its output or its exit status.
	for _, answer := range []struct {
		out string
		err error
	}{
		{"", errors.New("Could not find service")},
		{"Could not find service \"fr.test\" in domain for uid: " + strconv.Itoa(os.Getuid()), errors.New("exit status 113")},
	} {
		calls = nil
		out.Reset()
		errb.Reset()
		code = uninstallCmd(&out, &errb, "fr.test", launchctlRecorder(&calls, answer.out, answer.err))
		if code != 0 || !strings.Contains(out.String(), "horloge déjà absente") {
			t.Errorf("uninstall of an absent agent (%q, %v) = %d %q %q", answer.out, answer.err, code, out.String(), errb.String())
		}
		if got := callsLine(calls); got != "launchctl bootout "+domain+"/fr.test" {
			t.Errorf("calls = %q, want bootout only", got)
		}
	}
	calls = nil
	out.Reset()
	code = uninstallCmd(&out, &errb, "fr.test", launchctlRecorder(&calls, "", nil))
	if code != 0 || !strings.Contains(out.String(), "horloge désinstallée") {
		t.Errorf("uninstall = %d %q %q", code, out.String(), errb.String())
	}
	calls = nil
	out.Reset()
	errb.Reset()
	code = uninstallCmd(&out, &errb, "fr.test", launchctlRecorder(&calls, "", errors.New("Boot-out failed: 5: Input/output error")))
	if code != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "Boot-out failed") {
		t.Errorf("refused bootout = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
}

// TestRun_installGeneratesPlist is the fresh machine: the binary is installed,
// the plist is not. install generates a valid plist, prints where it was
// written, and bootstraps the agent.
func TestRun_installGeneratesPlist(t *testing.T) {
	home := t.TempDir()
	stateRoot := filepath.Join(home, "state")
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", stateRoot)
	t.Setenv("PATH", "/custom/bin:/usr/bin:/bin")

	origLaunchctl := launchctl
	origExecutable := executablePath
	t.Cleanup(func() {
		launchctl = origLaunchctl
		executablePath = origExecutable
	})
	var calls [][]string
	launchctl = launchctlRecorder(&calls, "", nil)
	executablePath = func() (string, error) { return "/opt/test/bin/automation", nil }

	var out, errb bytes.Buffer
	code := Run([]string{"install"}, &out, &errb)
	plistPath := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	if code != 0 || errb.Len() != 0 {
		t.Fatalf("install = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	wantGenerated := "plist généré : " + plistPath + " — ajustable à la main"
	if !strings.Contains(out.String(), wantGenerated) {
		t.Errorf("stdout = %q, want substring %q", out.String(), wantGenerated)
	}
	if !strings.Contains(out.String(), "horloge installée") {
		t.Errorf("stdout = %q, want substring %q", out.String(), "horloge installée")
	}
	domain := "gui/" + strconv.Itoa(os.Getuid())
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], []string{"launchctl", "bootstrap", domain, plistPath}) {
		t.Errorf("calls = %v, want single bootstrap of %q", calls, plistPath)
	}
	if lintOut, err := exec.Command("plutil", "-lint", plistPath).CombinedOutput(); err != nil {
		t.Errorf("plutil refuses generated plist: %v: %s", err, lintOut)
	}
	data, err := os.ReadFile(plistPath)
	if err != nil {
		t.Fatalf("reading generated plist: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "<string>"+state.LaunchdLabel+"</string>") {
		t.Errorf("generated plist lacks label %q:\n%s", state.LaunchdLabel, content)
	}
	progArgsRe := regexp.MustCompile(`<key>ProgramArguments</key>\s*<array>\s*<string>/opt/test/bin/automation</string>\s*<string>tick</string>\s*</array>`)
	if !progArgsRe.MatchString(content) {
		t.Errorf("generated plist lacks expected ProgramArguments:\n%s", content)
	}
	if !strings.Contains(content, "<string>/custom/bin:/usr/bin:/bin</string>") {
		t.Errorf("generated plist lacks captured PATH:\n%s", content)
	}
	logPath := filepath.Join(stateRoot, "launchd.log")
	if !strings.Contains(content, "<string>"+logPath+"</string>") {
		t.Errorf("generated plist lacks log path %q:\n%s", logPath, content)
	}
}

// TestInstall_doesNotOverwriteExistingPlist verifies that an existing plist is
// never overwritten and executablePath is not even called.
func TestInstall_doesNotOverwriteExistingPlist(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))

	plist := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	if err := os.MkdirAll(filepath.Dir(plist), 0o755); err != nil {
		t.Fatal(err)
	}
	const custom = "<!-- hand-edited --><plist/>"
	if err := os.WriteFile(plist, []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	var calls [][]string
	var out, errb bytes.Buffer
	resolveBinary := func() (string, error) {
		return "/opt/test/bin/automation", nil
	}
	code := installCmd(&out, &errb, plist, state.LaunchdLabel, "/usr/bin:/bin", resolveBinary, launchctlRecorder(&calls, "", nil))
	if code != 0 || errb.Len() != 0 {
		t.Fatalf("installCmd = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	if strings.Contains(out.String(), "plist généré") {
		t.Errorf("stdout = %q, should not mention plist generation", out.String())
	}
	wantNotifier := "notificateur installé : " + filepath.Join(home, "state", "AutomationNotifier.app")
	if !strings.Contains(out.String(), wantNotifier) {
		t.Errorf("stdout = %q, want substring %q", out.String(), wantNotifier)
	}
	got, err := os.ReadFile(plist)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != custom {
		t.Errorf("plist overwritten: got %q, want %q", string(got), custom)
	}
}

// TestInstall_emptyPathFallback verifies that an empty PATH falls back to the
// static launchd PATH with expanded absolute home paths (no ~ or $HOME).
func TestInstall_emptyPathFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))

	plist := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	var calls [][]string
	var out, errb bytes.Buffer
	code := installCmd(&out, &errb, plist, state.LaunchdLabel, "", func() (string, error) {
		return "/opt/test/bin/automation", nil
	}, launchctlRecorder(&calls, "", nil))
	if code != 0 || errb.Len() != 0 {
		t.Fatalf("installCmd = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	if lintOut, err := exec.Command("plutil", "-lint", plist).CombinedOutput(); err != nil {
		t.Errorf("plutil refuses generated plist: %v: %s", err, lintOut)
	}
	data, err := os.ReadFile(plist)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	wantPath := defaultLaunchdPath(home)
	if !strings.Contains(content, "<string>"+wantPath+"</string>") {
		t.Errorf("generated plist lacks fallback PATH %q:\n%s", wantPath, content)
	}
	for _, banned := range []string{"~", "$HOME"} {
		if strings.Contains(content, banned) {
			t.Errorf("generated plist contains %q:\n%s", banned, content)
		}
	}
}

// TestInstall_unwritableLaunchAgents verifies that failing to write the plist
// prints the French refusal on stderr, leaves stdout empty, and never invokes
// launchctl.
func TestInstall_unwritableLaunchAgents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))

	launchAgentsDir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(launchAgentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(launchAgentsDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(launchAgentsDir, 0o755) })

	plist := filepath.Join(launchAgentsDir, state.LaunchdPlistName)
	var calls [][]string
	var out, errb bytes.Buffer
	code := installCmd(&out, &errb, plist, state.LaunchdLabel, "/usr/bin:/bin", func() (string, error) {
		return "/opt/test/bin/automation", nil
	}, launchctlRecorder(&calls, "", nil))
	wantPrefix := "écriture du plist « " + plist + " » impossible"
	if code != 1 || len(calls) != 0 || out.Len() != 0 || !strings.Contains(errb.String(), wantPrefix) {
		t.Errorf("unwritable LaunchAgents = %d, calls = %v, stdout = %q, stderr = %q (want %q)", code, calls, out.String(), errb.String(), wantPrefix)
	}
}

// TestInstall_reinstallAfterBinaryMoveKeepsExistingPlist verifies that
// reinstalling after moving the binary preserves the existing plist and
// kickstarts the already-loaded agent.
func TestInstall_reinstallAfterBinaryMoveKeepsExistingPlist(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))

	plist := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	if err := os.MkdirAll(filepath.Dir(plist), 0o755); err != nil {
		t.Fatal(err)
	}
	const oldContent = "<plist><string>/old/bin/automation</string></plist>"
	if err := os.WriteFile(plist, []byte(oldContent), 0o644); err != nil {
		t.Fatal(err)
	}

	var calls [][]string
	var out, errb bytes.Buffer
	code := installCmd(&out, &errb, plist, state.LaunchdLabel, "/usr/bin:/bin", func() (string, error) {
		return "/new/bin/automation", nil
	}, launchctlScript(&calls, errors.New("service already loaded"), nil))
	if code != 0 || errb.Len() != 0 {
		t.Fatalf("installCmd = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	got, err := os.ReadFile(plist)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "/old/bin/automation") || strings.Contains(string(got), "/new/bin/automation") {
		t.Errorf("plist = %q, want original /old/bin/automation preserved", string(got))
	}
	domain := "gui/" + strconv.Itoa(os.Getuid())
	wantCalls := "launchctl bootstrap " + domain + " " + plist + "; launchctl kickstart -k " + domain + "/" + state.LaunchdLabel
	if gotCalls := callsLine(calls); gotCalls != wantCalls {
		t.Errorf("calls = %q, want %q", gotCalls, wantCalls)
	}
}

// TestInstall_executablePathError verifies that a failure resolving the binary
// path while generating a missing plist exits 1 with the French error and
// never calls launchctl.
func TestInstall_executablePathError(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))

	plist := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	var calls [][]string
	var out, errb bytes.Buffer
	code := installCmd(&out, &errb, plist, state.LaunchdLabel, "/usr/bin:/bin", func() (string, error) {
		return "", errors.New("exec path unavailable")
	}, launchctlRecorder(&calls, "", nil))
	if code != 1 || len(calls) != 0 || out.Len() != 0 || !strings.Contains(errb.String(), "chemin du binaire introuvable") {
		t.Errorf("executablePathError = %d, calls = %v, stdout = %q, stderr = %q", code, calls, out.String(), errb.String())
	}
}

// TestRenderLaunchdPlist_xmlEscaping verifies that XML special characters in
// rendered values are escaped and plutil accepts the resulting file.
func TestRenderLaunchdPlist_xmlEscaping(t *testing.T) {
	data, err := renderLaunchdPlist(state.LaunchdLabel, "/opt/bin/automation", "/opt/a&b/bin:/usr/bin", "/tmp/launchd.log")
	if err != nil {
		t.Fatalf("renderLaunchdPlist error: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "/opt/a&amp;b/bin:/usr/bin") {
		t.Errorf("expected &amp; in output:\n%s", content)
	}
	if strings.Contains(content, "/opt/a&b/bin") {
		t.Errorf("found unescaped & in output:\n%s", content)
	}
	p := filepath.Join(t.TempDir(), "escaped.plist")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if lintOut, err := exec.Command("plutil", "-lint", p).CombinedOutput(); err != nil {
		t.Errorf("plutil refuses escaped plist: %v: %s", err, lintOut)
	}
}

// TestRun_installUninstall goes through Run: the production plist under
// ~/Library/LaunchAgents and the production label, with a launchctl that
// records instead of touching launchd.
func TestRun_installUninstall(t *testing.T) {
	home := filepath.Join(t.TempDir(), "Jean Pierre")
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))
	origLaunchctl := launchctl
	origExecutable := executablePath
	t.Cleanup(func() {
		launchctl = origLaunchctl
		executablePath = origExecutable
	})
	var calls [][]string
	launchctl = launchctlRecorder(&calls, "", nil)
	executablePath = func() (string, error) { return "/opt/test/bin/automation", nil }

	var out, errb bytes.Buffer
	plist := filepath.Join(home, "Library", "LaunchAgents", state.LaunchdPlistName)
	domain := "gui/" + strconv.Itoa(os.Getuid())
	if code := Run([]string{"install"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "horloge installée") {
		t.Errorf("install = %d %q %q", code, out.String(), errb.String())
	}
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], []string{"launchctl", "bootstrap", domain, plist}) { // the path with a space is one argument
		t.Errorf("calls = %v, want one bootstrap of %q", calls, plist)
	}
	calls = nil
	out.Reset()
	if code := Run([]string{"uninstall"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "horloge désinstallée") {
		t.Errorf("uninstall = %d %q %q", code, out.String(), errb.String())
	}
	if got := callsLine(calls); got != "launchctl bootout "+domain+"/"+state.LaunchdLabel {
		t.Errorf("calls = %q", got)
	}
}

// TestPlist_template reads the model a reader copies: it is a plist
// plutil accepts, and launchd — which expands neither ~ nor $HOME — finds
// only absolute paths in it. The one home it names is the placeholder the
// reader replaces.
func TestPlist_template(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "launchd", "io.github.joyearnaud.automations.plist")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("plutil", "-lint", path).CombinedOutput(); err != nil {
		t.Errorf("plutil refuses the template: %v: %s", err, out)
	}
	var v any
	if err := xml.Unmarshal(data, &v); err != nil {
		t.Fatalf("the plist is not well-formed XML: %v", err)
	}
	values := regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(string(data), "")
	for _, c := range []struct{ key, value string }{
		{"Label", `<string>io\.github\.joyearnaud\.automations</string>`},
		{"ProgramArguments", `<array>\s*<string>/Users/your-name/go/bin/automation</string>\s*<string>tick</string>\s*</array>`},
		{"StartInterval", `<integer>60</integer>`},
		{"RunAtLoad", `<true/>`},
		{"AbandonProcessGroup", `<true/>`},
		{"EnvironmentVariables", `<dict>\s*<key>PATH</key>\s*<string>/opt/homebrew/bin:/usr/local/bin:/Users/your-name/\.pi/agent/bin:/Users/your-name/\.ante/bin:/Users/your-name/bin:/usr/bin:/bin</string>\s*</dict>`},
		{"StandardOutPath", `<string>/Users/your-name/\.local/state/automations/launchd\.log</string>`},
		{"StandardErrorPath", `<string>/Users/your-name/\.local/state/automations/launchd\.log</string>`},
	} {
		re := regexp.MustCompile(`<key>` + regexp.QuoteMeta(c.key) + `</key>\s*` + c.value)
		if !re.MatchString(values) {
			t.Errorf("the template lacks %s followed by %s", c.key, c.value)
		}
	}
	for _, banned := range []string{"~", "$HOME"} {
		if strings.Contains(values, banned) {
			t.Errorf("a value of the template relies on %q: launchd expands nothing", banned)
		}
	}
	homes := map[string]bool{}
	for _, m := range regexp.MustCompile(`/Users/[A-Za-z0-9._-]+`).FindAllString(values, -1) {
		homes[m] = true
	}
	if len(homes) != 1 || !homes["/Users/your-name"] {
		t.Errorf("the homes the template names = %v, want the placeholder alone", homes)
	}
	for _, m := range regexp.MustCompile(`<string>(/[^<]*)</string>`).FindAllStringSubmatch(values, -1) {
		if !filepath.IsAbs(m[1]) {
			t.Errorf("%q is not an absolute path", m[1])
		}
	}
}
