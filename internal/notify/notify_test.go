package notify_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
)

// fakeOsaScript writes an executable sh script standing in for osascript —
// body, then its arguments one per line in <script>.args — and returns the
// OsaScript running it with the path of that file.
func fakeOsaScript(t *testing.T, body string) (notify.OsaScript, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "osascript")
	script := "#!/bin/sh\n" + body + "\nprintf '%s\\n' \"$@\" > \"$0.args\"\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return notify.OsaScript{Path: path}, path + ".args"
}

// Quotes and backslashes are escaped for AppleScript, tabs and line breaks
// become spaces, and the clauses come in the order osascript expects.
func TestScript_escapesAndOrdersTheClauses(t *testing.T) {
	n := notify.Notification{
		Title:    `Control "BACKUP"`,
		Subtitle: `C:\runs\3`,
		Message:  "line 1\nline\t2 \"end\"",
	}
	want := `display notification "line 1 line 2 \"end\"" with title "Control \"BACKUP\"" subtitle "C:\\runs\\3" sound name "default"`
	if got := notify.Script(n); got != want {
		t.Errorf("Script =\n%s\nwant\n%s", got, want)
	}
}

func TestScript_omitsAnEmptySubtitle(t *testing.T) {
	want := `display notification "m" with title "N" sound name "default"`
	if got := notify.Script(notify.Notification{Title: "N", Message: "m"}); got != want {
		t.Errorf("Script = %q, want %q", got, want)
	}
}

// A text is cut to its ceiling in runes — 200 for the message, 80 for the
// title and the subtitle — and ends with "…"; one of exactly the ceiling is
// kept whole. The cut comes before the escaping, so it never splits one: the
// 200th rune of the message here is a backslash.
func TestScript_clipsLongTexts(t *testing.T) {
	n := notify.Notification{
		Title:    strings.Repeat("t", 80),
		Subtitle: strings.Repeat("s", 81),
		Message:  strings.Repeat("ü", 199) + `\` + strings.Repeat("x", 40),
	}
	want := `display notification "` + strings.Repeat("ü", 199) + `\\…" with title "` + strings.Repeat("t", 80) + `" subtitle "` + strings.Repeat("s", 80) + `…" sound name "default"`
	if got := notify.Script(n); got != want {
		t.Errorf("Script =\n%s\nwant\n%s", got, want)
	}
}

// osascript receives two arguments, -e and the script: one string, which no
// shell reinterprets.
func TestOsaScript_passesTheScriptAsOneArgument(t *testing.T) {
	osa, argsFile := fakeOsaScript(t, "")
	if err := osa.Notify(context.Background(), notify.Notification{Title: `Say "no"`, Message: `c:\x`}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	want := "-e\n" + `display notification "c:\\x" with title "Say \"no\"" sound name "default"` + "\n"
	if string(raw) != want {
		t.Errorf("arguments = %q, want %q", raw, want)
	}
}

// The error of a failed osascript carries what it printed: that is all the
// log line of a lost notification will have to say.
func TestOsaScript_failureCarriesTheOutput(t *testing.T) {
	osa, _ := fakeOsaScript(t, `echo "execution error: Not authorized to send Apple events to System Events. (-1743)" >&2; exit 1`)
	err := osa.Notify(context.Background(), notify.Notification{Title: "N", Message: "m"})
	if err == nil || !strings.Contains(err.Error(), "execution error: Not authorized to send Apple events to System Events. (-1743)") {
		t.Errorf("err = %v, want osascript's output in it", err)
	}
}

// A call that does not end is cut by the guard delay, its process group
// with it: a child left alive would keep the output pipes open, and the
// call with them. The fake forks a child and names it — `sleep 300`, never
// `sleep 30`: runner_test.go skips one of its tests while any process of
// that name runs on the machine, and the packages run together; a script
// written a moment ago takes a few hundred milliseconds to run its first
// line on macOS, hence a guard delay of one second and not less.
func TestOsaScript_guardDelayCutsTheCall(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	osa, _ := fakeOsaScript(t, "sleep 300 &\necho $! > \""+pidFile+"\"\nwait")
	osa.Timeout = time.Second
	start := time.Now()
	err := osa.Notify(context.Background(), notify.Notification{Title: "N", Message: "m"})
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("the call lasted %s: the guard delay did not cut it", elapsed)
	}
	if err == nil || err.Error() != "osascript: guard delay of 1 s exceeded" {
		t.Errorf("err = %v, want the guard delay named, in seconds as the tool writes it", err)
	}
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the fake never started its child: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("pid file = %q", raw)
	}
	// A killed orphan lingers as a zombie until launchd reaps it.
	deadline := time.Now().Add(2 * time.Second)
	for syscall.Kill(pid, 0) == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if err := syscall.Kill(pid, 0); err == nil {
		syscall.Kill(pid, syscall.SIGKILL)
		t.Errorf("the fake's child %d survived the guard delay", pid)
	}
}

// Every script is one the AppleScript compiler accepts: a syntax error
// would leave no banner at all. osacompile compiles without running, so
// nothing is posted.
func TestScript_compilesAsAppleScript(t *testing.T) {
	cases := map[string]notify.Notification{
		"all three":   {Title: `Control "BACKUP"`, Subtitle: `C:\runs\3`, Message: "line 1\nline\t2 \"end\" 🟢"},
		"no subtitle": {Title: "N", Message: "m"},
		"cut texts":   {Title: strings.Repeat("t", 90), Subtitle: strings.Repeat("s", 90), Message: strings.Repeat("ü", 250) + `\`},
	}
	for name, n := range cases {
		out := filepath.Join(t.TempDir(), "out.scpt")
		cmd := exec.Command("/usr/bin/osacompile", "-o", out, "-e", notify.Script(n))
		if combined, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: osacompile refuses the script (%v): %s\nscript: %s", name, err, combined, notify.Script(n))
		}
	}
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	err := (notify.OsaScript{Path: "/nonexistent-osascript"}).Notify(context.Background(), notify.Notification{Title: "t", Message: "m"})
	if err == nil || !strings.HasPrefix(err.Error(), "osascript a échoué (") {
		t.Errorf("Notify = %v", err)
	}
	// One helper error pinned verbatim: the missing-app one, the first a
	// helper without a bundle returns.
	if err := (notify.Helper{Path: ""}).Notify(context.Background(), notify.Notification{Title: "t", Message: "m"}); err == nil || err.Error() != "notificateur: application absente" {
		t.Errorf("Helper.Notify = %v", err)
	}
}
