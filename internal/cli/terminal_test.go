package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/cli"
	"github.com/joyearnaud/automations/internal/state"
)

// isTerminal is true only for a file open on a character device: a buffer
// and a regular file are not one. NO_COLOR is not its business: list looks
// at it, and under it nothing reaches the output as a sequence either way
// (TestColorsOn_noColor pins a terminal).
func TestIsTerminal(t *testing.T) {
	if cli.IsTerminalForTest(&bytes.Buffer{}) {
		t.Error("buffer is not a terminal")
	}
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if cli.IsTerminalForTest(f) {
		t.Error("regular file is not a terminal")
	}
	t.Setenv("NO_COLOR", "")
	// even a character device must yield no color under NO_COLOR: assert through the list path
	st, sd := freshDirs(t)
	mustSave(t, st, backup())
	recordRun(t, sd, state.RunMeta{Slug: "backup", StartedAt: time.Date(2026, 12, 3, 9, 0, 0, 0, paris), Status: state.StatusCompleted, Trigger: state.TriggerManual})
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"list"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "✓ 12/03 09:00") {
		t.Fatalf("exit %d: %s%s", code, out.String(), errb.String())
	}
	if strings.Contains(out.String(), "\x1b[") {
		t.Error("NO_COLOR set but list emitted a sequence")
	}
}

// A run recorded before the English artifact names still has its
// rapport.md printed by report.
func TestReport_legacyRun(t *testing.T) {
	_, sd := freshDirs(t)
	started := time.Date(2026, 12, 1, 9, 0, 0, 0, paris)
	recordRun(t, sd, state.RunMeta{Slug: "legacy", StartedAt: started, Status: state.StatusCompleted, Trigger: state.TriggerManual})
	if err := os.WriteFile(filepath.Join(sd.RunDir("legacy", state.RunID(started)), "rapport.md"), []byte("legacy report"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"report", "legacy"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s%s", code, out.String(), errb.String())
	}
	if out.String() != "legacy report" {
		t.Errorf("report = %q, want %q", out.String(), "legacy report")
	}
}
