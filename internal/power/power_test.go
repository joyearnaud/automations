package power_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/power"
)

func writeStub(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func waitForFile(t *testing.T, path string) string {
	t.Helper()
	// Generous ceiling: the stub is a shell script spawned while the other
	// packages' tests load the machine. The green path returns as soon as the
	// file exists; only a stub that never answers pays the whole wait.
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(b), "\n") {
			return strings.TrimSpace(string(b))
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", path)
	return ""
}

func TestCaffeinate_acquirePassesFlagsAndReleaseStopsChild(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	pidFile := filepath.Join(dir, "pid")
	stub := writeStub(t, "caffeinate", `
printf '%s\n' "$*" > "`+argsFile+`"
printf '%s\n' "$$" > "`+pidFile+`"
exec sleep 600
`)

	c := power.Caffeinate{Path: stub}
	release, err := c.Acquire(context.Background(), 4242)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}

	if got := waitForFile(t, argsFile); got != "-i -s -w 4242" {
		t.Errorf("argv = %q, want %q", got, "-i -s -w 4242")
	}
	pidStr := waitForFile(t, pidFile)
	childPID, err := strconv.Atoi(pidStr)
	if err != nil {
		t.Fatalf("parse child pid %q: %v", pidStr, err)
	}
	if err := syscall.Kill(childPID, 0); err != nil {
		t.Fatalf("child pid %d not alive before release: %v", childPID, err)
	}

	release()

	if err := syscall.Kill(childPID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("child pid %d kill(0) after release = %v, want ESRCH", childPID, err)
	}
}

func TestCaffeinate_releaseIdempotentAndEscalatesToSIGKILL(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	stub := writeStub(t, "caffeinate", `
trap '' TERM
printf '%s\n' "$$" > "`+pidFile+`"
while true; do sleep 1; done
`)

	c := power.Caffeinate{Path: stub, ReleaseGrace: 100 * time.Millisecond}
	release, err := c.Acquire(context.Background(), os.Getpid())
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	childPID, err := strconv.Atoi(waitForFile(t, pidFile))
	if err != nil {
		t.Fatalf("parse child pid: %v", err)
	}

	start := time.Now()
	release()
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("release took %v, want < 1s", elapsed)
	}
	if err := syscall.Kill(childPID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("child pid %d kill(0) after SIGKILL escalation = %v, want ESRCH", childPID, err)
	}

	// Second release must be a safe no-op.
	release()
}

func TestCaffeinate_rejectsInvalidPIDCancelledCtxAndMissingBinary(t *testing.T) {
	sentinel := filepath.Join(t.TempDir(), "ran")
	stub := writeStub(t, "caffeinate", `touch "`+sentinel+`"`)
	c := power.Caffeinate{Path: stub}

	if rel, err := c.Acquire(context.Background(), 0); err == nil || rel != nil {
		t.Errorf("pid 0: got (non-nil=%v, %v), want error", rel != nil, err)
	}
	if rel, err := c.Acquire(context.Background(), -5); err == nil || rel != nil {
		t.Errorf("pid -5: got (non-nil=%v, %v), want error", rel != nil, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if rel, err := c.Acquire(ctx, os.Getpid()); err == nil || rel != nil {
		t.Errorf("cancelled ctx: got (non-nil=%v, %v), want error", rel != nil, err)
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Errorf("stub ran despite invalid pid or cancelled ctx")
	}

	missing := power.Caffeinate{Path: filepath.Join(t.TempDir(), "nope")}
	if rel, err := missing.Acquire(context.Background(), os.Getpid()); err == nil || rel != nil || !strings.Contains(err.Error(), "cannot run caffeinate") {
		t.Errorf("missing binary: got (non-nil=%v, %v), want error mentioning cannot run caffeinate", rel != nil, err)
	}
}

func TestMacOSChecker_acShortCircuitsWithoutRunningIOReg(t *testing.T) {
	sentinel := filepath.Join(t.TempDir(), "ioreg-ran")
	pmset := writeStub(t, "pmset", `printf "Now drawing from 'AC Power'\n"`)
	ioreg := writeStub(t, "ioreg", `touch "`+sentinel+`"; printf '  |   "AppleClamshellState" = Yes\n'`)

	ch := power.MacOSChecker{PMSetPath: pmset, IORegPath: ioreg}
	closed, err := ch.LidClosedOnBattery(context.Background())
	if err != nil || closed {
		t.Errorf("AC power = (%v, %v), want (false, nil)", closed, err)
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Errorf("ioreg ran on AC power, want short-circuit")
	}
}

func TestMacOSChecker_batteryLidClosedAndLidOpen(t *testing.T) {
	pmset := writeStub(t, "pmset", `printf "Now drawing from 'Battery Power'\n -InternalBattery-0 50%%\n"`)
	ioregClosed := writeStub(t, "ioreg", `printf '+-o IOPMrootDomain\n  |   "AppleClamshellState" = Yes\n'`)
	ioregOpen := writeStub(t, "ioreg", `printf '+-o IOPMrootDomain\n  |   "AppleClamshellState" = No\n'`)

	closed, err := (power.MacOSChecker{PMSetPath: pmset, IORegPath: ioregClosed}).LidClosedOnBattery(context.Background())
	if err != nil || !closed {
		t.Errorf("battery + lid closed = (%v, %v), want (true, nil)", closed, err)
	}
	closed, err = (power.MacOSChecker{PMSetPath: pmset, IORegPath: ioregOpen}).LidClosedOnBattery(context.Background())
	if err != nil || closed {
		t.Errorf("battery + lid open = (%v, %v), want (false, nil)", closed, err)
	}
}

func TestMacOSChecker_desktopAndMalformedOutputFailOpen(t *testing.T) {
	cases := []struct {
		name      string
		pmsetBody string
		ioregBody string
		wantErr   string
		timeout   time.Duration
	}{
		{
			name:      "desktop without AppleClamshellState",
			pmsetBody: `printf "Now drawing from 'Battery Power'\n"`,
			ioregBody: `printf '+-o IOPMrootDomain\n  |   "IOSleepSupported" = Yes\n'`,
		},
		{
			name:      "unrelated substrings do not match",
			pmsetBody: `printf "Now drawing from 'Battery Power'\n"`,
			ioregBody: `printf '  "OtherAppleClamshellState" = Yes\n  "Note" = "AppleClamshellState = Yes"\n'`,
		},
		{
			name:      "pmset failure",
			pmsetBody: `echo "boom" >&2; exit 1`,
			ioregBody: `exit 0`,
			wantErr:   "pmset",
		},
		{
			name:      "ioreg failure",
			pmsetBody: `printf "Now drawing from 'Battery Power'\n"`,
			ioregBody: `echo "boom" >&2; exit 1`,
			wantErr:   "ioreg",
		},
		{
			name:      "probe timeout",
			pmsetBody: `exec sleep 10`,
			ioregBody: `exit 0`,
			wantErr:   "pmset",
			timeout:   100 * time.Millisecond,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pmset := writeStub(t, "pmset", tc.pmsetBody)
			ioreg := writeStub(t, "ioreg", tc.ioregBody)
			ch := power.MacOSChecker{PMSetPath: pmset, IORegPath: ioreg, Timeout: tc.timeout}
			start := time.Now()
			closed, err := ch.LidClosedOnBattery(context.Background())
			if closed {
				t.Errorf("closed = true, want false")
			}
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("err = %v, want error containing %q", err, tc.wantErr)
				}
			}
			if tc.timeout > 0 && time.Since(start) > time.Second {
				t.Errorf("timed-out probe took %v, want < 1s", time.Since(start))
			}
		})
	}
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	if _, err := (power.Caffeinate{}).Acquire(context.Background(), 0); err == nil || err.Error() != "caffeinate impossible (pid invalide)" {
		t.Errorf("Acquire(0) = %v", err)
	}
	_, err := (power.MacOSChecker{PMSetPath: "/nonexistent-pmset"}).LidClosedOnBattery(context.Background())
	if err == nil || !strings.HasPrefix(err.Error(), "pmset a échoué (") {
		t.Errorf("LidClosedOnBattery = %v", err)
	}
}
