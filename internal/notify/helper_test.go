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

	"github.com/joyearnaud/automations/internal/notify"
)

// fakeOpen writes an executable sh script standing in for /usr/bin/open: it
// records its arguments (one per line, plus whether -W and -a came first),
// then writes body to the status file — the last argument — so Notify can
// read the helper's answer.
func fakeOpen(t *testing.T, status string, body string) (notify.Helper, string) {
	t.Helper()
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	// open receives: -W -a <app> --args <status> <message> <title> <subtitle>;
	// $5 is the status file.
	script := "#!/bin/sh\n" + body + "\nprintf '%s\\n' \"$@\" > \"" + argsFile + "\"\nprintf '%s' \"" + status + "\" > \"$5\"\n"
	path := filepath.Join(dir, "open")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return notify.Helper{Path: "/x/AutomationNotifier.app", OpenPath: path}, argsFile
}

// Notify launches the helper through open -W -a with the status file and the
// message, title and subtitle as arguments — clipped and flattened like the
// osascript texts — and succeeds when the helper wrote "ok".
func TestHelper_passesClippedArgumentsAndReadsOk(t *testing.T) {
	h, argsFile := fakeOpen(t, "ok", "")
	n := notify.Notification{
		Title:    `Contrôle "SAUVEGARDE"`,
		Subtitle: strings.Repeat("s", 81),
		Message:  "ligne 1\nligne 2",
	}
	if err := h.Notify(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(lines) != 8 {
		t.Fatalf("open arguments = %q, want 8 lines", lines)
	}
	if lines[0] != "-W" || lines[1] != "-a" || lines[2] != "/x/AutomationNotifier.app" || lines[3] != "--args" {
		t.Errorf("open arguments = %q, want -W -a <app> --args", lines)
	}
	if !strings.HasSuffix(lines[4], ".status") {
		t.Errorf("status file = %q, want a temp .status file", lines[4])
	}
	want := []string{"ligne 1 ligne 2", `Contrôle "SAUVEGARDE"`, strings.Repeat("s", 80) + "…"}
	for i, w := range want {
		if lines[5+i] != w {
			t.Errorf("argument %d = %q, want %q", 6+i, lines[5+i], w)
		}
	}
}

// A helper that reports a refusal — an empty file, or the message macOS
// gave — makes Notify fail with that message.
func TestHelper_refusalIsAnError(t *testing.T) {
	h, _ := fakeOpen(t, "notifications refusées pour Automation", "")
	err := h.Notify(context.Background(), notify.Notification{Title: "N", Message: "m"})
	if err == nil || !strings.Contains(err.Error(), "notifications refusées pour Automation") {
		t.Errorf("err = %v, want the refusal text in it", err)
	}
	h, _ = fakeOpen(t, "", "")
	err = h.Notify(context.Background(), notify.Notification{Title: "N", Message: "m"})
	if err == nil || !strings.Contains(err.Error(), "refus sans message") {
		t.Errorf("err = %v, want the empty refusal named", err)
	}
}

// A call that does not end is cut by the guard delay with its process group;
// open's own failure carries its output.
func TestHelper_guardDelayAndOpenFailure(t *testing.T) {
	h, _ := fakeOpen(t, "", `echo "open broke" >&2; exit 1`)
	err := h.Notify(context.Background(), notify.Notification{Title: "N", Message: "m"})
	if err == nil || !strings.Contains(err.Error(), "open broke") {
		t.Errorf("err = %v, want open's output in it", err)
	}

	pidFile := filepath.Join(t.TempDir(), "pid")
	h, _ = fakeOpen(t, "", "sleep 300 &\necho $! > \""+pidFile+"\"\nwait")
	h.Timeout = time.Second
	start := time.Now()
	err = h.Notify(context.Background(), notify.Notification{Title: "N", Message: "m"})
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("the call lasted %s: the guard delay did not cut it", elapsed)
	}
	if err == nil || err.Error() != "notificateur: délai de garde de 1 s dépassé" {
		t.Errorf("err = %v, want the guard delay named", err)
	}
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the fake never started its child: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("pid file = %q", raw)
	}
	deadline := time.Now().Add(2 * time.Second)
	for syscall.Kill(pid, 0) == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if err := syscall.Kill(pid, 0); err == nil {
		syscall.Kill(pid, syscall.SIGKILL)
		t.Errorf("the fake's child %d survived the guard delay", pid)
	}
}

// The helper source compiles with swiftc, and carries the .command path as a
// Swift string literal.
func TestHelperSource_compilesWithSwiftc(t *testing.T) {
	for name, path := range map[string]string{
		"plain":  "/Users/x/.local/state/automations/open-automation.command",
		"quotes": `/Users/x/Jean "JP" /open-automation.command`,
	} {
		dir := t.TempDir()
		src := filepath.Join(dir, "main.swift")
		if err := os.WriteFile(src, []byte(notify.HelperSource(path, "/opt/bin/automation")), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, "AutomationNotifier")
		cmd := exec.Command("swiftc", "-O", src, "-o", out, "-framework", "UserNotifications")
		if combined, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: swiftc refuses the helper source (%v): %s", name, err, combined)
		}
	}
}
