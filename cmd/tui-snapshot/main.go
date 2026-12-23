// Command tui-snapshot prints one view of the interface over a demonstration
// registry, for the documentation's captures.
//
// Usage: tui-snapshot [-view list|history|form|agenda|graph] [-lang en|fr] [-width 100] [-height 24]
//
// Prints one view of the interface over a demonstration registry, in ANSI
// 256 colours whatever the terminal. The view goes to stdout, ending with
// one newline. Exit 0, 1 when stdout cannot be written, 2 on a usage error.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/tui"
)

const usageText = `Usage: tui-snapshot [-view list|history|form|agenda|graph] [-lang en|fr] [-width 100] [-height 24]

Prints one view of the interface over a demonstration registry, in ANSI
256 colours whatever the terminal. The view goes to stdout, ending with
one newline. Exit 0, 1 when stdout cannot be written, 2 on a usage error.
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run parses args, writes the view to stdout and returns the exit code:
// 0, 1 when stdout cannot be written, 2 on a usage error (the reason and
// the usage on stderr).
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tui-snapshot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	viewName := fs.String("view", string(tui.ViewList), "")
	langName := fs.String("lang", "en", "")
	width := fs.Int("width", 100, "")
	height := fs.Int("height", 24, "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageText)
			return 0
		}
		fmt.Fprint(stderr, usageText)
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected argument %q\n%s", fs.Arg(0), usageText)
		return 2
	}

	var view tui.SnapshotView
	switch *viewName {
	case string(tui.ViewList):
		view = tui.ViewList
	case string(tui.ViewHistory):
		view = tui.ViewHistory
	case string(tui.ViewForm):
		view = tui.ViewForm
	case string(tui.ViewAgenda):
		view = tui.ViewAgenda
	case string(tui.ViewGraph):
		view = tui.ViewGraph
	default:
		fmt.Fprintf(stderr, "unknown view %q: list, history, form, agenda or graph\n%s", *viewName, usageText)
		return 2
	}

	var lang i18n.Language
	switch *langName {
	case "en":
		lang = i18n.English
	case "fr":
		lang = i18n.French
	default:
		fmt.Fprintf(stderr, "unknown language %q: en or fr\n%s", *langName, usageText)
		return 2
	}
	// Mirror cli.Run so package-level error builders print in the capture's language.
	i18n.SetDefault(lang)

	if _, err := fmt.Fprintln(stdout, tui.Snapshot(view, lang, *width, *height)); err != nil {
		fmt.Fprintf(stderr, "cannot write the view: %v\n", err)
		return 1
	}
	return 0
}
