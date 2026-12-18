// Package power wraps the macOS power utilities used by the runner:
// /usr/bin/caffeinate to hold sleep assertions while an automation runs, and
// /usr/bin/pmset + /usr/sbin/ioreg to detect a closed MacBook lid on battery
// so scheduled ticks can defer launches until a real wake.
//
// Error strings produced by this package are in the user's language through
// internal/i18n, the language being i18n.Default(). The caffeinate errors
// keep the translated sentence first, with the cause in parentheses.
package power

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
)

// Production paths and guard timeouts for macOS power utilities.
const (
	CaffeinatePath = "/usr/bin/caffeinate"
	PMSetPath      = "/usr/bin/pmset"
	IORegPath      = "/usr/sbin/ioreg"

	DefaultTimeout      = 5 * time.Second
	defaultReleaseGrace = time.Second
)

// Inhibitor holds a system sleep-prevention assertion for the lifetime of one
// automation run, bound to pid so the kernel also drops the assertion if the
// runner dies abruptly.
type Inhibitor interface {
	Acquire(ctx context.Context, pid int) (release func(), err error)
}

// Caffeinate holds a macOS sleep assertion through /usr/bin/caffeinate
// (-i -s -w <pid>). The zero value is the production one.
type Caffeinate struct {
	Path         string        // caffeinate binary; empty means CaffeinatePath
	ReleaseGrace time.Duration // wait between SIGTERM and SIGKILL on release; zero means 1 s
}

func (c Caffeinate) path() string {
	if c.Path != "" {
		return c.Path
	}
	return CaffeinatePath
}

func (c Caffeinate) releaseGrace() time.Duration {
	if c.ReleaseGrace > 0 {
		return c.ReleaseGrace
	}
	return defaultReleaseGrace
}

// Acquire spawns `caffeinate -i -s -w <pid>` in a process group of its own
// and returns an idempotent release function that terminates and reaps it.
func (c Caffeinate) Acquire(ctx context.Context, pid int) (func(), error) {
	if pid <= 0 {
		return nil, errors.New(i18n.T(i18n.Default(), "error.power.caffeinate.invalidPid"))
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.power.caffeinate"), err)
	}
	cmd := exec.Command(c.path(), "-i", "-s", "-w", strconv.Itoa(pid))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.power.caffeinate"), err)
	}
	pgid := cmd.Process.Pid
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	grace := c.releaseGrace()
	var once sync.Once
	release := func() {
		once.Do(func() {
			select {
			case <-done:
				return
			default:
			}
			_ = syscall.Kill(-pgid, syscall.SIGTERM)
			timer := time.NewTimer(grace)
			defer timer.Stop()
			select {
			case <-done:
				return
			case <-timer.C:
				_ = syscall.Kill(-pgid, syscall.SIGKILL)
				<-done
			}
		})
	}
	return release, nil
}

// Checker reports whether the host is currently running on battery with its
// clamshell lid closed, a state where macOS forbids non-root processes from
// preventing Maintenance Sleep after a DarkWake.
type Checker interface {
	LidClosedOnBattery(ctx context.Context) (bool, error)
}

// MacOSChecker probes power source via pmset and clamshell state via ioreg.
// The zero value is the production one.
type MacOSChecker struct {
	PMSetPath string        // pmset binary; empty means PMSetPath
	IORegPath string        // ioreg binary; empty means IORegPath
	Timeout   time.Duration // guard delay per probe; zero means DefaultTimeout
}

func (m MacOSChecker) pmsetPath() string {
	if m.PMSetPath != "" {
		return m.PMSetPath
	}
	return PMSetPath
}

func (m MacOSChecker) ioregPath() string {
	if m.IORegPath != "" {
		return m.IORegPath
	}
	return IORegPath
}

func (m MacOSChecker) timeout() time.Duration {
	if m.Timeout > 0 {
		return m.Timeout
	}
	return DefaultTimeout
}

// LidClosedOnBattery short-circuits on AC power without invoking ioreg, and
// returns (false, nil) on desktop Macs where AppleClamshellState is absent.
func (m MacOSChecker) LidClosedOnBattery(ctx context.Context) (bool, error) {
	out, err := m.runProbe(ctx, "pmset", m.pmsetPath(), "-g", "ps")
	if err != nil {
		return false, err
	}
	if !strings.Contains(string(out), "'Battery Power'") {
		return false, nil
	}
	out, err = m.runProbe(ctx, "ioreg", m.ioregPath(), "-r", "-c", "IOPMrootDomain", "-d", "1")
	if err != nil {
		return false, err
	}
	return clamshellClosed(out), nil
}

// runProbe executes one macOS inspection command under a bounded timeout and
// its own process group so a wedged probe never stalls a tick.
func (m MacOSChecker) runProbe(ctx context.Context, name, bin string, args ...string) ([]byte, error) {
	probeCtx, cancel := context.WithTimeout(ctx, m.timeout())
	defer cancel()
	cmd := exec.CommandContext(probeCtx, bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	switch {
	case probeCtx.Err() != nil && ctx.Err() == nil:
		return nil, errors.New(i18n.T(i18n.Default(), "error.power.probeTimeout", name))
	case ctx.Err() != nil:
		return nil, errors.New(i18n.T(i18n.Default(), "error.power.probeCancelled", name, ctx.Err()))
	case err != nil:
		if detail := strings.TrimSpace(string(out)); detail != "" {
			return nil, errors.New(i18n.T(i18n.Default(), "error.power.probeFailed", name, detail))
		}
		return nil, errors.New(i18n.T(i18n.Default(), "error.power.probeFailed", name, err))
	}
	return out, nil
}

// clamshellClosed reports whether ioreg's IOPMrootDomain output has a
// property line whose key is exactly "AppleClamshellState" and value is Yes.
func clamshellClosed(out []byte) bool {
	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.TrimLeft(line, " \t|")
		key, val, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		if strings.TrimSpace(key) == `"AppleClamshellState"` && strings.TrimSpace(val) == "Yes" {
			return true
		}
	}
	return false
}
