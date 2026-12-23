// Package notify posts macOS notifications through /usr/bin/osascript: the
// mechanism only, what is worth announcing is the runner's decision. Error
// strings are in the user's language through internal/i18n, the language
// being i18n.Default(): they reach launchd.log through the runner's log.
package notify

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/joyearnaud/automations/internal/i18n"
)

// OsaScriptPath is the osascript binary OsaScript runs when its Path is
// empty. Tests point Path at a script of their own instead.
const OsaScriptPath = "/usr/bin/osascript"

// DefaultTimeout is the guard delay of one post when OsaScript.Timeout is
// zero: a run or a clock pass never stays stuck on a notification.
const DefaultTimeout = 10 * time.Second

// Ceilings of the three texts, in runes: a longer one is cut and ends
// with "…".
const (
	maxMessage = 200
	maxTitle   = 80
)

// Notification is what one banner shows: the title, the automation's name;
// the subtitle, the event; the message, its detail.
type Notification struct {
	Title    string
	Subtitle string
	Message  string
}

// Notifier posts one notification.
type Notifier interface {
	Notify(ctx context.Context, n Notification) error
}

// OsaScript posts notifications through osascript. The zero value is the
// production one.
type OsaScript struct {
	Path    string        // the osascript binary; empty means OsaScriptPath
	Timeout time.Duration // the guard delay of one post; zero means DefaultTimeout
}

func (o OsaScript) path() string {
	if o.Path != "" {
		return o.Path
	}
	return OsaScriptPath
}

func (o OsaScript) timeout() time.Duration {
	if o.Timeout > 0 {
		return o.Timeout
	}
	return DefaultTimeout
}

// Notify posts n. It returns once osascript is done, or when the guard
// delay passed, or when the caller's ctx ended, whichever comes first. The
// error of a failed run carries what osascript printed: it is all the log
// will say of a lost notification.
func (o OsaScript) Notify(ctx context.Context, n Notification) error {
	runCtx, cancel := context.WithTimeout(ctx, o.timeout())
	defer cancel()
	cmd := exec.CommandContext(runCtx, o.path(), "-e", Script(n))
	// A process group of its own, killed whole at the guard delay: a plain
	// kill leaves osascript's children alive, holding the output pipes, and
	// the call waits for them.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	// A child that moved to a group of its own cannot hold the call either.
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	switch {
	case runCtx.Err() != nil && ctx.Err() == nil:
		return errors.New(i18n.T(i18n.Default(), "error.notify.timeout", seconds(o.timeout())))
	case ctx.Err() != nil:
		return errors.New(i18n.T(i18n.Default(), "error.notify.cancelled", ctx.Err()))
	case err != nil:
		if detail := strings.TrimSpace(string(out)); detail != "" {
			return errors.New(i18n.T(i18n.Default(), "error.notify.failed", detail))
		}
		return errors.New(i18n.T(i18n.Default(), "error.notify.failed", err))
	}
	return nil
}

// seconds renders d as the tool writes a delay: whole seconds as "10 s",
// anything finer as Go prints it.
func seconds(d time.Duration) string {
	if d%time.Second == 0 {
		return fmt.Sprintf("%d s", d/time.Second)
	}
	return d.String()
}

// Script is the AppleScript that displays n, the subtitle clause left out
// without a subtitle: quote cuts each text to its ceiling in runes, ends a
// cut one with "…", turns tabs and line breaks into spaces, then escapes
// backslashes and quotes — in that order, so a cut never splits an escape.
func Script(n Notification) string {
	var b strings.Builder
	b.WriteString(`display notification ` + quote(n.Message, maxMessage))
	b.WriteString(` with title ` + quote(n.Title, maxTitle))
	if n.Subtitle != "" {
		b.WriteString(` subtitle ` + quote(n.Subtitle, maxTitle))
	}
	b.WriteString(` sound name "default"`)
	return b.String()
}

// quote is s as an AppleScript string literal, cut to max runes first.
func quote(s string, max int) string {
	s = strings.ReplaceAll(clip(s, max), `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

// clip is s with line breaks and tabs turned into spaces, cut to max runes
// and ending a cut one with "…".
func clip(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '\t':
			return ' '
		}
		return r
	}, s)
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max]) + "…"
	}
	return s
}
