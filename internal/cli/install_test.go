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

	// First install: the plist is bootstrapped, once.
	var calls [][]string
	var out, errb bytes.Buffer
	code := installCmd(&out, &errb, plist, "fr.test", launchctlRecorder(&calls, "", nil))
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
		code = installCmd(&out, &errb, plist, "fr.test", launchctlScript(&calls, errors.New(answer), nil))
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
	code = installCmd(&out, &errb, plist, "fr.test", launchctlScript(&calls,
		errors.New("Bootstrap failed: 5: Input/output error"), errors.New("Could not find service \"fr.test\" in domain for uid: 501")))
	want := "chargement de l'horloge refusé par launchctl (Bootstrap failed: 5: Input/output error), redémarrage impossible (Could not find service \"fr.test\" in domain for uid: 501)\n"
	if code != 1 || len(calls) != 2 || out.Len() != 0 || errb.String() != want {
		t.Errorf("refused kickstart = %d, calls = %v, stdout = %q, stderr = %q", code, calls, out.String(), errb.String())
	}

	// Any other refusal is a failure: no kickstart, nothing on stdout.
	calls = nil
	out.Reset()
	errb.Reset()
	code = installCmd(&out, &errb, plist, "fr.test", launchctlRecorder(&calls, "", errors.New("Bootstrap failed: 2: No such file or directory")))
	if code != 1 || len(calls) != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "Bootstrap failed: 2") {
		t.Errorf("refused bootstrap = %d, calls = %v, stdout = %q, stderr = %q", code, calls, out.String(), errb.String())
	}

	// Without the plist: the model is named, and launchd is not touched.
	calls = nil
	errb.Reset()
	missing := filepath.Join(t.TempDir(), "missing.plist")
	code = installCmd(&out, &errb, missing, "fr.test", launchctlRecorder(&calls, "", nil))
	want = "plist « " + missing + " » introuvable: recopier le modèle `examples/launchd/fr.test.plist` dans `~/Library/LaunchAgents` en adaptant les chemins (launchd ne développe ni `~` ni `$HOME`), puis relancer `automation install`\n"
	if code != 1 || len(calls) != 0 || errb.String() != want {
		t.Errorf("missing plist = %d, calls = %v, stderr = %q", code, calls, errb.String())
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

// TestRun_installUninstall goes through Run: the production plist under
// ~/Library/LaunchAgents and the production label, with a launchctl that
// records instead of touching launchd.
// TestRun_installWithoutThePlist is the fresh machine: the binary is
// installed, the plist is not. install refuses, says where the model is and
// where it goes, and never reaches launchd.
func TestRun_installWithoutThePlist(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))
	original := launchctl
	t.Cleanup(func() { launchctl = original })
	var calls [][]string
	launchctl = launchctlRecorder(&calls, "", nil)
	var out, errb bytes.Buffer
	if code := Run([]string{"install"}, &out, &errb); code != 1 || len(calls) != 0 || out.Len() != 0 {
		t.Errorf("install without the plist = %d, calls = %v, stdout = %q", code, calls, out.String())
	}
	want := "plist « " + filepath.Join(home, "Library", "LaunchAgents", "fr.arnaudjoye.automations.plist") +
		" » introuvable: recopier le modèle `examples/launchd/fr.arnaudjoye.automations.plist` dans `~/Library/LaunchAgents`" +
		" en adaptant les chemins (launchd ne développe ni `~` ni `$HOME`), puis relancer `automation install`\n"
	if errb.String() != want {
		t.Errorf("stderr = %q, want %q", errb.String(), want)
	}
}

func TestRun_installUninstall(t *testing.T) {
	home := filepath.Join(t.TempDir(), "Jean Pierre")
	t.Setenv("HOME", home)
	t.Setenv("AUTOMATIONS_STATE_DIR", filepath.Join(home, "state"))
	original := launchctl
	t.Cleanup(func() { launchctl = original })
	var calls [][]string
	launchctl = launchctlRecorder(&calls, "", nil)

	var out, errb bytes.Buffer
	if code := Run([]string{"install"}, &out, &errb); code != 1 || len(calls) != 0 {
		t.Errorf("install without the plist = %d, calls = %v, stderr = %q", code, calls, errb.String())
	}

	plist := filepath.Join(home, "Library", "LaunchAgents", "fr.arnaudjoye.automations.plist")
	if err := os.MkdirAll(filepath.Dir(plist), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plist, []byte("<plist/>"), 0o644); err != nil {
		t.Fatal(err)
	}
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
	if got := callsLine(calls); got != "launchctl bootout "+domain+"/fr.arnaudjoye.automations" {
		t.Errorf("calls = %q", got)
	}
}

// TestPlist_template reads the model a reader copies: it is a plist
// plutil accepts, and launchd — which expands neither ~ nor $HOME — finds
// only absolute paths in it. The one home it names is the placeholder the
// reader replaces.
func TestPlist_template(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "launchd", "fr.arnaudjoye.automations.plist")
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
		{"Label", `<string>fr\.arnaudjoye\.automations</string>`},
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
