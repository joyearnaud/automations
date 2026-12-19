// Package cli implements the text subcommands of automation: Run dispatches
// the command line and returns the process exit code. Messages to the user
// are in the user's language, the language Run resolves (current).
package cli

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/power"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/runner"
	"github.com/joyearnaud/automations/internal/state"
	"github.com/joyearnaud/automations/internal/tui"
)

// usageText is the English usage, the text the docs script reads by
// regex to check the reference page lists every subcommand; usage prints
// the message cli.usage in the user's language, and a test pins that the
// English message never diverges from this constant.
const usageText = `Usage: automation <command> [arguments]

Commands:
  (no argument)                               opens the text interface
  list                                        table of the automations
  run <slug>                                  runs now and prints the report
  runs <slug>                                 run history, the most recent first
  report <slug> [id]                          prints the report of a run (the latest without id)
  prune <slug> --keep N | --older-than DAYS   deletes the old runs, never the most recent
  enable <slug>                               enables the automation
  disable <slug>                              disables the automation
  install                                     loads the clock into launchd
  uninstall                                   unloads the clock from launchd
  version                                     prints the installed version
  notify                                      sends a test notification and says what to check if nothing appears
  execute <slug> [--trigger schedule|manual]  runs an automation without the interface
  tick                                        one pass of the clock (used by launchd)
  help                                        this help
`

// Run dispatches one invocation (os.Args[1:]): 0 on success, 1 on a refused
// or failed run, an unreadable registry file or state, a
// notification `notify` could not post, 130 for a run interrupted with
// ctrl+c (run and execute), 2 on a usage error (help,
// an unknown command, a wrong number of arguments). No argument opens the
// terminal interface. Run resolves the user's language first and makes it
// the process default, so every message of the command that follows,
// including a usage or version error, is in it.
func Run(args []string, stdout, stderr io.Writer) int {
	current = lang()
	i18n.SetDefault(current)
	if len(args) == 0 {
		return openTUI(stderr)
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return usage(stderr)
		}
		return list(stdout, stderr)
	case "run":
		if len(args) != 2 {
			return usage(stderr)
		}
		return run(args[1], stdout, stderr)
	case "runs":
		if len(args) != 2 {
			return usage(stderr)
		}
		return runs(args[1], stdout, stderr)
	case "report":
		if len(args) < 2 || len(args) > 3 {
			return usage(stderr)
		}
		id := ""
		if len(args) == 3 {
			id = args[2]
		}
		return report(args[1], id, stdout, stderr)
	case "prune":
		return prune(args[1:], stdout, stderr)
	case "enable", "disable":
		if len(args) != 2 {
			return usage(stderr)
		}
		return toggle(args[1], args[0] == "enable", stdout, stderr)
	case "install":
		if len(args) != 1 {
			return usage(stderr)
		}
		return install(stdout, stderr)
	case "uninstall":
		if len(args) != 1 {
			return usage(stderr)
		}
		return uninstall(stdout, stderr)
	case "version":
		if len(args) != 1 {
			return usage(stderr)
		}
		return version(stdout)
	case "notify":
		if len(args) != 1 {
			return usage(stderr)
		}
		return notifyTest(stdout, stderr)
	case "execute":
		return execute(args[1:], stdout, stderr)
	case "tick":
		if len(args) != 1 {
			return usage(stderr)
		}
		return tick(stderr)
	default: // help, and anything unrecognized
		return usage(stderr)
	}
}

func usage(stderr io.Writer) int {
	fmt.Fprint(stderr, i18n.T(current, "cli.usage"))
	return 2
}

// OpenTUI opens the terminal interface over the production registry and
// state, in the language Run resolved; a test replaces it, since the real
// one needs a terminal. The language is ignored until tui.Run carries one.
var OpenTUI = func(ctx context.Context, st registry.Store, sd state.Dir, _ i18n.Language) error {
	return tui.Run(ctx, st, sd)
}

// NewInhibitor, NewPowerChecker and NewNotifier construct the macOS power
// utilities and the osascript notifier wired into the CLI runner; tests
// replace them so go test never invokes host caffeinate, pmset, or ioreg,
// and never posts a banner.
var (
	NewInhibitor    = func() power.Inhibitor { return power.Caffeinate{} }
	NewPowerChecker = func() power.Checker { return power.MacOSChecker{} }
	NewNotifier     = defaultNotifier
)

// defaultNotifier posts through the notifier app `automation install` built
// when it exists — a click on its banner opens the default terminal on
// `automation` — and falls back to osascript otherwise, whose click opens
// Script Editor.
func defaultNotifier() notify.Notifier {
	root, err := state.DefaultRoot()
	if err != nil {
		return notify.OsaScript{}
	}
	app := filepath.Join(root, notify.HelperName)
	if info, err := os.Stat(notify.HelperExecutablePath(app)); err == nil && !info.IsDir() {
		return notify.Helper{Path: app}
	}
	return notify.OsaScript{}
}

// openTUI opens the interface until the user quits: exit 0 when it closed
// cleanly, 1 when it could not open or when the directories cannot be
// resolved.
func openTUI(stderr io.Writer) int {
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := OpenTUI(context.Background(), e.st, e.sd, current); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// execute runs `execute <slug> [--trigger schedule|manual]` in the
// foreground and exits with the run's exit code, 130 when ctrl+c interrupted
// it. A run that did not complete with a usable code exits 1 instead: a
// refusal, an empty report (exit 0 but failed), a timeout or a missing agent
// (no code).
func execute(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usage(stderr)
	}
	slug, trigger := args[0], state.TriggerManual
	switch {
	case len(args) == 3 && args[1] == "--trigger":
		if args[2] != state.TriggerSchedule && args[2] != state.TriggerManual {
			fmt.Fprintln(stderr, i18n.T(current, "cli.execute.unknownTrigger", args[2]))
			return 1
		}
		trigger = args[2]
	case len(args) != 1:
		fmt.Fprintln(stderr, i18n.T(current, "cli.execute.unexpectedArgs", strings.Join(args[1:], " ")))
		return 1
	}

	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	m, err := e.runner().Execute(ctx, slug, trigger)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if m.Status != state.StatusCompleted && m.Error != "" {
		fmt.Fprintln(stderr, m.Error)
	}
	return exitCode(m)
}

// tick runs one pass of the clock for launchd: nothing on stdout, exit 0
// even when registry files are broken or automations are skipped. The
// tick's lines go to stderr, where launchd keeps them. Exit 1 only when the
// registry cannot be read at all.
func tick(stderr io.Writer) int {
	e, err := prodEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	r := e.runner()
	r.Log = log.New(stderr, "", log.LstdFlags)
	if err := r.Tick(context.Background()); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// exitCode is the process exit code for a finished run: the run's own code
// when it has a positive one, 130 for an interrupted run (the shell's code
// for a death by SIGINT), 1 for any other run that did not complete without
// one (an empty report with exit 0, a timeout's -1), 0 for a completed run.
func exitCode(m state.RunMeta) int {
	if m.Status == state.StatusInterrupted {
		return 130
	}
	if m.Status != state.StatusCompleted && m.ExitCode <= 0 {
		return 1
	}
	return m.ExitCode
}

// env is the production registry and state tree the subcommands act on,
// in the language Run resolved for the process.
type env struct {
	st   registry.Store
	sd   state.Dir
	lang i18n.Language
}

// prodEnv resolves the production registry and state directories from the
// environment (registry.DefaultDir, state.DefaultRoot), with the language
// Run resolved.
func prodEnv() (env, error) {
	cfgDir, err := registry.DefaultDir()
	if err != nil {
		return env{}, err
	}
	root, err := state.DefaultRoot()
	if err != nil {
		return env{}, err
	}
	return env{st: registry.Store{Dir: cfgDir}, sd: state.Dir{Root: root}, lang: current}, nil
}

// runner builds the production runner over e, the one that posts the
// notifications of the scheduled runs through osascript and wires macOS
// sleep inhibition and closed-lid battery checks. The interface builds its
// own: its manual runs never notify.
func (e env) runner() *runner.Runner {
	r := runner.New(e.st, e.sd, runner.SystemClock())
	r.SetLanguage(e.lang)
	r.SetNotifier(NewNotifier())
	if NewInhibitor != nil {
		r.SetInhibitor(NewInhibitor())
	}
	if NewPowerChecker != nil {
		r.SetPowerChecker(NewPowerChecker())
	}
	return r
}
