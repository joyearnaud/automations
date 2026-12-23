package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/tui"
)

// Each view, at the size asked or the default one, is what tui.Snapshot
// renders, then one newline, nothing on stderr.
func TestRun_printsTheRequestedView(t *testing.T) {
	for _, tc := range []struct {
		args []string
		view tui.SnapshotView
		w, h int
	}{
		{nil, tui.ViewList, 100, 24},
		{[]string{"-view", "history", "-width", "120", "-height", "30"}, tui.ViewHistory, 120, 30},
		{[]string{"-view=form", "-width=62", "-height=20"}, tui.ViewForm, 62, 20},
		{[]string{"-view", "agenda"}, tui.ViewAgenda, 100, 24},
		{[]string{"-view", "graph", "-width", "120", "-height", "30"}, tui.ViewGraph, 120, 30},
	} {
		var out, errb bytes.Buffer
		if code := run(tc.args, &out, &errb); code != 0 || errb.Len() != 0 {
			t.Errorf("%v: exit %d, stderr %q", tc.args, code, errb.String())
		}
		if want := tui.Snapshot(tc.view, "", tc.w, tc.h) + "\n"; out.String() != want {
			t.Errorf("%v: the output is not the snapshot and one newline", tc.args)
		}
	}
}

// The agenda and the graph print a view whose first line carries text, not
// a blank line.
func TestRun_agendaAndGraphPrintAView(t *testing.T) {
	for _, view := range []string{"agenda", "graph"} {
		var out, errb bytes.Buffer
		if code := run([]string{"-view", view}, &out, &errb); code != 0 || errb.Len() != 0 {
			t.Errorf("-view %s: exit %d, stderr %q", view, code, errb.String())
		}
		first, _, _ := strings.Cut(out.String(), "\n")
		if strings.TrimSpace(tui.Strip(first)) == "" {
			t.Errorf("-view %s: the first line is empty: %q", view, out.String())
		}
	}
}

// Sizes outside 20..400 x 5..200 are clamped by Snapshot, not refused.
func TestRun_clampsOutOfBoundsSize(t *testing.T) {
	for _, tc := range []struct {
		args []string
		w, h int
	}{
		{[]string{"-width", "0", "-height", "-5"}, 20, 5},
		{[]string{"-width", "1000", "-height", "500"}, 400, 200},
	} {
		var out, errb bytes.Buffer
		if code := run(tc.args, &out, &errb); code != 0 || errb.Len() != 0 {
			t.Errorf("%v: exit %d, stderr %q", tc.args, code, errb.String())
		}
		if want := tui.Snapshot(tui.ViewList, "", tc.w, tc.h) + "\n"; out.String() != want {
			t.Errorf("%v: output does not match clamped %dx%d snapshot", tc.args, tc.w, tc.h)
		}
	}
}

// A wrong view, a wrong size, an unknown flag or a stray argument: the
// reason and the usage on stderr, nothing on stdout, exit 2.
func TestRun_usageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"-view", "report"}, {"-view"}, {"-width", "abc"}, {"-width"}, {"-bogus"}, {"list"}, {"-view", "list", "extra"},
	} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 2 || out.Len() != 0 || !strings.Contains(errb.String(), "Usage: tui-snapshot") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out.String(), errb.String())
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"-view", "report"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), `unknown view "report": list, history, form, agenda or graph`) {
		t.Errorf("the unknown view is not named with the five ones: %q", errb.String())
	}
}

// -lang chooses the language of the view: fr prints the French title, no
// -lang prints the English one, an unknown value is a usage error.
func TestRun_languageFlag(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"-view", "list", "-lang", "fr"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Errorf("-lang fr: exit %d, stderr %q", code, errb.String())
	}
	if first, _, _ := strings.Cut(out.String(), "\n"); !strings.Contains(tui.Strip(first), "Automatisations") {
		t.Errorf("-lang fr: the first line is not the French list title: %q", out.String())
	}

	out.Reset()
	if code := run([]string{"-view", "list"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Errorf("no -lang: exit %d, stderr %q", code, errb.String())
	}
	if first, _, _ := strings.Cut(out.String(), "\n"); !strings.Contains(tui.Strip(first), "Automations") {
		t.Errorf("no -lang: the first line is not the English list title: %q", out.String())
	}

	out.Reset()
	if code := run([]string{"-lang", "xx"}, &out, &errb); code != 2 || out.Len() != 0 ||
		!strings.Contains(errb.String(), `unknown language "xx": en or fr`) || !strings.Contains(errb.String(), "Usage: tui-snapshot") {
		t.Errorf("-lang xx: exit %d, stdout %q, stderr %q", code, out.String(), errb.String())
	}
}

// -lang sets the process default the way cli.Run does: package-level error
// builders print in the capture's language.
func TestRun_languageFlagSetsTheDefault(t *testing.T) {
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	var out, errb bytes.Buffer
	if code := run([]string{"-lang", "fr"}, &out, &errb); code != 0 || i18n.Default() != i18n.French {
		t.Errorf("-lang fr: exit %d, default %q, want fr", code, i18n.Default())
	}
	out.Reset()
	if code := run(nil, &out, &errb); code != 0 || i18n.Default() != i18n.English {
		t.Errorf("no -lang: exit %d, default %q, want en", code, i18n.Default())
	}
}

// NO_COLOR, a dumb TERM: nothing switches the colours off — the captures
// are always coloured.
func TestRun_forcesColours(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("TERM", "dumb")
	t.Setenv("CLICOLOR", "0")
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 0 || !strings.Contains(out.String(), "\x1b[") {
		t.Errorf("exit %d, coloured %v, stderr %q", code, strings.Contains(out.String(), "\x1b["), errb.String())
	}
}

// Help is a success: the usage on stdout.
func TestRun_helpExitsZero(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"-help"}} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 0 || !strings.HasPrefix(out.String(), "Usage: tui-snapshot") || errb.Len() != 0 {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out.String(), errb.String())
		}
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

// A write failure on stdout reports the error on stderr and exits 1.
func TestRun_writeFailureExitsOne(t *testing.T) {
	var errb bytes.Buffer
	code := run(nil, failingWriter{err: errors.New("broken pipe")}, &errb)
	if code != 1 || !strings.Contains(errb.String(), "cannot write the view: broken pipe") {
		t.Errorf("exit %d, stderr %q", code, errb.String())
	}
}
