package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/cli"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// backup is a registry file as the interface writes it: enabled, agent pi
// without a model, daily 09:00 in Europe/Paris.
func backup() registry.Automation {
	return registry.Automation{
		Slug:                   "backup",
		Name:                   "Sauvegarde de documents",
		Enabled:                true,
		Agent:                  "pi",
		Cwd:                    "~/.local/share/automations/backup",
		Schedule:               "daily 09:00",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "p",
	}
}

// inventory is a second one: weekdays 09:00 with a model, run from ~/notes.
func inventory() registry.Automation {
	return registry.Automation{
		Slug:                   "inventory",
		Name:                   "Inventaire hebdomadaire",
		Enabled:                true,
		Agent:                  "pi",
		Model:                  "zai/glm-5.3-flash",
		Cwd:                    "~/notes",
		Schedule:               "weekdays 09:00",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "p",
	}
}

// listRows runs `list` on a clean registry and returns the rows without the
// header, the whole output and stderr.
func listRows(t *testing.T) ([]string, string, *bytes.Buffer) {
	t.Helper()
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"list"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if !strings.HasPrefix(lines[0], "SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER") {
		t.Fatalf("output:\n%s", out.String())
	}
	return lines[1:], out.String(), &errb
}

func TestList(t *testing.T) {
	st, sd := freshDirs(t)
	mustSave(t, st, backup())
	inv := inventory()
	inv.Enabled = false
	mustSave(t, st, inv)
	mustSaveState(t, sd, "backup", time.Date(2026, 12, 8, 9, 0, 0, 0, paris))
	recordRun(t, sd, state.RunMeta{
		Slug:            "backup",
		StartedAt:       time.Date(2026, 12, 3, 9, 0, 0, 0, paris),
		Status:          state.StatusCompleted,
		Trigger:         state.TriggerSchedule,
		DurationSeconds: 240,
	})
	rows, output, errb := listRows(t)
	// Store.List sorts by slug: backup before inventory.
	if len(rows) != 2 {
		t.Fatalf("output:\n%s", output)
	}
	if want := "backup  Sauvegarde de documents  pi  daily 09:00  oui  mar. 08/12 09:00  ✓ 03/12 09:00"; rows[0] != want {
		t.Errorf("row = %q, want %q", rows[0], want)
	}
	if want := "inventory  Inventaire hebdomadaire  pi  weekdays 09:00  non  —  ∅"; rows[1] != want {
		t.Errorf("row = %q, want %q", rows[1], want)
	}
	if errb.Len() != 0 {
		t.Errorf("list wrote on stderr: %q", errb.String())
	}
}

// TestList_statusMarks pins one mark per status of the latest run, and the
// file's timezone of both time cells.
func TestList_statusMarks(t *testing.T) {
	st, sd := freshDirs(t)
	cases := []struct{ slug, status, mark string }{
		{"completed", state.StatusCompleted, "✓"},
		{"failed", state.StatusFailed, "✗"},
		{"timeout", state.StatusTimeout, "⏱"},
		{"interrupted", state.StatusInterrupted, "⚠"},
		{"skipped", state.StatusSkippedPrecheck, "–"},
		{"missed", state.StatusMissed, "⊘"},
		{"running", state.StatusRunning, "…"},
	}
	for _, tc := range cases {
		a := backup()
		a.Slug, a.Name = tc.slug, strings.ToUpper(tc.slug[:1])+tc.slug[1:]
		mustSave(t, st, a)
		recordRun(t, sd, state.RunMeta{Slug: tc.slug, StartedAt: time.Date(2026, 12, 5, 9, 0, 0, 0, paris), Status: tc.status, Trigger: state.TriggerManual})
	}
	// A UTC automation shows its own wall clock: its 2026-12-06 09:00 UTC
	// slot is a Sunday, 10:00 in Paris.
	u := backup()
	u.Slug, u.Name, u.Timezone, u.Schedule = "utc", "UTC", "UTC", "weekly sun 09:00"
	mustSave(t, st, u)
	mustSaveState(t, sd, "utc", time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC))
	recordRun(t, sd, state.RunMeta{Slug: "utc", StartedAt: time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC), Status: state.StatusMissed, Trigger: state.TriggerSchedule})

	rows, output, _ := listRows(t)
	bySlug := map[string]string{}
	for _, row := range rows {
		bySlug[strings.SplitN(row, "  ", 2)[0]] = row
	}
	for _, tc := range cases {
		if !strings.HasSuffix(bySlug[tc.slug], "  "+tc.mark+" 05/12 09:00") {
			t.Errorf("%s: row = %q, want DERNIER %q 05/12 09:00 (output:\n%s)", tc.slug, bySlug[tc.slug], tc.mark, output)
		}
	}
	if want := "utc  UTC  pi  weekly sun 09:00  oui  dim. 06/12 09:00  ⊘ 05/12 09:00"; bySlug["utc"] != want {
		t.Errorf("utc row = %q, want %q", bySlug["utc"], want)
	}
}

// TestList_noState shows — for a missing state file and for one the tick has
// not filled yet; a cron spec prints in its canonical form.
func TestList_noState(t *testing.T) {
	st, sd := freshDirs(t)
	mustSave(t, st, backup())
	mustSaveState(t, sd, "backup", time.Time{}) // written but never filled by the clock
	c := backup()
	c.Slug, c.Name, c.Schedule = "cron", "Cron", "cron 0  9 * * 1-5"
	mustSave(t, st, c)
	rows, _, _ := listRows(t)
	if len(rows) != 2 || rows[0] != "backup  Sauvegarde de documents  pi  daily 09:00  oui  —  ∅" || rows[1] != "cron  Cron  pi  cron 0 9 * * 1-5  oui  —  ∅" {
		t.Errorf("rows = %q", rows)
	}
}

// TestList_registryErrors: a broken file leaves the other automations listed
// and is named on stderr, exit 1; an unreadable registry prints no table.
func TestList_registryErrors(t *testing.T) {
	st, _ := freshDirs(t)
	mustSave(t, st, backup())
	if err := os.WriteFile(filepath.Join(st.Dir, "broken.toml"), []byte("name = "), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"list"}, &out, &errb); code != 1 {
		t.Errorf("exit = %d, want 1 with a broken file", code)
	}
	if rows := strings.Split(strings.TrimRight(out.String(), "\n"), "\n"); len(rows) != 2 || !strings.HasPrefix(rows[0], "SLUG  ") || !strings.HasPrefix(rows[1], "backup  ") {
		t.Errorf("output:\n%s", out.String())
	}
	if log := errb.String(); !strings.Contains(log, "fichier invalide") || !strings.Contains(log, "broken.toml") {
		t.Errorf("stderr = %q, want the broken file named", log)
	}

	notDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(notDir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AUTOMATIONS_CONFIG_DIR", notDir)
	out.Reset()
	errb.Reset()
	if code := cli.Run([]string{"list"}, &out, &errb); code != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "lecture du dossier") {
		t.Errorf("unreadable registry: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
}

// TestList_missingFolderIsEmpty: on a fresh machine with no registry folder
// yet, `list` exits 0 with the table header alone and nothing on stderr.
func TestList_missingFolderIsEmpty(t *testing.T) {
	t.Setenv("AUTOMATIONS_CONFIG_DIR", filepath.Join(t.TempDir(), "absent"))
	t.Setenv("AUTOMATIONS_STATE_DIR", t.TempDir())
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"list"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Errorf("missing registry: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
	if want := "SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER\n"; out.String() != want {
		t.Errorf("missing registry stdout = %q, want %q", out.String(), want)
	}
}

// TestList_unknownKeyIsABrokenFile: a file holding an unknown key — a typo —
// is named on stderr with its key and left out of the table, the others
// listed, exit 1; `run` of that file refuses the same way.
func TestList_unknownKeyIsABrokenFile(t *testing.T) {
	st, _ := freshDirs(t)
	mustSave(t, st, backup())
	typo := "name = \"Typo\"\nagent = \"command\"\ncommand = \"true\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\ntimeout_minute = 5\n"
	if err := os.WriteFile(filepath.Join(st.Dir, "typo.toml"), []byte(typo), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"list"}, &out, &errb); code != 1 {
		t.Errorf("exit = %d, want 1 like any broken file", code)
	}
	if rows := strings.Split(strings.TrimRight(out.String(), "\n"), "\n"); len(rows) != 2 || !strings.HasPrefix(rows[0], "SLUG  ") || !strings.HasPrefix(rows[1], "backup  ") {
		t.Errorf("output:\n%s", out.String())
	}
	if log := errb.String(); !strings.Contains(log, "fichier invalide: fichier « typo.toml »: fichier « typo »: clé inconnue « timeout_minute »") {
		t.Errorf("stderr = %q, want the file and the key named", log)
	}
	out.Reset()
	errb.Reset()
	if code := cli.Run([]string{"run", "typo"}, &out, &errb); code != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "clé inconnue « timeout_minute »") {
		t.Errorf("run of the faulty file: exit = %d, stdout = %q, stderr = %q", code, out.String(), errb.String())
	}
}
