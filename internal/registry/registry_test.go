package registry_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

func sample() registry.Automation {
	return registry.Automation{
		Slug:                   "backup",
		Name:                   "Document backup",
		Enabled:                true,
		Agent:                  "pi",
		Cwd:                    "~/.local/share/automations/backup",
		Schedule:               "daily 09:00",
		Timezone:               "Europe/Paris",
		GraceMinutes:           720,
		TimeoutMinutes:         60,
		PrecheckTimeoutSeconds: 60,
		Prompt:                 "You are the backup of the \"demo\" stock.\nKEY=\"$(cat ~/.config/demo/key)\" -H \"Authorization: Bearer $KEY\"\nPath C:\\x and the apostrophe. Tab:\tend 🟢\n",
	}
}

func TestEncodeDecode_roundTrip(t *testing.T) {
	a := sample()
	data, err := registry.Encode(a)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if !strings.Contains(string(data), "prompt = '''\nYou are the backup") || !strings.Contains(string(data), "\n'''") {
		t.Errorf("prompt not written as a literal multi-line string:\n%s", data)
	}
	b, err := registry.Decode("backup", data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if b != a {
		t.Errorf("round trip changed the automation:\n%+v\n%+v", a, b)
	}
}

func TestDecode_defaultsForAbsentKeys(t *testing.T) {
	a, err := registry.Decode("x", []byte("name = \"X\"\nagent = \"pi\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !a.Enabled || a.Timezone != "Europe/Paris" || a.GraceMinutes != 720 || a.TimeoutMinutes != 60 || a.PrecheckTimeoutSeconds != 60 || !a.Caffeinate || a.Slug != "x" {
		t.Errorf("defaults not applied: %+v", a)
	}
}

func TestDecode_caffeinateDefaultsTrueAndPreservesFalse(t *testing.T) {
	base := "name = \"Test\"\nagent = \"pi\"\ncwd = \"/tmp\"\nschedule = \"daily 09:00\"\nprompt = \"hello\"\n"
	a, err := registry.Decode("t", []byte(base))
	if err != nil {
		t.Fatalf("Decode omitted: %v", err)
	}
	if !a.Caffeinate {
		t.Errorf("Caffeinate = false when omitted, want true")
	}

	b, err := registry.Decode("t", []byte(base+"caffeinate = false\n"))
	if err != nil {
		t.Fatalf("Decode false: %v", err)
	}
	if b.Caffeinate {
		t.Errorf("Caffeinate = true when explicitly false, want false")
	}
}

func TestEncode_writesCaffeinateAfterPrecheckTimeoutAndBeforePrompt(t *testing.T) {
	a := registry.Automation{
		Slug: "t", Name: "Test", Enabled: true, Agent: registry.AgentPi,
		Cwd: "/tmp", Schedule: "daily 09:00", Timezone: "Europe/Paris",
		GraceMinutes: 720, TimeoutMinutes: 60, PrecheckTimeoutSeconds: 60,
		Caffeinate: false, Prompt: "hello\n",
	}
	raw, err := registry.Encode(a)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	s := string(raw)
	iPre := strings.Index(s, "precheck_timeout_seconds = 60\n")
	iCaf := strings.Index(s, "caffeinate = false\n")
	iPrm := strings.Index(s, "\nprompt = '''")
	if iPre < 0 || iCaf < 0 || iPrm < 0 || !(iPre < iCaf && iCaf < iPrm) {
		t.Errorf("unexpected Encode order:\n%s", s)
	}
}

func TestDecode_preservesExplicitZeroValues(t *testing.T) {
	a, err := registry.Decode("x", []byte("name = \"X\"\nagent = \"pi\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\nenabled = false\ngrace_minutes = 0\n"))
	if err != nil {
		t.Fatal(err)
	}
	if a.Enabled || a.GraceMinutes != 0 {
		t.Errorf("explicit zero values lost: %+v", a)
	}
}

// A key the registry does not know — a typo on timeout_minutes, a table of
// its own — is refused by an error naming the file and the key: the file is
// never run on the default in silence. The first unknown key of the file is
// the one named. A known key written in another case is not an unknown one.
func TestDecode_refusesAnUnknownKey(t *testing.T) {
	ok := "name = \"X\"\nagent = \"pi\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\n"
	for name, tc := range map[string]struct{ body, key string }{
		"a typo on a key":    {"timeout_minute = 5\n", "timeout_minute"},
		"a table of its own": {"[extra]\nnote = \"x\"\n", "extra"},
		"the first of two":   {"grace = 1\ntimeout_minute = 5\n", "grace"},
	} {
		_, err := registry.Decode("x", []byte(ok+tc.body))
		if err == nil || err.Error() != "file \"x\": unknown key \""+tc.key+"\"" {
			t.Errorf("%s: err = %v, want the file and the key named", name, err)
		}
	}
	a, err := registry.Decode("x", []byte("NAME = \"X\"\nagent = \"pi\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\n"))
	if err != nil || a.Name != "X" {
		t.Errorf("a key in another case: %+v, %v", a, err)
	}
}

func TestParsedSchedule_usesAutomationTimezone(t *testing.T) {
	a := sample()
	a.Schedule = "daily 09:00"
	a.Timezone = "Pacific/Auckland"
	auckland, err := time.LoadLocation("Pacific/Auckland")
	if err != nil {
		t.Fatal(err)
	}
	s, err := a.ParsedSchedule()
	if err != nil {
		t.Fatal(err)
	}
	// 2026-12-03 20:00 UTC is already Dec 4 09:00 in Auckland (NZDT, UTC+13),
	// so the next run strictly after it is Dec 5 09:00 Auckland, i.e. the
	// instant 2026-12-04 20:00 UTC.
	got := s.Next(time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC))
	want := time.Date(2026, 12, 5, 9, 0, 0, 0, auckland)
	if !got.Equal(want) {
		t.Errorf("Next = %s, want %s", got, want)
	}
	if got.Location().String() != "Pacific/Auckland" {
		t.Errorf("Next location = %s, want Pacific/Auckland", got.Location())
	}
	if got.In(auckland).Hour() != 9 {
		t.Errorf("Next hour in Auckland = %d, want 9", got.In(auckland).Hour())
	}
	a.Timezone = "Mars/Olympos"
	if _, err := a.ParsedSchedule(); err == nil {
		t.Error("unknown timezone: nil error, want error")
	}
}

func TestValidate_errors(t *testing.T) {
	ok := sample()
	cases := map[string]func(*registry.Automation){
		"slug":          func(a *registry.Automation) { a.Slug = "Sauvegarde" },
		"slug empty":    func(a *registry.Automation) { a.Slug = "" },
		"name":          func(a *registry.Automation) { a.Name = "" },
		"agent":         func(a *registry.Automation) { a.Agent = "claude" },
		"command empty": func(a *registry.Automation) { a.Agent = "command"; a.Command = "" },
		"schedule":      func(a *registry.Automation) { a.Schedule = "daily" },
		"timezone":      func(a *registry.Automation) { a.Timezone = "Mars/Olympos" },
		"grace":         func(a *registry.Automation) { a.GraceMinutes = -1 },
		"timeout":       func(a *registry.Automation) { a.TimeoutMinutes = 0 },
		"precheck time": func(a *registry.Automation) { a.PrecheckTimeoutSeconds = 0 },
		"prompt empty":  func(a *registry.Automation) { a.Prompt = "" },
		"cwd relative":  func(a *registry.Automation) { a.Cwd = "notes" },
	}
	for name, mutate := range cases {
		a := ok
		mutate(&a)
		if err := registry.Validate(a); err == nil {
			t.Errorf("%s: nil error, want error", name)
		}
	}
	ok.Cwd = "~/notes"
	if err := registry.Validate(ok); err != nil {
		t.Errorf("valid sample rejected: %v", err)
	}
}

// preferences.toml holds the user's language preference: the slug
// "preferences" is refused so an automation never shadows it.
func TestValidate_reservesPreferencesSlug(t *testing.T) {
	a := sample()
	a.Slug = "preferences"
	if err := registry.Validate(a); err == nil || err.Error() != `slug "preferences" is reserved: preferences.toml holds the language preference` {
		t.Errorf("Validate(slug preferences) = %v, want the reserved slug error", err)
	}
}

func TestValidate_refusesPromptThatBreaksLiteralString(t *testing.T) {
	for _, p := range []string{"before ''' after", "line one\r\nline two"} {
		a := sample()
		a.Prompt = p
		if err := registry.Validate(a); err == nil {
			t.Errorf("prompt %q accepted, want error", p)
		}
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Document backup":  "document-backup",
		"Weekly inventory": "weekly-inventory",
		"  Ångström!!  ":   "angstrom",
		"!!!":              "",
	}
	for in, want := range cases {
		if got := registry.Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStore_listSaveDelete(t *testing.T) {
	dir := t.TempDir()
	s := registry.Store{Dir: dir}
	if err := os.WriteFile(filepath.Join(dir, "b.toml"), []byte("name = "), 0o644); err != nil { // broken
		t.Fatal(err)
	}
	good := sample()
	if err := s.Save(good); err != nil {
		t.Fatal(err)
	}
	c := sample()
	c.Slug, c.Name = "zzz-c", "C"
	if err := s.Save(c); err != nil {
		t.Fatal(err)
	}
	list, err := s.List()
	if len(list) != 2 || list[0].Slug != "backup" || list[1].Slug != "zzz-c" {
		t.Errorf("List = %+v", list)
	}
	if err == nil || !strings.Contains(err.Error(), "b.toml") {
		t.Errorf("List error = %v, want one naming b.toml", err)
	}
	bad := sample()
	bad.Slug = "Bad"
	if err := s.Save(bad); err == nil {
		t.Error("Save accepted an invalid automation")
	}
	if _, err := os.Stat(filepath.Join(dir, "Bad.toml")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("invalid automation written to disk")
	}
	if err := s.Delete("zzz-c"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("zzz-c"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Delete twice = %v, want fs.ErrNotExist", err)
	}
	got, err := s.Load("backup")
	if err != nil || got != good {
		t.Errorf("Load = %+v, %v", got, err)
	}
	if err := s.Delete("backup"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load("backup"); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "backup.toml") {
		t.Errorf("missing-file Load = %v, want fs.ErrNotExist naming backup.toml", err)
	}
}

// Read by the clock and the commands, a file holding an unknown key is a
// broken file: named in List's error with its key, left out of the list, the
// others listed; Load names the key as well.
func TestStore_listNamesTheFileOfAnUnknownKey(t *testing.T) {
	s := registry.Store{Dir: t.TempDir()}
	typo := "name = \"Typo\"\nagent = \"command\"\ncommand = \"true\"\ncwd = \"/tmp\"\nschedule = \"hourly\"\nprompt = \"p\"\ntimeout_minute = 5\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "typo.toml"), []byte(typo), 0o644); err != nil {
		t.Fatal(err)
	}
	good := sample()
	good.Slug = "good"
	if err := s.Save(good); err != nil {
		t.Fatal(err)
	}
	list, err := s.List()
	if len(list) != 1 || list[0].Slug != "good" {
		t.Errorf("List = %+v, want the valid automation alone", list)
	}
	if err == nil || !strings.Contains(err.Error(), "file \"typo.toml\" (file \"typo\": unknown key \"timeout_minute\")") {
		t.Errorf("List error = %v, want the file and the key named", err)
	}
	if _, err := s.Load("typo"); err == nil || !strings.Contains(err.Error(), "unknown key \"timeout_minute\"") {
		t.Errorf("Load = %v, want the key named", err)
	}
}

// preferences.toml holds the user's language preference (read by the cli,
// never by the registry): the directory listing skips it, whatever it holds.
func TestList_skipsPreferencesFile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("alpha.toml", "name = \"Alpha\"\nagent = \"command\"\ncommand = \"true\"\ncwd = \"/tmp\"\nschedule = \"daily 09:00\"\nprompt = \"x\"\n")
	for _, content := range []string{"lang = \"fr\"\n", "", "not toml ["} {
		write("preferences.toml", content)
		autos, err := registry.Store{Dir: dir}.List()
		if err != nil || len(autos) != 1 || autos[0].Slug != "alpha" {
			t.Errorf("preferences.toml %q: List = %+v, %v; want alpha only, no error", content, autos, err)
		}
	}
}

// A missing registry directory is an empty registry, not an error: a fresh
// setup has no ~/.config/automations yet. Any other read error stays an error.
func TestStore_listOnAMissingFolderIsEmpty(t *testing.T) {
	s := registry.Store{Dir: filepath.Join(t.TempDir(), "absent")}
	list, err := s.List()
	if err != nil || len(list) != 0 {
		t.Errorf("missing folder List = %+v, %v; want empty list and nil error", list, err)
	}

	notDir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notDir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if list, err := (registry.Store{Dir: notDir}).List(); err == nil || len(list) != 0 || !strings.Contains(err.Error(), "cannot read the directory") {
		t.Errorf("non-directory List = %+v, %v; want unreadable directory error", list, err)
	}
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	if err := registry.Validate(registry.Automation{}); err == nil || !strings.HasPrefix(err.Error(), "identifiant «  » invalide: ") {
		t.Errorf("Validate(zero) = %v", err)
	}
	if err := registry.Validate(registry.Automation{Slug: "preferences"}); err == nil || err.Error() != "identifiant « preferences » réservé : preferences.toml contient la préférence de langue" {
		t.Errorf("reserved slug = %v", err)
	}
	if err := registry.Validate(registry.Automation{Slug: "ok"}); err == nil || err.Error() != "le nom est obligatoire" {
		t.Errorf("name required = %v", err)
	}
	_, err := registry.Decode("x", []byte("timeout_minute = 5\n"))
	if err == nil || err.Error() != "fichier « x »: clé inconnue « timeout_minute »" {
		t.Errorf("Decode unknown key = %v", err)
	}
	if _, err := registry.ExpandPath("relative/path"); err == nil || err.Error() != "chemin « relative/path » relatif: un chemin absolu est requis" {
		t.Errorf("ExpandPath = %v", err)
	}
}
