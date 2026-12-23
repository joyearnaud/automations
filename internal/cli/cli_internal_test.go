package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// The production runner carries the osascript notifier, with its defaults:
// the scheduled runs it executes post their banners. The interface builds
// its own runner, without one.
func TestEnv_runnerCarriesANotifier(t *testing.T) {
	t.Setenv("AUTOMATIONS_CONFIG_DIR", t.TempDir())
	t.Setenv("AUTOMATIONS_STATE_DIR", t.TempDir())
	e, err := prodEnv()
	if err != nil {
		t.Fatal(err)
	}
	n, ok := e.runner().Notifier().(notify.OsaScript)
	if !ok || n != (notify.OsaScript{}) {
		t.Errorf("Notifier() = %#v, want the zero notify.OsaScript", e.runner().Notifier())
	}
}

// TestLang_order walks the detection order: preferences.toml beats
// AUTOMATION_LANG, which beats the locale environment, which beats
// AppleLanguages; an unsupported or broken source at any step falls
// through to the next one, silently — the tool never refuses to start over
// a language. The test never runs in parallel: it replaces systemLanguages
// and the environment.
func TestLang_order(t *testing.T) {
	t.Setenv("AUTOMATIONS_CONFIG_DIR", t.TempDir())
	for _, n := range []string{"AUTOMATION_LANG", "LANG", "LC_ALL", "LC_MESSAGES"} {
		t.Setenv(n, "")
	}
	orig := systemLanguages
	t.Cleanup(func() { systemLanguages = orig })
	systemLanguages = func() []string { return nil }
	if got := lang(); got != i18n.English {
		t.Errorf("nothing set: %q", got)
	}
	// 3. An unsupported LANG is skipped, not fatal: AppleLanguages decides.
	t.Setenv("LANG", "de_DE.UTF-8")
	systemLanguages = func() []string { return []string{"fr", "en-US"} }
	if got := lang(); got != i18n.French {
		t.Errorf("unsupported LANG + AppleLanguages (fr, en-US): %q", got)
	}
	t.Setenv("LANG", "fr_FR.UTF-8")
	systemLanguages = func() []string { return []string{"en"} }
	if got := lang(); got != i18n.French {
		t.Errorf("LANG beats AppleLanguages: %q", got)
	}
	t.Setenv("LANG", "C")
	if got := lang(); got != i18n.English {
		t.Errorf("LANG=C: %q", got)
	}
	// 2. AUTOMATION_LANG beats the system; unsupported is ignored.
	t.Setenv("AUTOMATION_LANG", "en")
	t.Setenv("LANG", "fr_FR.UTF-8")
	if got := lang(); got != i18n.English {
		t.Errorf("AUTOMATION_LANG beats LANG: %q", got)
	}
	t.Setenv("AUTOMATION_LANG", "xx")
	if got := lang(); got != i18n.French {
		t.Errorf("AUTOMATION_LANG=xx falls to LANG: %q", got)
	}
	// 1. preferences.toml beats everything; broken ones fall through silently.
	path := filepath.Join(os.Getenv("AUTOMATIONS_CONFIG_DIR"), "preferences.toml")
	t.Setenv("AUTOMATION_LANG", "en")
	for content, want := range map[string]i18n.Language{"lang = \"fr\"\n": i18n.French} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := lang(); got != want {
			t.Errorf("preferences.toml %q: %q, want %q", content, got, want)
		}
	}
	for _, content := range []string{"", "other = 1\n", "lang = \"xx\"\n", "not toml ["} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := lang(); got != i18n.English {
			t.Errorf("preferences.toml %q: %q, want English", content, got)
		}
	}
}

// TestLang_defaultDirFails: when neither AUTOMATIONS_CONFIG_DIR nor $HOME
// is set, registry.DefaultDir fails and the preference step is skipped —
// silently, without a panic — and the detection falls through to the next
// sources, English last. The test never runs in parallel: it replaces
// systemLanguages.
func TestLang_defaultDirFails(t *testing.T) {
	t.Setenv("AUTOMATIONS_CONFIG_DIR", "")
	t.Setenv("HOME", "")
	for _, n := range []string{"AUTOMATION_LANG", "LANG", "LC_ALL", "LC_MESSAGES"} {
		t.Setenv(n, "")
	}
	orig := systemLanguages
	t.Cleanup(func() { systemLanguages = orig })
	systemLanguages = func() []string { return nil }
	if got := lang(); got != i18n.English {
		t.Errorf("DefaultDir failed, nothing set: %q", got)
	}
}

// TestParseAppleLanguages: defaults read prints two shapes — ("fr", "en")
// and { "fr"; "en"; } — and parseAppleLanguages keeps the quoted items of
// both, in order; some machines print the tags unquoted, and those bare
// words are kept too, in order, in and out of the quoted ones.
func TestParseAppleLanguages(t *testing.T) {
	for out, want := range map[string][]string{
		"(\n    \"fr\",\n    \"en\"\n)\n":  {"fr", "en"},
		"{\n    \"fr\";\n    \"en\";\n}\n": {"fr", "en"},
		"(\n    fr\n)\n":                   {"fr"},
		"(\n    \"fr\",\n    en\n)\n":      {"fr", "en"},
		"":                                 nil,
	} {
		if got := parseAppleLanguages(out); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("parseAppleLanguages(%q) = %v", out, got)
		}
	}
}

// TestRun_setsTheDefault: Run resolves the language once, before the
// dispatch, and makes it the process default the leaf packages build their
// messages in; prodEnv copies it into every environment it hands down.
// The test never runs in parallel: it changes the process-wide default and
// the package's own language, both restored afterwards so the tests that
// call the package's functions directly keep asserting English.
func TestRun_setsTheDefault(t *testing.T) {
	t.Setenv("AUTOMATIONS_CONFIG_DIR", t.TempDir())
	t.Setenv("AUTOMATIONS_STATE_DIR", t.TempDir())
	t.Setenv("AUTOMATION_LANG", "fr")
	t.Cleanup(func() {
		current = i18n.English
		i18n.SetDefault(i18n.English)
	})
	var out, errb bytes.Buffer
	if code := Run([]string{"version"}, &out, &errb); code != 0 {
		t.Fatalf("version exit = %d, stderr = %q", code, errb.String())
	}
	if current != i18n.French {
		t.Errorf("current = %q, want fr", current)
	}
	if i18n.Default() != i18n.French {
		t.Errorf("i18n.Default() = %q, want fr", i18n.Default())
	}
	e, err := prodEnv()
	if err != nil {
		t.Fatal(err)
	}
	if e.lang != i18n.French {
		t.Errorf("prodEnv().lang = %q, want fr", e.lang)
	}
}

// usageText is what the docs script reads by regex: it never diverges from
// the English message.
func TestUsageTextMatchesEnglishMessage(t *testing.T) {
	if usageText != i18n.T(i18n.English, "cli.usage") {
		t.Errorf("usageText differs from cli.usage (en)")
	}
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English. It never runs
// in parallel: it changes the process-wide default and the package's own
// language, both restored afterwards.
func TestFrenchMessages(t *testing.T) {
	t.Cleanup(func() {
		current = i18n.English
		i18n.SetDefault(i18n.English)
	})
	t.Setenv("AUTOMATION_LANG", "fr")
	t.Setenv("AUTOMATIONS_CONFIG_DIR", t.TempDir())
	t.Setenv("AUTOMATIONS_STATE_DIR", t.TempDir())
	var out, errb bytes.Buffer
	if code := Run([]string{"nope"}, &out, &errb); code != 2 || !strings.HasPrefix(errb.String(), "Usage : automation <commande> [arguments]") {
		t.Errorf("usage in French: exit %d, %q", code, errb.String())
	}
	if code := Run([]string{"execute", "x", "--trigger", "zz"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "déclencheur « zz » inconnu: choisir schedule ou manual") {
		t.Errorf("execute argument error in French: exit %d, %q", code, errb.String())
	}
	// The runs table stays machine-facing in every language: the status and
	// trigger columns keep the raw codes the reference documents by position
	// (completed, timeout… schedule, manual), or scripts parsing it would
	// break; only the duration is in the user's language.
	sd := state.Dir{Root: os.Getenv("AUTOMATIONS_STATE_DIR")}
	hourAgo := time.Now().Add(-time.Hour)
	for _, m := range []state.RunMeta{
		{Slug: "demo", Trigger: state.TriggerSchedule, StartedAt: hourAgo, DurationSeconds: 45, Status: state.StatusTimeout},
		{Slug: "demo", Trigger: state.TriggerManual, StartedAt: hourAgo.Add(time.Minute), DurationSeconds: 125, Status: state.StatusCompleted},
	} {
		id, err := sd.StartRun(m)
		if err != nil {
			t.Fatal(err)
		}
		if err := sd.FinishRun(m.Slug, id, m); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := Run([]string{"runs", "demo"}, &out, &errb); code != 0 {
		t.Fatalf("runs exit = %d: %s", code, errb.String())
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("runs printed %d lines, want 2: %q", len(lines), out.String())
	}
	newest, oldest := strings.Split(lines[0], "  "), strings.Split(lines[1], "  ")
	if len(newest) != 5 || len(oldest) != 5 {
		t.Fatalf("runs lines = %q, want five cells each", out.String())
	}
	if newest[1] != "completed" || newest[2] != "manual" || newest[3] != "2 min" || newest[4] != "✓" {
		t.Errorf("newest run line = %q, want the raw codes completed and manual", lines[0])
	}
	if oldest[1] != "timeout" || oldest[2] != "schedule" || oldest[3] != "45 s" || oldest[4] != "⏱" {
		t.Errorf("oldest run line = %q, want the raw codes timeout and schedule", lines[1])
	}
	// The list table is the user's language end to end: the header, the
	// oui/non of the enabled column, the weekday and the day-first date of
	// both time cells — the fixture of the English list tests, asserted in
	// French here (the runs above belong to demo, which has no registry
	// file and never shows in the table).
	paris, _ := time.LoadLocation("Europe/Paris")
	st := registry.Store{Dir: os.Getenv("AUTOMATIONS_CONFIG_DIR")}
	for _, a := range []registry.Automation{
		{
			Slug: "backup", Name: "Document backup", Enabled: true, Agent: "pi",
			Cwd: "~/.local/share/automations/backup", Schedule: "daily 09:00",
			Timezone: "Europe/Paris", GraceMinutes: 720, TimeoutMinutes: 60,
			PrecheckTimeoutSeconds: 60, Prompt: "p",
		},
		{
			Slug: "inventory", Name: "Weekly inventory", Enabled: false, Agent: "pi",
			Model: "zai/glm-5.3-flash", Cwd: "~/notes", Schedule: "weekdays 09:00",
			Timezone: "Europe/Paris", GraceMinutes: 720, TimeoutMinutes: 60,
			PrecheckTimeoutSeconds: 60, Prompt: "p",
		},
	} {
		if err := st.Save(a); err != nil {
			t.Fatal(err)
		}
	}
	if err := sd.SaveAutomationState("backup", state.AutomationState{NextAt: time.Date(2026, 12, 8, 9, 0, 0, 0, paris)}); err != nil {
		t.Fatal(err)
	}
	last := state.RunMeta{
		Slug: "backup", StartedAt: time.Date(2026, 12, 3, 9, 0, 0, 0, paris),
		Status: state.StatusCompleted, Trigger: state.TriggerSchedule, DurationSeconds: 240,
	}
	id, err := sd.StartRun(last)
	if err != nil {
		t.Fatal(err)
	}
	if err := sd.FinishRun(last.Slug, id, last); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := Run([]string{"list"}, &out, &errb); code != 0 {
		t.Fatalf("list exit = %d: %s", code, errb.String())
	}
	want := "SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER\n" +
		"backup  Document backup  pi  daily 09:00  oui  mar. 08/12 09:00  ✓ 03/12 09:00\n" +
		"inventory  Weekly inventory  pi  weekdays 09:00  non  —  ∅\n"
	if out.String() != want {
		t.Errorf("list in French:\ngot:\n%swant:\n%s", out.String(), want)
	}
}
