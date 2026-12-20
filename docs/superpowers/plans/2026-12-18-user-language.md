# Messages in the user's language Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make every user-facing string of the binary French or English, chosen once per process (preferences.toml, `AUTOMATION_LANG`, `LANG`/`LC_ALL`/`LC_MESSAGES`, `AppleLanguages`, English), on a base that takes a third language as one message file and one page directory; rename the run artifacts to English (`report.md`, `journal.log`, `output.json`) while the French names stay readable; serve the site in English at the root and French under `/automations/fr/` with a switcher and a noticed fallback, shipping five French pages.

**Architecture:** New leaf package `internal/i18n` (`Language`, `Parse`, `T`, `Count`, `Default`/`SetDefault`, `WeekdayAbbr`, `DateFormat`, `Delay`) over a leaf package `internal/i18n/messages` holding one `map[string]string` per language; a process-wide default for package-level error builders, an explicit language for the receivers that carry one (`Runner`, TUI model). `cli.Run` resolves the language once into `cli.current`, `prodEnv` copies it to `env.lang`, and `env.runner()`/`openTUI` hand it down. `state.readArtifact` reads the English name then the French one. Starlight's i18n (`defaultLocale: 'root'`, `fr`) with per-locale sidebar labels *(Amended 2026-12-18: Starlight 0.43.2 takes the English `label` plus `translations: { fr: … }`, not a per-locale `label` object.)*, custom `i18n` collection keys for the footer, a `landing.ts` dictionary *(Amended 2026-12-18: MDX has no `Astro`, so the landing markup lives in `docs/src/components/Landing.astro` and `index.mdx` renders `<Landing />`.)*, a `TuiFrame` that picks `captures/<name>.html` or `captures/fr/<name>.html`, and a `check-translations.mjs` guard.

**Tech Stack:** Go 1.27.1 (standard library + `golang.org/x/text` v0.44.0 already in `go.mod`, `language` the only permitted new import), Astro 7.5.0 / Starlight 0.43.2 (`docs/`, Node >= 22.23.4, pnpm 12.29.0).

**Spec:** `docs/superpowers/specs/2026-12-18-user-language-design.md`

## Global Constraints

- Scope is the spec only, completed by the brainstorming rulings: English is the zero value and the default, existing tests are rewritten in English, French is asserted in `internal/i18n`, once per package and in the French TUI captures; the detection order is the same for every command including `tick` and `execute`; artifact names become `report.md`, `journal.log`, `output.json` with the French names still readable; the site root stays English and French lives under `/fr/`; only five French pages ship now and the remaining 28 are a GitHub issue (last task); the notes vault (`~/Project/notes`) is **not** touched by this branch — no task below writes to it.
- No new Go module; no new npm dependency. `check-dist.mjs` keeps its rules and keeps passing.
- Tests stay hermetic: no host `pi`, `ante`, `caffeinate`, `pmset`, `ioreg`, `osascript`, `swiftc`, `launchctl` on `PATH`, and language detection never reads the host — every `internal/cli` test pins the language through the shared setup (`t.Setenv("AUTOMATION_LANG", "en")`) and the cli test binary stubs `cli.systemLanguages` in `TestMain`; a test that changes the language or `i18n.Default()` never calls `t.Parallel()`.
- `i18n.Default()` is process-wide: the one French test per package calls `i18n.SetDefault(i18n.French)`, restores `English` in `t.Cleanup`, and asserts that package's user-facing strings once. Receivers that carry a language (`Runner`, TUI model) are tested with the language passed explicitly.
- A zero `i18n.Language` (`""`) means English in every function of `internal/i18n` and in `Runner` (spec: "zero value `""` meaning English").
- Language of the repo: code, comments, commits, this plan and the ADRs are English. French literals live only in `internal/i18n/messages/fr.go`, the one French test per package, `internal/tui/demo.go` (user data), `docs/src/content/docs/fr/`, `docs/src/content/i18n/fr.json`, the `fr` object of `src/i18n/landing.ts`, the `fr` sidebar labels, and `captures/fr/*.html`.
- Each task ends with a green gate and one commit on `automation-i18n`; the worker never runs `automation install`, `uninstall` or `tick` against the host, never commits with `--no-verify`, and never pushes.
- Go gate (repo root): `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
- Docs gate (from `docs/`, wrapped with `mise exec node@22 --` when the host Node differs): `pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`
- Open question for the supervisor (not a task): the spec says the legacy artifact names stay "for one minor version after this release", but the requested scope stops at the GitHub issue. Cutting the release (AGENTS.md *Releases*: a major end-user feature) and the notes-vault bullets of AGENTS.md *After a push* are left to the supervisor once the branch is merged; the changelog's *Unreleased* section is written so the release is a rename away.

## Review Focus

1. `preferences.toml` exists and is empty (zero bytes): no error printed, the system language decides (Task 8).
2. `LANG=fr_FR.UTF-8`, no `preferences.toml`, `AppleLanguages` = `(fr, en)`: French everywhere, including the notifications `tick` posts — the language reaches the runner through `env.runner()` (Tasks 7, 8).
3. `LANG=de_DE.UTF-8` (unsupported) with `AppleLanguages` = `(fr, en-US)`: French — an unsupported step is skipped, never fatal; `LANG=C` or `POSIX` alone: English (Tasks 1, 8).
4. `AUTOMATION_LANG=xx`: ignored like an unset variable, no error (Task 8).
5. A registry file named `preferences.toml`: skipped by `Store.List`, never reported invalid (Task 5).
6. `automation report <slug>` on a run recorded with `rapport.md`: prints it (Task 3).
7. A French page using `<TuiFrame capture="list" />` while `captures/fr/list.html` is missing: the build fails naming the page (Task 14).
8. At the end of the Go work no French literal remains outside `messages/`, every `T` call site uses a key of `en`, and no message holds a `%` that is not a `fmt` verb (Tasks 2, 11).
9. `cli.usageText` (the const the docs script reads) equals `cli.usage` in `en` (Task 8); the English captures are the new default and the French captures are asserted verbatim (Tasks 10, 14).

## Key grammar (fixed here so the tasks agree; spec leaves it to the builder)

`<area>.<thing>[.<detail>]`, dot-separated, lowerCamelCase segments. Areas: `status.<code>` (the seven run statuses), `cli.usage` and `cli.<subcommand>.<what>`, `error.<package>.<what>` (package-level error builders of registry, state, agent, power, notify), `runner.<what>` (run outcomes and I/O failures), `tick.<what>` (launchd.log lines), `notify.<event>.<title|body>`, `tui.<view>.<what>`, `tui.key.<key>`, `tui.help.<view>.<n>`, `form.label.<field>`, `form.help.<field>`, `confirm.<what>`. Plural messages are two keys `<key>.one` / `<key>.other` chosen with `i18n.Count`. Message values keep today's French verbatim and are translated faithfully; a value with arguments uses `%s`/`%d` verbs only, arguments in the order the key name implies, and the English and French values of a key take the same arguments (tested).

## Shape of the message files (resolves a contradiction in the spec)

Two files of one package cannot both declare `var Messages`. Each language file therefore declares one map named after the language — `messages/en.go`: `var English = map[string]string{…}`, `messages/fr.go`: `var French = map[string]string{…}` — and `messages/messages.go` registers them: `var tables = map[string]map[string]string{"en": English, "fr": French}` and `func Lookup(code string) (map[string]string, bool)`. `messages` imports nothing from `i18n` (string codes), so `i18n` may import `messages`. A third language is one file `messages/<code>.go` with its map literal, one entry in `tables`, one entry in `i18n.Supported`; the test of Task 2 fails on the missing file and on a missing registration. The docs script (`readMessageMap`) and the Go tests read the single `var <Name> = map[string]string{…}` literal of `messages/<code>.go` with a regex / `go/parser`.

---

### Task 1: `internal/i18n` core — language type, parsing, formatters

**Files:**
- Create: `internal/i18n/i18n.go` (`Language`, `Supported`, `Default`, `SetDefault`, package doc), `internal/i18n/parse.go` (`Parse`), `internal/i18n/format.go` (`WeekdayAbbr`, `DateFormat`, `Delay`)
- Test: `internal/i18n/i18n_test.go`

**Interfaces:**
- Consumes: nothing (standard library only).
- Produces, in package `i18n`:
  - `type Language string`; `const French Language = "fr"`, `English Language = "en"`.
  - `var Supported = []Language{English, French}` — the site switcher order and the fallback order.
  - `func Parse(s string) (Language, bool)` — the primary subtag: trims spaces, cuts at the first `.` (encoding suffix such as `.UTF-8`), replaces `-` with `_`, keeps what precedes the first `_`, lowercases; `fr` → `French`, `en` → `English`; `false` for anything else, including `""`, `C`, `POSIX`, `de`, `fre`.
  - `func Default() Language`, `func SetDefault(lang Language)` — process-wide default; `Default()` returns `English` while never set and after `SetDefault("")`.
  - `func WeekdayAbbr(lang Language, d time.Weekday) string` — `Sun Mon Tue Wed Thu Fri Sat` (three letters, no dot) or `dim. lun. mar. mer. jeu. ven. sam.`.
  - `func DateFormat(lang Language) (short, day, clock string)` — English `"01/02"`, `"02"`, `"15:04"`; French `"02/01"`, `"02"`, `"15:04"`; the values are `time.Format` layouts.
  - `func Delay(lang Language, d time.Duration) string` — the algorithm of `runner.Delay` (`internal/runner/tick.go` `func Delay`): `"30 s"`, `"2 min"`, `"13 h"`, `"5 h 5 min"`, then days `"4 d 3 h"` in English and `"4 j 3 h"` in French.

- [ ] **Step 1: Write the tests** in `internal/i18n/i18n_test.go`

```go
package i18n

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	accepted := map[string]Language{"fr": French, "fr_FR": French, "fr-FR": French, "fr_CA": French,
		"fr_FR.UTF-8": French, "FR": French, " en ": English, "en_GB": English, "en_US": English,
		"en-US.UTF-8": English, "EN_us": English}
	for in, want := range accepted {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %q, %v; want %q, true", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "de", "de_DE", "C", "POSIX", "fre", "franglais", "_FR"} {
		if got, ok := Parse(in); ok {
			t.Errorf("Parse(%q) = %q, true; want false", in, got)
		}
	}
}

func TestDefault_startsEnglish(t *testing.T) {
	SetDefault("")
	if got := Default(); got != English {
		t.Fatalf("Default() after SetDefault(\"\") = %q, want %q", got, English)
	}
	SetDefault(French)
	t.Cleanup(func() { SetDefault(English) })
	if got := Default(); got != French {
		t.Errorf("Default() = %q, want %q", got, French)
	}
}

func TestWeekdayAbbrAndDateFormat(t *testing.T) {
	en := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	fr := []string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}
	for d := time.Sunday; d <= time.Saturday; d++ {
		if got := WeekdayAbbr(English, d); got != en[d] {
			t.Errorf("WeekdayAbbr(en, %v) = %q", d, got)
		}
		if got := WeekdayAbbr(French, d); got != fr[d] {
			t.Errorf("WeekdayAbbr(fr, %v) = %q", d, got)
		}
		if got := WeekdayAbbr("", d); got != en[d] {
			t.Errorf("WeekdayAbbr(zero, %v) = %q", d, got)
		}
	}
	jan2 := time.Date(2026, 1, 2, 15, 4, 0, 0, time.UTC)
	if short, day, clock := DateFormat(English); jan2.Format(short) != "01/02" || jan2.Format(day) != "02" || jan2.Format(clock) != "15:04" {
		t.Errorf("DateFormat(en) = %q %q %q", short, day, clock)
	}
	if short, _, _ := DateFormat(French); jan2.Format(short) != "02/01" {
		t.Errorf("DateFormat(fr).short = %q", short)
	}
	if short, _, _ := DateFormat(""); jan2.Format(short) != "01/02" {
		t.Errorf("DateFormat(zero).short = %q", short)
	}
}

func TestDelay(t *testing.T) {
	cases := []struct {
		d       time.Duration
		en, fr string
	}{
		{30 * time.Second, "30 s", "30 s"},
		{2 * time.Minute, "2 min", "2 min"},
		{13 * time.Hour, "13 h", "13 h"},
		{5*time.Hour + 5*time.Minute, "5 h 5 min", "5 h 5 min"},
		{4 * 24 * time.Hour, "4 d", "4 j"},
		{4*24*time.Hour + 3*time.Hour, "4 d 3 h", "4 j 3 h"},
	}
	for _, c := range cases {
		if got := Delay(English, c.d); got != c.en {
			t.Errorf("Delay(en, %v) = %q, want %q", c.d, got, c.en)
		}
		if got := Delay(French, c.d); got != c.fr {
			t.Errorf("Delay(fr, %v) = %q, want %q", c.d, got, c.fr)
		}
		if got := Delay("", c.d); got != c.en {
			t.Errorf("Delay(zero, %v) = %q, want %q", c.d, got, c.en)
		}
	}
}
```

- [ ] **Step 2: Run them and confirm the failure**

Run: `go test ./internal/i18n/ -v`
Expected: FAIL — `undefined: Parse`, `Default`, `WeekdayAbbr`, `DateFormat`, `Delay`.

- [ ] **Step 3: Implement** the three files per the Interfaces block: `i18n.go` holds the type, the constants, `Supported` (guarded by an unexported `atomic`-free mutex-protected variable or a plain variable, the default is set once per process) and the package doc ("Package i18n holds the languages automation speaks and the formatters that depend on one"); `parse.go` holds `Parse`; `format.go` holds the three formatters with two small tables (`[7]string` weekdays, day unit `d`/`j`). A zero language is mapped to `English` by an unexported `func orEnglish(lang Language) Language`.

- [ ] **Step 4: Run the tests and the gate**

Run: `test -z "$(gofmt -l internal/i18n)" && go vet ./internal/i18n/ && go test ./internal/i18n/ -v`
Expected: PASS, four tests.

- [ ] **Step 5: Commit**

```bash
git add internal/i18n
git commit -m "feat(i18n): add the language type, locale parsing and formatters"
```

---

### Task 2: `internal/i18n/messages` — the catalogue, `T`, `Count`, and the catalogue tests

**Files:**
- Create: `internal/i18n/messages/messages.go` (`tables`, `Lookup`), `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`, `internal/i18n/messages/message_test.go` (package `messages_test`, so it may import `i18n`), `internal/i18n/message.go` (`T`, `Count`)
- Modify: `internal/i18n/i18n_test.go` (`TestT`, `TestCount`)

**Interfaces:**
- Consumes: Task 1 (`Language`, `English`, `French`, `Supported`).
- Produces:
  - `messages.English`, `messages.French` (`map[string]string`, one entry per key, grouped by prefix, English above French in the file's comment order);
  - `messages.Lookup(code string) (map[string]string, bool)` over `tables` (see *Shape of the message files*).
  - `func T(lang Language, key string, args ...any) string` — zero language → English; a key the language misses → `key` itself; `len(args) > 0` → `fmt.Sprintf(msg, args...)`.
  - `func Count(lang Language, n int, key string) string` — `key+".one"` when `n == 1`, `key+".other"` otherwise, formatted with `n` as the only argument.
  - Seed keys only — the catalogue grows with each migration task: `status.completed`, `status.failed`, `status.timeout`, `status.interrupted`, `status.skipped_precheck`, `status.missed`, `status.running` (French verbatim from `state.StatusLabel`: `réussie`, `échec`, `délai dépassé`, `interrompue`, `pré-vérification négative`, `manquée`, `en cours`; English: `completed`, `failed`, `timed out`, `interrupted`, `precheck negative`, `missed`, `running`) and the plural pair `tui.agenda.slots.one` / `tui.agenda.slots.other` (fr `"%d slot dû"` / `"%d slots dus"`, en `"%d slot due"` / `"%d slots due"` — the agenda summary of Task 10).

- [ ] **Step 1: Write the tests**

In `internal/i18n/i18n_test.go`:

```go
func TestT(t *testing.T) {
	if got := T(English, "status.completed"); got != "completed" {
		t.Errorf("T(en) = %q", got)
	}
	if got := T(French, "status.completed"); got != "réussie" {
		t.Errorf("T(fr) = %q", got)
	}
	if T("", "status.completed") != T(English, "status.completed") {
		t.Errorf("zero language is not English")
	}
	if got := T(French, "nope.missing"); got != "nope.missing" {
		t.Errorf("missing key: %q", got)
	}
	if got := T(English, "tui.agenda.slots.other", 3); got != "3 slots due" {
		t.Errorf("T with args = %q", got)
	}
}

func TestCount(t *testing.T) {
	for _, c := range []struct {
		lang Language
		n    int
		want string
	}{{English, 1, "1 slot due"}, {English, 3, "3 slots due"}, {French, 1, "1 slot dû"}, {French, 3, "3 slots dus"}, {"", 0, "0 slots due"}} {
		if got := Count(c.lang, c.n, "tui.agenda.slots"); got != c.want {
			t.Errorf("Count(%q, %d) = %q, want %q", c.lang, c.n, got, c.want)
		}
	}
}
```

In `internal/i18n/messages/message_test.go` (package `messages_test`, imports `go/ast`, `go/parser`, `go/token`, `i18n`, `messages`):

```go
func TestEveryKeyInBothLanguages(t *testing.T) {
	for k, v := range messages.English {
		if v == "" {
			t.Errorf("en: %q is empty", k)
		}
		if _, ok := messages.French[k]; !ok {
			t.Errorf("fr misses %q", k)
		}
	}
	for k, v := range messages.French {
		if v == "" {
			t.Errorf("fr: %q is empty", k)
		}
		if _, ok := messages.English[k]; !ok {
			t.Errorf("en misses %q (fr only)", k)
		}
	}
}

var verbRe = regexp.MustCompile(`%(?:%|[-+#0 ]*\d*(?:\.\d+)?[a-zA-Z])`)

func TestEveryPercentIsAVerb(t *testing.T) {
	for _, m := range []map[string]string{messages.English, messages.French} {
		for k, v := range m {
			if rest := verbRe.ReplaceAllString(v, ""); strings.Contains(rest, "%") {
				t.Errorf("%q holds a %% that is not a fmt verb: %q", k, v)
			}
		}
	}
	// Both languages of a key take the same arguments.
	for k, en := range messages.English {
		if n, m := len(verbRe.FindAllString(en, -1)), len(verbRe.FindAllString(messages.French[k], -1)); n != m {
			t.Errorf("%q: en has %d verbs, fr %d", k, n, m)
		}
		}
}

// TestSupportedLanguagesHaveAFile makes a third language one file: every
// language of Supported other than en and fr has its messages/<code>.go
// with the same keys as en, and is registered in tables.
func TestSupportedLanguagesHaveAFile(t *testing.T) {
	for _, lang := range i18n.Supported {
		if lang == i18n.English || lang == i18n.French {
			continue
		}
		keys := parseMessageFile(t, string(lang)+".go") // go/parser: the file's single var map literal
		for k := range messages.English {
			if _, ok := keys[k]; !ok {
				t.Errorf("messages/%s.go misses %q", lang, k)
			}
		}
		if _, ok := messages.Lookup(string(lang)); !ok {
			t.Errorf("language %q is not registered in tables", lang)
		}
	}
}

// TestTCallSitesUseExistingKeys: every i18n.T / i18n.Count call of the
// non-test files under internal/ and cmd/ (messages/ excluded) names a key
// of en. A literal key must exist; a concatenated prefix ("status."+code)
// must match at least one key.
func TestTCallSitesUseExistingKeys(t *testing.T) {
	literals, prefixes := walkCallSites(t, "../../../internal", "../../../cmd")
	for _, k := range literals {
		if _, ok := messages.English[k]; !ok {
			t.Errorf("call site key %q is not in en", k)
		}
	}
	for _, p := range prefixes {
		found := false
		for k := range messages.English {
			found = found || strings.HasPrefix(k, p)
		}
		if !found {
			t.Errorf("no en key under prefix %q", p)
		}
	}
}
```

- [ ] **Step 2: Run them and confirm the failure**

Run: `go test ./internal/i18n/... -v`
Expected: FAIL — `undefined: T`, `undefined: Count`, and `no Go files` or build errors for `internal/i18n/messages`.

- [ ] **Step 3: Implement** `messages.go`, `en.go`, `fr.go`, `message.go`. In `message_test.go`, `parseMessageFile` parses `./<code>.go` (the test's working directory is the package directory) and returns the keys of its one `var <Name> = map[string]string{…}` literal; `walkCallSites` skips `_test.go` files and `internal/i18n/messages/`, and for each `i18n.T(lang, key, …)` call records `key` as a literal (`*ast.BasicLit`) or as a prefix when it is a `BinaryExpr` whose left operand is a string literal ending in `.`; for `i18n.Count(lang, n, key)` it records `key+".one"` and `key+".other"` the same way.

- [ ] **Step 4: Run the tests and the gate**

Run: `test -z "$(gofmt -l internal/i18n)" && go vet ./internal/i18n/... && go test ./internal/i18n/... -v`
Expected: PASS — `TestParse`, `TestDefault_startsEnglish`, `TestWeekdayAbbrAndDateFormat`, `TestDelay`, `TestT`, `TestCount`, `TestEveryKeyInBothLanguages`, `TestEveryPercentIsAVerb`, `TestSupportedLanguagesHaveAFile` (no third language: trivially passes), `TestTCallSitesUseExistingKeys` (no call site yet: trivially passes).

- [ ] **Step 5: Commit**

```bash
git add internal/i18n
git commit -m "feat(i18n): add the message catalogue with T and Count"
```

---

### Task 3: Run artifact names — `report.md`, `journal.log`, `output.json`, French names still read

Independent of the language work: do it first so the test rewrites of the migration tasks touch each assertion once.

**Files:**
- Modify: `internal/runner/runner.go` (consts `reportFile`, `journalFile`), `internal/agent/agent.go` (`Build`'s `stdoutFile`), `internal/state/state.go` (`ReadReport`, `ReadJournal`, new `readArtifact`, `RunDir` doc comment)
- Test: `internal/state/state_test.go`, `internal/runner/runner_test.go`, `internal/agent/agent_test.go`, `internal/cli/terminal_internal_test.go`, `internal/cli/terminal_test.go`, `internal/tui/tui_test.go`

**Interfaces:**
- Consumes: `state.Dir.RunDir`, `fs.ErrNotExist`, `runner.reportFile` (compared with `plan.StdoutFile` in `Runner.run` to tell the JSON agent apart).
- Produces:
  - Writers: `runner.reportFile = "report.md"`, `runner.journalFile = "journal.log"` (unchanged), `agent.Build` returns `Plan.StdoutFile = "report.md"` for pi and command, `"output.json"` for ante.
  - Readers: `func (d Dir) readArtifact(runDir, english, french string) ([]byte, error)` (unexported) — reads `runDir/english`; on `fs.ErrNotExist` reads `runDir/french`; the returned error wraps `fs.ErrNotExist` only when both are missing, and any other read error is wrapped with the file it concerns. `ReadReport` calls it with `("report.md", "rapport.md")`, `ReadJournal` with `("journal.log", "journal.log")`. The error messages keep today's French wording in this task (the migration of Task 4 moves them to `i18n`).
  - `cli.report`, `cli.lastRun` and the TUI's `actions.Report`/`Journal` read through `ReadReport`/`ReadJournal` only (change any direct `os.ReadFile(… "rapport.md")` to these).

- [ ] **Step 1: Write the failing tests**

In `internal/state/state_test.go`:

```go
// A run recorded before the English names still has its report read.
func TestReadReport_bothGenerations(t *testing.T) {
	d := state.Dir{Root: t.TempDir()}
	legacy := state.RunMeta{Slug: "old", StartedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	id, err := d.StartRun(legacy)
	if err != nil {
		t.Fatal(err)
	}
	dir := d.RunDir("old", id)
	if _, err := d.ReadReport("old", id); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("no report at all: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rapport.md"), []byte("ancien"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := d.ReadReport("old", id); err != nil || string(b) != "ancien" {
		t.Errorf("legacy rapport.md: %q, %v", b, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := d.ReadReport("old", id); err != nil || string(b) != "new" {
		t.Errorf("both present: %q, %v; want the English one", b, err)
	}
}
```

(`errors`, `io/fs` imported; add `errors`, `io/fs` to the imports if missing.) In `internal/runner/runner_test.go` rename the assertions of `rapport.md` → `report.md` (lines ~83, ~248, ~337, ~387) and `sortie.json` → `output.json` (~250) and add, in the ante case, `if _, err := os.Stat(filepath.Join(sd.RunDir(slug, m.ID), "output.json")); err != nil { t.Errorf("output.json: %v", err) }`. In `internal/agent/agent_test.go` change the `StdoutFile` expectations to `report.md` (pi, command) and `output.json` (ante). In `internal/cli/terminal_internal_test.go` write `report.md` in `TestLastRun_colorsTheGlyphOnly`; in `internal/cli/terminal_test.go` add `TestReport_legacyRun`: a run directory holding `rapport.md` only, `cli.Run([]string{"report", slug}, …)` prints its content (same setup helper as the existing `report` test). In `internal/tui/tui_test.go` keep reading `journal.log` (unchanged name).

- [ ] **Step 2: Run them and confirm the failure**

Run: `go test ./internal/state/ ./internal/runner/ ./internal/agent/ ./internal/cli/ -run 'TestReadReport_bothGenerations|TestReport|Ante|Build|LastRun' -v`
Expected: FAIL — the writer tests find no `report.md`/`output.json`, `TestReadReport_bothGenerations` fails on the legacy read.

- [ ] **Step 3: Implement**: the two consts, `Build`'s two literals, `readArtifact` and its two callers, the `RunDir` doc comment (`meta.json and report.md`). Do not rename the prompt file.

- [ ] **Step 4: Run the whole Go gate**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS. Then `rg -n 'rapport\.md|sortie\.json' internal cmd` lists only `state.readArtifact`'s two French literals, the legacy tests and comments.

- [ ] **Step 5: Commit**

```bash
git add -A internal
git commit -m "feat(runner)!: write report.md and output.json, read the French names too"
```

---

### Task 4: Migrate `internal/state` — English by default, one French test

**Files:**
- Modify: `internal/state/state.go` (every `fmt.Errorf` that holds a French sentence), `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`
- Test: `internal/state/state_test.go`

**Interfaces:**
- Consumes: `i18n.Default()`, `i18n.T`, the `status.*` keys of Task 2.
- Produces: the keys `error.state.{homeDir,runDirCreate,runDirClaim,runsRead,metaRead,metaCorrupt,reportRead,journalRead,deadPid,tickStateRead,tickStateCorrupt,automationStateRead,automationStateCorrupt,automationDirCreate,rename,delete,serialize,write,renameIntoPlace,stateDirCreate}` — French verbatim from today's source, English a faithful translation with `« x »` rendered `"x"`, the same verbs (`%s`, `%d`) in both.
- **Wrapping rule, used by every migration task:** an error that wraps another is built `fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), key), err)` — the message carries no verb for the wrapped error, the parenthesised original stays last, `errors.Is`/`errors.As` keep working; a message with its own arguments carries `%s`/`%d` and goes through `i18n.T(lang, key, args…)`, alone in `fmt.Errorf("%s", msg)` or `errors.New(msg)` when nothing is wrapped. `Reconcile` writes `m.Error = i18n.T(i18n.Default(), "error.state.deadPid")`.
- `state.StatusLabel` and `state.WeekdayAbbr` are **not** touched here: Task 11 removes them together with their callers.

- [ ] **Step 1: Rewrite the tests** in `internal/state/state_test.go`: every expected French string and every `t.Errorf` message becomes English (list them with `rg -n '[éèêàçôûîïùâ]|«|»' internal/state/state_test.go`; the expected values are the `error.state.*` values of `en.go`). Add the package's one French test:

```go
// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	d := state.Dir{Root: t.TempDir()}
	id, err := d.StartRun(state.RunMeta{Slug: "x", StartedAt: time.Now(), Status: state.StatusRunning, PID: 1 << 30})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := d.Reconcile("x"); err != nil || n != 1 {
		t.Fatalf("Reconcile = %d, %v", n, err)
	}
	m, err := d.ReadMeta("x", id)
	if err != nil {
		t.Fatal(err)
	}
	if m.Status != state.StatusInterrupted || m.Error != "interrompue (pid mort)" {
		t.Errorf("reconciled meta: %q, %q", m.Status, m.Error)
	}
	_, err = d.ReadMeta("x", "absent")
	if err == nil || !strings.HasPrefix(err.Error(), "méta du run « absent » de « x » illisible (") || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadMeta error = %v", err)
	}
}
```

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/state/ -v`
Expected: FAIL — the English assertions against the still-French errors.

- [ ] **Step 3: Implement**: add the keys to `en.go`/`fr.go` (grouped under an `// state` comment), replace every `fmt.Errorf` of `state.go` per the wrapping rule, update the package doc comment's paragraph on error strings ("…are in the user's language through `internal/i18n`, the language being `i18n.Default()`").

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/i18n/... ./internal/state/ -v && rg -n '[éèêàçôûîïùâ]|«|»' internal/state/state.go; echo "rg exit $?"`
Expected: PASS; `rg` finds no literal (exit 1).

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS (the packages above `state` still print French through their own literals and through `state.StatusLabel`/`WeekdayAbbr`, untouched).

```bash
git add internal/state internal/i18n
git commit -m "refactor(state): build the user-facing errors through i18n"
```

---

### Task 5: Migrate `internal/registry`, and skip `preferences.toml` in the registry

**Files:**
- Modify: `internal/registry/registry.go`, `internal/registry/toml.go`, `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`
- Test: `internal/registry/registry_test.go`, `internal/registry/examples_test.go`

**Interfaces:**
- Consumes: `i18n.Default()`, `i18n.T`, Task 4's wrapping rule.
- Produces:
  - Keys `error.registry.{homeDir,relativePath,scheduleInvalid,timezoneUnknown,slugInvalid,nameRequired,commandRequired,agentUnknown,noOccurrence,graceNegative,timeoutMin,precheckTimeoutMin,promptRequired,promptTripleQuote,promptCarriageReturn,fileRead,fileUnreadable,fileError,dirRead,dirCreate,tmpWrite,rename,delete,tomlUnreadable,unknownKey}` — French verbatim, English faithful (`« x »` → `"x"`), same verbs.
  - `Store.List` skips the file named exactly `preferences.toml` (`if name == "preferences.toml" { continue }`, before the read), whatever its content: the preference file is read by `cli.lang()` (Task 8), never decoded as an automation. `Store.Load("preferences")` keeps its documented behaviour (it would try `preferences.toml`); no slug can be `preferences` through the form since nothing forbids it — out of scope, the spec only excludes the file from the directory listing.
  - The TOML struct tags, keys and defaults of `Decode`/`Encode` do not change (machine-facing).

- [ ] **Step 1: Write the failing tests**

In `internal/registry/registry_test.go`:

```go
// preferences.toml holds the user's language preference (read by the cli,
// never by the registry): the directory listing skips it, whatever it holds.
func TestList_skipsPreferencesFile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("alpha.toml", "name = \"Alpha\"\nagent = \"command\"\ncommand = \"true\"\nschedule = \"daily 09:00\"\nprompt = \"x\"\n")
	for _, content := range []string{"lang = \"fr\"\n", "", "not toml ["} {
		write("preferences.toml", content)
		autos, err := registry.Store{Dir: dir}.List()
		if err != nil || len(autos) != 1 || autos[0].Slug != "alpha" {
			t.Errorf("preferences.toml %q: List = %+v, %v; want alpha only, no error", content, autos, err)
		}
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
```

Then rewrite every other French expectation and `t.Errorf` message of `registry_test.go` and `examples_test.go` to English (`rg -n '[éèêàçôûîïùâ]|«|»|\b(le|la|les|est|dans|avec|pour|une|des|du)\b' internal/registry/*_test.go`).

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/registry/ -v`
Expected: FAIL — `TestList_skipsPreferencesFile` reports the `preferences.toml` content as a broken file ("lang"/"not toml" cases), the English assertions fail against the French errors.

- [ ] **Step 3: Implement**: the skip in `List`; the keys in `en.go`/`fr.go` (grouped under `// registry`); every `fmt.Errorf` of `registry.go` and `toml.go` per the wrapping rule; the package doc's paragraph on error strings rewritten as in Task 4.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/i18n/... ./internal/registry/ -v && rg -n '[éèêàçôûîïùâ]|«|»' internal/registry/*.go; echo "rg exit $?"`
Expected: PASS; `rg` matches only `_test.go` lines (the French test) — no literal in `registry.go`/`toml.go`.

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

```bash
git add internal/registry internal/i18n
git commit -m "refactor(registry): build the user-facing errors through i18n, skip preferences.toml"
```

---

### Task 6: Migrate `internal/agent`, `internal/power`, `internal/notify`

Three small packages with the same shape: package-level error builders, no receiver that could carry a language, so everything goes through `i18n.Default()`.

**Files:**
- Modify: `internal/agent/agent.go`, `internal/power/power.go`, `internal/notify/notify.go`, `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`
- Test: `internal/agent/agent_test.go`, `internal/power/power_test.go`, `internal/notify/notify_test.go`, `internal/notify/helper_test.go`, `internal/notify/helper_internal_test.go`

**Interfaces:**
- Consumes: `i18n.Default()`, `i18n.T`, Task 4's wrapping rule.
- Produces (French verbatim, English faithful, same verbs):
  - `error.agent.unknown` (`agent « %s » inconnu: choisir parmi pi, ante, command`), `error.agent.notFound` (`« %s » introuvable ou non exécutable dans le PATH`), `error.agent.isDir` (`%s est un répertoire`), `error.agent.notExecutable` (`%s n'est pas exécutable`).
  - `error.power.caffeinate` (`caffeinate impossible`, wrapped with the cause), `error.power.probeTimeout` (`%s : délai de garde dépassé`), `error.power.probeCancelled` (`%s : appel annulé (%s)`), `error.power.probeFailed` (`%s a échoué (%s)`).
  - `error.notify.timeout` (`osascript: délai de garde de %s dépassé`), `error.notify.cancelled` (`osascript: appel annulé (%s)`), `error.notify.failed` (`osascript a échoué (%s)`).
  - `notify.seconds` stays as it is (`10 s` is the same in both languages) and `notify.Script`/`quote`/`clip` are untouched (AppleScript, machine-facing).

- [ ] **Step 1: Write the tests**: in each `_test.go` rewrite every French expectation and `t.Errorf` message to English (`rg -n '[éèêàçôûîïùâ]|«|»' internal/agent internal/power internal/notify`), and add one `TestFrenchMessages` per package (never parallel):

```go
// internal/agent/agent_test.go
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	_, err := agent.Build(registry.Automation{Agent: "zzz"}, "")
	if err == nil || err.Error() != "agent « zzz » inconnu: choisir parmi pi, ante, command" {
		t.Errorf("Build = %v", err)
	}
	if _, err := agent.Resolve("nope-xyz", nil); err == nil || err.Error() != "« nope-xyz » introuvable ou non exécutable dans le PATH" {
		t.Errorf("Resolve = %v", err)
	}
}

// internal/power/power_test.go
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

// internal/notify/notify_test.go
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	err := (notify.OsaScript{Path: "/nonexistent-osascript"}).Notify(context.Background(), notify.Notification{Title: "t", Message: "m"})
	if err == nil || !strings.HasPrefix(err.Error(), "osascript a échoué (") {
		t.Errorf("Notify = %v", err)
	}
}
```

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/agent/ ./internal/power/ ./internal/notify/ -v`
Expected: FAIL — English assertions against the French errors (the French tests pass already; they pin the wording before it moves).

- [ ] **Step 3: Implement**: the keys under `// agent`, `// power`, `// notify` in `en.go`/`fr.go`; every `fmt.Errorf` of the three files per the wrapping rule (the three `(%w)`/`(%v)` of `Caffeinate.Acquire` wrap the cause: `fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.power.caffeinate"), err)`); the package doc paragraphs on error strings rewritten as in Task 4.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/i18n/... ./internal/agent/ ./internal/power/ ./internal/notify/ -v && rg -n '[éèêàçôûîïùâ]|«|»' internal/agent/agent.go internal/power/power.go internal/notify/notify.go internal/notify/helper.go; echo "rg exit $?"`
Expected: PASS; `rg` exit 1 (no literal left).

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

```bash
git add internal/agent internal/power internal/notify internal/i18n
git commit -m "refactor(agent,power,notify): build the user-facing errors through i18n"
```

---

### Task 7: Migrate `internal/runner` — the runner carries its language

**Files:**
- Modify: `internal/runner/runner.go`, `internal/runner/tick.go`, `internal/runner/notify.go`, `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`
- Test: `internal/runner/runner_test.go`, `internal/runner/tick_test.go`, `internal/runner/notify_test.go`, `internal/runner/notify_internal_test.go`

**Interfaces:**
- Consumes: `i18n.Language`, `i18n.T`, `i18n.Count`, `i18n.Delay`, `i18n.DateFormat`, the `status.*` keys, Task 4's wrapping rule.
- Produces:
  - `Runner.lang i18n.Language` (zero value: English); `func (r *Runner) SetLanguage(lang i18n.Language)`; unexported `func (r *Runner) language() i18n.Language` and `func (r *Runner) T(key string, args ...any) string` (= `i18n.T(r.language(), key, args…)`). Every message the runner produces goes through `r.T` — the receiver carries the language explicitly, never `i18n.Default()`.
  - `startedNotification`, `finishedNotification`, `missedNotification`, `agentLabel` become methods (they need `r.T`); `finishedNotification` builds its subtitle as `state.Glyph(status) + " " + r.T("status."+status)` and `" · " + i18n.Delay(r.language(), d)`.
  - Keys (French verbatim, English faithful, same verbs): `runner.alreadyRunning` (`exécution de « %s » déjà en cours`), shared I/O keys `io.write`, `io.read`, `io.open`, `io.mkdir` (`écriture|lecture|ouverture de « %s » impossible`, `création du dossier « %s » impossible`), `runner.warning` (`avertissement : %s`), the outcomes written to `meta.json`'s error — `runner.timeout` (`plafond de %d min atteint`), `runner.cancelled` (`annulée`), `runner.exitCode` (`code de sortie %d`), `runner.emptyReport` (`rapport vide`), `runner.precheckTimeout` (`pré-vérification: plafond de %d s atteint`), `runner.precheckFailed` (`pré-vérification: %s`), `runner.precheckExit` (`pré-vérification: code de sortie %d`) — and the launchd.log lines `tick.invalidFile` (`fichier invalide: %v`), `tick.powerCheck` (`vérification alimentation impossible (%v)`), `tick.noOccurrence` (`horaire sans prochaine occurrence`), `tick.missedDetail` (`%s de retard, délai %s`), `tick.missedReason` (`manquée : %s`, written to the missed meta's error), `tick.missed` (`manquée (%s)`), `tick.alreadyRunning` (`exécution déjà en cours`), `tick.deferred` (`reportée (capot fermé sur batterie, planifiée %s)`), `tick.launched` (`lancée (planifiée %s, %s de retard)`), `tick.notifyFailed` (`notification impossible (%v)`).
  - Notification keys: `notify.start.subtitle` (`exécution lancée à %s`), `notify.start.message` (`%s · au plus %d min`), `notify.missed.subtitle` (`créneau manqué`), `notify.missed.message` (`prévue le %s à %s · %s de retard` — three `%s`: the day formatted with `i18n.DateFormat(lang)`'s `day`, the clock, the delay; never a layout with words), `notify.missed.grace` (`, délai de rattrapage %s`), `notify.agent.command` (`commande shell`), `notify.agent.pi` (`agent pi`), `notify.agent.other` (`agent %s`).
  - `runner.Delay` stays in `tick.go` for the cli and the tui until Task 11; the runner's own code no longer calls it.

- [ ] **Step 1: Rewrite the tests**: every French expectation and `t.Errorf` message of the four test files becomes English (`rg -n '[éèêàçôûîïùâ]|«|»' internal/runner/*_test.go`); the expectations are the `runner.*`, `tick.*`, `notify.*`, `io.*`, `status.*` values of `en.go`. Add the package's one French test (never parallel) using the existing fakes of `runner_test.go` (fake executor, recording notifier, fixed clock, temp registry and state):

```go
// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English. The language
// is the receiver's, so the process default stays English.
func TestFrenchMessages(t *testing.T) {
	st, sd, clk := frenchFixture(t) // one command automation, a recording notifier, a fake executor exiting 1
	r := runner.New(st, sd, clk)
	r.SetLanguage(i18n.French)
	r.SetNotifier(rec)
	r.SetExecutor(exitOne{})
	m, err := r.Execute(context.Background(), "status", state.TriggerSchedule)
	if err != nil || m.Error != "code de sortie 1" {
		t.Fatalf("Execute: %+v, %v", m, err)
	}
	if len(rec.posts) != 2 || !strings.HasPrefix(rec.posts[0].Subtitle, "exécution lancée à ") || rec.posts[1].Subtitle != "✗ échec" {
		t.Errorf("notifications: %+v", rec.posts)
	}
	// A due slot past grace is recorded missed with the French reason and line.
	r.SetExecutor(nil)
	var logb bytes.Buffer
	r.Log = log.New(&logb, "", 0)
	if err := r.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logb.String(), "manquée (") {
		t.Errorf("tick log: %q", logb.String())
	}
}
```

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/runner/ -v`
Expected: FAIL — `undefined: SetLanguage`, English assertions against French strings.

- [ ] **Step 3: Implement** per the Interfaces block; the package doc's paragraph on error strings becomes "in the runner's language (`SetLanguage`, English when unset)".

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/i18n/... ./internal/runner/ -v && rg -n '[éèêàçôûîïùâ]|«|»' internal/runner/runner.go internal/runner/tick.go internal/runner/notify.go; echo "rg exit $?"`
Expected: PASS; `rg` lists only `func Delay`'s body and doc (French-only helper kept for Task 11).

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

```bash
git add internal/runner internal/i18n
git commit -m "refactor(runner): carry the language, messages through i18n"
```

---

### Task 8: Language detection in `internal/cli` — `lang()`, `current`, the default, the plumbing

**Files:**
- Create: `internal/cli/lang.go` (`lang`, `preference`, `systemLanguages`, `parseAppleLanguages`)
- Modify: `internal/cli/cli.go` (`Run`, `openTUI`, `env`, `prodEnv`, `env.runner`, `OpenTUI`'s type), `internal/cli/main_test.go` (`TestMain` pins the language and stubs `systemLanguages`), `internal/cli/cli_internal_test.go`, `internal/cli/cli_test.go` (the `OpenTUI` fakes take the language)

**Interfaces:**
- Consumes: `i18n.Parse`, `i18n.SetDefault`, `registry.DefaultDir`, `BurntSushi/toml` (already a dependency).
- Produces:
  - `var current i18n.Language` (package `cli`): `Run` sets `current = lang()` and calls `i18n.SetDefault(current)` as its first two statements, before the dispatch — so `usage()`, `version()`, `install()`, `uninstall()` and `execute`'s argument errors (Task 9) read a language before any `prodEnv()`. No line about the language is logged or printed.
  - `func lang() i18n.Language` — the spec's order: (1) `preference(dir)` with `dir` from `registry.DefaultDir()` (a failure of `DefaultDir` skips to 2, so the failure's own message has a language); (2) `i18n.Parse(os.Getenv("AUTOMATION_LANG"))`; (3) the first non-empty of `LANG`, `LC_ALL`, `LC_MESSAGES` through `i18n.Parse` — supported wins, unsupported skips the whole step; then `systemLanguages()`, first entry `i18n.Parse` accepts wins; (4) `i18n.English`.
  - `func preference(dir string) (i18n.Language, bool)` — `os.ReadFile(filepath.Join(dir, "preferences.toml"))`, `toml.Decode` into `struct{ Lang string `toml:"lang"` }`; missing file, missing key, unparsable file or unknown value → `false`, never an error printed. An empty file is a valid TOML document with no key → `false`.
  - `var systemLanguages = defaultsLanguages` — production: `exec.Command("defaults", "read", "-g", "AppleLanguages")`; `parseAppleLanguages(out string) []string` keeps every quoted item in order (both `("fr", "en")` and `{ "fr"; "en"; }` shapes); a command failure → `nil`. Tests replace the variable; `TestMain` stubs it to `func() []string { return nil }` and sets `os.Setenv("AUTOMATION_LANG", "en")` for the whole test binary, so no test ever reads the host's locale.
  - `env.lang i18n.Language`, copied from `current` by `prodEnv()`; `env.runner()` calls `r.SetLanguage(e.lang)`; `openTUI(stderr)` calls `OpenTUI(context.Background(), e.st, e.sd, current)`; `OpenTUI` becomes `var OpenTUI = tui.Run` of type `func(context.Context, registry.Store, state.Dir, i18n.Language) error` (the `tui.Run` signature changes in Task 10 — in this task declare the variable with the four-parameter type over a thin wrapper `func(ctx context.Context, st registry.Store, sd state.Dir, _ i18n.Language) error { return tui.Run(ctx, st, sd) }`, removed in Task 10).

- [ ] **Step 1: Write the failing tests** in `internal/cli/cli_internal_test.go` (package `cli`, never parallel):

```go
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

func TestParseAppleLanguages(t *testing.T) {
	for out, want := range map[string][]string{
		"(\n    \"fr\",\n    \"en\"\n)\n":           {"fr", "en"},
		"{\n    \"fr\";\n    \"en\";\n}\n": {"fr", "en"},
		"":                     nil,
	} {
		if got := parseAppleLanguages(out); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("parseAppleLanguages(%q) = %v", out, got)
		}
	}
}
```

In `internal/cli/cli_internal_test.go` also `TestRun_setsTheDefault`: `t.Setenv("AUTOMATION_LANG", "fr")`, `t.Cleanup(func() { i18n.SetDefault(i18n.English) })`, `Run([]string{"version"}, &out, &errb)` → `current == i18n.French && i18n.Default() == i18n.French`, and `prodEnv().lang == i18n.French`. In `internal/cli/cli_test.go` the two `OpenTUI` fakes take a fourth `lang i18n.Language` argument and the first asserts `lang == i18n.English`.

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/cli/ -run 'TestLang|TestParseAppleLanguages|TestRun_setsTheDefault' -v`
Expected: FAIL — `undefined: lang`, `systemLanguages`, `parseAppleLanguages`, `current`.

- [ ] **Step 3: Implement** per the Interfaces block; `TestMain` in `main_test.go` gains `systemLanguages = func() []string { return nil }` and `os.Setenv("AUTOMATION_LANG", "en")` before `m.Run()`.

- [ ] **Step 4: Run the package tests**

Run: `go test ./internal/cli/ -v`
Expected: PASS (the cli messages are still French literals until Task 9; `AUTOMATION_LANG=en` only fixes the resolved language).

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

```bash
git add internal/cli
git commit -m "feat(cli): resolve the user's language once per process"
```

---

### Task 9: Migrate the `internal/cli` messages — English usage, `usageText` kept for the docs script

**Files:**
- Modify: `internal/cli/cli.go`, `internal/cli/version.go`, `internal/cli/install.go`, `internal/cli/list.go`, `internal/cli/report.go`, `internal/cli/prune.go`, `internal/cli/toggle.go`, `internal/cli/notify.go`, `internal/cli/terminal.go`, `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`
- Test: `internal/cli/*_test.go` (`cli_test.go`, `cli_internal_test.go`, `install_test.go`, `list_test.go`, `notify_test.go`, `terminal_test.go`, `terminal_internal_test.go`, `version_test.go`)

**Interfaces:**
- Consumes: `cli.current` (Task 8), `i18n.T`, `i18n.WeekdayAbbr`, `i18n.DateFormat`, `i18n.Delay`, the `status.*` keys.
- Produces:
  - Every user-facing string of the package is `i18n.T(current, key, args…)` (or `i18n.T(current, "status."+status)` for a status code): the usage, the argument errors of `execute` (`cli.execute.unknownTrigger` `déclencheur « %s » inconnu: choisir schedule ou manual`, `cli.execute.unexpectedArgs` `arguments inattendus: %s`), `version`'s lines, `install`/`uninstall`'s lines and errors, the `list` table headers and cells (the *DERNIER* column header becomes `LAST`; weekday and dates through `i18n.WeekdayAbbr(current, …)` and `i18n.DateFormat(current)`), `runs`'s cells (`cli.runs.*`, the delay through `i18n.Delay(current, …)`), `report`'s errors, `prune`'s messages and errors, `enable`/`disable`'s lines, `notify`'s test output, `terminal.go`'s messages. Keys follow the grammar (`cli.<subcommand>.<what>`); French verbatim, English faithful with `« x »` → `"x"`.
  - `cli.go` keeps `const usageText` as the **English** usage (same layout: two leading spaces per subcommand line, which `verify-reference.mjs`'s regex reads), and `usage()` prints `i18n.T(current, "cli.usage")`; `cli.usage` in `fr.go` is today's French usage verbatim, in `en.go` exactly `usageText`'s text.
  - `openTUI`'s and `execute`'s/`tick`'s `prodEnv()` errors print as before (`err` already carries the language through `i18n.Default()`, set by `Run`).

- [ ] **Step 1: Write the failing tests**: rewrite every French expectation and `t.Errorf` message of the cli tests to English (`rg -n '[éèêàçôûîïùâ]|«|»' internal/cli/*_test.go`; the `OpenTUI` fake's error `lancement de l'interface impossible` becomes `cannot open the interface`); `TestRun_upgradeIsUnknown` keeps asserting `Usage` on stderr (English usage starts with `Usage: automation <command> [arguments]`). Add in `cli_internal_test.go`:

```go
// usageText is what the docs script reads by regex: it never diverges from
// the English message.
func TestUsageTextMatchesEnglishMessage(t *testing.T) {
	if usageText != i18n.T(i18n.English, "cli.usage") {
		t.Errorf("usageText differs from cli.usage (en)")
	}
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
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
}
```

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/cli/ -v`
Expected: FAIL — English assertions against the French literals; `TestUsageTextMatchesEnglishMessage` fails (`usageText` is French).

- [ ] **Step 3: Implement**: the keys under `// cli` in `en.go`/`fr.go`; the replacements file by file; `usageText` rewritten in English; `list.go`'s `lastRun` dates through the English layouts when `current` is English (the `TestLastRun_colorsTheGlyphOnly` expectations `03/12 09:00` stay: American MM/DD is the English `short`). The package doc's "Messages to the user are in French" becomes "in the user's language (`current`, Task 8's `lang()`)".

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/i18n/... ./internal/cli/ -v && rg -n '[éèêàçôûîïùâ]|«|»' internal/cli/*.go; echo "rg exit $?"`
Expected: PASS; `rg` lists only the `TestFrenchMessages` lines and the French `cli.usage` mention in a comment, if any — no literal in a non-test file.

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./... && go run ./cmd/automation help 2>&1 | head -1`
Expected: PASS; the first line prints `Usage: automation <command> [arguments]` on an English machine. `AUTOMATION_LANG=fr go run ./cmd/automation help 2>&1 | head -1` prints `Usage : automation <commande> [arguments]`.

```bash
git add internal/cli internal/i18n
git commit -m "feat(cli): print the usage, tables and errors in the user's language"
```

---

### Task 10: Migrate `internal/tui` — the model carries its language, `Run` takes it

The largest rewrite; the model has a language, so nothing here reads `i18n.Default()`.

**Files:**
- Modify: `internal/tui/tui.go` (`Run`, `newTUIRunner`), `internal/tui/model.go` (`lang`, `newModelWith`, `newModel`, `T`), `internal/tui/views.go`, `internal/tui/keys.go`, `internal/tui/form.go`, `internal/tui/form_help.go`, `internal/tui/confirm.go`, `internal/tui/activity.go`, `internal/tui/graph.go`, `internal/tui/actions.go` (its runner gets the language), `internal/cli/cli.go` (`OpenTUI = tui.Run` directly), `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`
- Test: `internal/tui/model_test.go`, `actions_test.go`, `activity_test.go`, `graph_test.go`, `form_test.go`, `form_help_test.go`, `layout_test.go`, `tui_test.go`, `markdown_test.go` (unchanged if it asserts no label), `color_test.go` (unchanged)

**Interfaces:**
- Consumes: `i18n.Language`, `i18n.T`, `i18n.Count`, `i18n.WeekdayAbbr`, `i18n.DateFormat`, `i18n.Delay`, the `status.*` and `tui.agenda.slots` keys.
- Produces:
  - `func Run(ctx context.Context, st registry.Store, sd state.Dir, lang i18n.Language) error` — `newTUIRunner(st, sd)` calls `r.SetLanguage(lang)`; the model gets the language.
  - `model.lang i18n.Language`; `func (m *model) T(key string, args ...any) string` (= `i18n.T(m.lang, key, args…)`); `newModelWith(act, ctx, now, installed, lang i18n.Language)`; `newModel(act, ctx, now, installed, lang)`; every test builder passes `i18n.English` (or `i18n.French` in the French test).
  - Every label of `views.go`, `keys.go` (key hints), `form.go`, `form_help.go`, `confirm.go`, `activity.go`, `graph.go` becomes `m.T(…)`; `statusLabel(status)` becomes `i18n.T(m.lang, "status."+status)`; weekday abbreviations and dates go through `i18n.WeekdayAbbr(m.lang, …)` and `i18n.DateFormat(m.lang)`; durations through `i18n.Delay(m.lang, …)`; the agenda summary through `i18n.Count(m.lang, n, "tui.agenda.slots")` and its siblings. Keys follow the grammar (`tui.list.*`, `tui.detail.*`, `tui.history.*`, `tui.report.*`, `tui.agenda.*`, `tui.graph.*`, `tui.confirm.*`, `tui.key.<key>`, `tui.help.<view>.<n>`, `form.label.<field>`, `form.help.<field>`); French verbatim, English faithful and **short enough for the 80-column footer rule** (`helpLines`); `state.Glyph` and the colours are untouched; `demo.go` is untouched (user data).
  - `internal/cli/cli.go`: `OpenTUI = tui.Run` directly (the wrapper of Task 8 goes).

- [ ] **Step 1: Write the tests**: rewrite every French expectation and `t.Errorf` message of the tui tests to English (`rg -n '[éèêàçôûîïùâ]|«|»' internal/tui/*_test.go` — e.g. `Agenda — semaine 50` → `Agenda — week 50`, `lun. 07` → `Mon 07`, `réussite 14 j :` → `14-day success:`, `aucune exécution ce jour` → `no run that day`); `layout_test.go` keeps its width/height bounds (the English labels must fit). Add the package's one French test (never parallel) in `model_test.go`:

```go
// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	m := newFrenchModel(t) // newAgendaTestModel's fixture with i18n.French as the language
	for _, want := range []string{"Agenda — semaine 50", "lun. 07", "slots dus", "aucune exécution ce jour"} {
		if !strings.Contains(Strip(viewAgenda(m)), want) {
			t.Errorf("agenda lacks %q", want)
		}
	}
	m.Update(key(tea.KeyEsc))
	m.Update(press('n'))
	if !strings.Contains(Strip(m.View()), "nom") { // the form's name label, today's wording
		t.Errorf("form label in French missing")
	}
}
```

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/tui/ -v`
Expected: FAIL — `undefined: newModelWith` with five arguments, English assertions against the French literals.

- [ ] **Step 3: Implement** per the Interfaces block; `tui.go`'s package doc "Text shown to the user is in French" becomes "in the model's language (`lang`, English when zero)".

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/tui/ ./internal/cli/ -v && rg -n '[éèêàçôûîïùâ]|«|»' internal/tui/*.go; echo "rg exit $?"`
Expected: PASS; `rg` lists only `demo.go` and the French test.

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

```bash
git add internal/tui internal/cli internal/i18n
git commit -m "feat(tui): show the interface in the model's language"
```

---

### Task 11: Snapshots in two languages — `tui.Snapshot(view, lang, w, h)`, `tui-snapshot -lang`

**Files:**
- Modify: `internal/tui/snapshot.go`, `cmd/tui-snapshot/main.go`
- Test: `internal/tui/snapshot_test.go`, `cmd/tui-snapshot/main_test.go`

**Interfaces:**
- Consumes: `newModelWith(…, lang)` (Task 10), `demo.go` (unchanged: names, folders, prompts and reports stay as they are).
- Produces:
  - `func Snapshot(view SnapshotView, lang i18n.Language, width, height int) string` — `newSnapshotModel(width, height, lang)`; a zero language renders English; the locale pinning (`demoParis()`, `demoNow`) is unchanged so a capture is the same on every machine.
  - `cmd/tui-snapshot`: `-lang en|fr` flag (default `en`; any other value: exit 2 with `unknown language %q: en or fr` and the usage); the usage text (English, machine-facing, unchanged otherwise) reads `tui-snapshot [-view list|history|form|agenda|graph] [-lang en|fr] [-width 100] [-height 24]`; the call becomes `tui.Snapshot(view, lang, *width, *height)`.

- [ ] **Step 1: Write the tests**

In `internal/tui/snapshot_test.go`: the existing per-view assertions (today's French strings) move into `TestSnapshot_frenchIsVerbatim` calling `Snapshot(v, i18n.French, 100, 30)`; add the English twins as the default:

```go
func TestSnapshot_englishIsTheDefault(t *testing.T) {
	for _, v := range snapshotViews {
		if Snapshot(v, "", 100, 30) != Snapshot(v, i18n.English, 100, 30) {
			t.Errorf("%s: zero language is not English", v)
		}
	}
	for view, wants := range map[SnapshotView][]string{
		ViewList:   {"LAST", "schedule"}, // the list's column headers and a cell, in English
		ViewAgenda: {"Agenda — week 50", "Mon 07", "slots due"},
		ViewGraph:  {"Graph —", "14-day success:"},
	} {
		s := Strip(Snapshot(view, i18n.English, 100, 30))
		for _, want := range wants {
			if !strings.Contains(s, want) {
				t.Errorf("%s: English snapshot lacks %q", view, want)
			}
		}
	}
}
```

In `cmd/tui-snapshot/main_test.go`: `-lang fr` with `-view list` exits 0 and prints a first line containing the French list title; `-lang xx` exits 2 with `unknown language "xx"`; no `-lang` prints the English title.

- [ ] **Step 2: Run and confirm the failure**

Run: `go test ./internal/tui/ ./cmd/tui-snapshot/ -run 'Snapshot|lang' -v`
Expected: FAIL — `Snapshot` takes three arguments, `-lang` is rejected by the flag set.

- [ ] **Step 3: Implement** the signature, the flag and the usage.

- [ ] **Step 4: Run the package tests**

Run: `go test ./internal/tui/ ./cmd/tui-snapshot/ -v`
Expected: PASS.

- [ ] **Step 5: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS. (`docs/src/assets/captures/*.html` are now stale in French; `pnpm snapshots:check` is red until Task 15 regenerates them — expected, do not run the docs gate before Task 15.)

```bash
git add internal/tui/snapshot.go internal/tui/snapshot_test.go cmd/tui-snapshot
git commit -m "feat(tui-snapshot): add the -lang flag, English by default"
```

---

### Task 12: Remove the French-only helpers, add the French-literal scan

Closes the Go migration: no French literal outside `messages/`, no second table for a message.

**Files:**
- Delete: `state.StatusLabel`, `state.WeekdayAbbr` and `weekdayAbbr` (`internal/state/state.go`), `runner.Delay` (`internal/runner/tick.go`), their tests `TestWeekdayAbbr`, `TestStatusLabel` (`internal/state/state_test.go`)
- Create: `internal/i18n/messages/allow.go` (`Allowed`)
- Modify: `internal/i18n/messages/message_test.go` (`TestNoFrenchLiteralOutsideMessages`), the call sites the deletions break (none expected after Tasks 7, 9, 10: `rg -n 'state\.StatusLabel|state\.WeekdayAbbr|runner\.Delay' internal cmd` must be empty before this task starts — if not, route them through `i18n.T`/`i18n.WeekdayAbbr`/`i18n.Delay` with the receiver's language or `current`)

**Interfaces:**
- Produces:
  - `messages.Allowed = []string{"caffeinate", "cron", "prompt", "rapport.md", "journal.log", "sortie.json"}` — the legacy names the reader accepts and three English words the scan would otherwise flag (`prompt` is in the French word list).
  - `FrenchLiteral` (in `message_test.go`): a regex matching either a whole lowercase word (`[^\p{L}]`-bounded, case-insensitive on the first letter) of the French word list — the 150 most common French words, started by `le la les de du des une est et à pour dans avec sur par que qui pas plus ou où ce ces aux cette au` — or any word carrying one of `é è ê à ç ô û î ï ù â`. The builder prunes the list against the final tree and documents every pruning in the test's comment (known collisions: `plus`, `tour`, `cent`, `bien`, `mal`, `car`, `fin`, `son`, `mon`, `ma`, `nas`, `sur` — drop the ones that are English words or appear in English messages; keep `é/è/…` rule as the main net).
  - `TestNoFrenchLiteralOutsideMessages`: `go/parser` over every non-test `.go` file under `internal/` and `cmd/`, skipping `internal/i18n/messages/` and `internal/tui/demo.go`; every `*ast.BasicLit` string (interpreted and raw) whose value, after cutting struct-tag text, matches `FrenchLiteral` and is not in `messages.Allowed`, is reported with file:line and the literal. Comments are never literals to the parser, so they need no rule.

- [ ] **Step 1: Write the failing test** (`TestNoFrenchLiteralOutsideMessages` and `messages/allow.go`)

Run: `go test ./internal/i18n/messages/ -run TestNoFrenchLiteralOutsideMessages -v`
Expected: FAIL or PASS depending on what Tasks 4–11 left: the report lists every remaining literal with its file:line (expected hits: `state.StatusLabel`/`WeekdayAbbr` bodies, `runner.Delay`, any missed `fmt.Errorf`).

- [ ] **Step 2: Delete the three helpers and their tests; fix every literal the scan reports** (by routing through `i18n`, never by widening `Allowed` beyond the spec's six entries — an exception needs a comment naming the reason).

- [ ] **Step 3: Run the catalogue tests**

Run: `go test ./internal/i18n/... -v && rg -n 'state\.StatusLabel|state\.WeekdayAbbr|runner\.Delay' internal cmd docs/scripts; echo "rg exit $?"`
Expected: PASS; `rg` exit 1 — except `docs/scripts/verify-reference.mjs`, which still reads `StatusLabel`'s body and is moved to `fr.go` in Task 13.

- [ ] **Step 4: Run the whole Go gate, then commit**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: PASS.

```bash
git add -A internal
git commit -m "refactor: remove the French-only status, weekday and delay helpers, forbid French literals outside messages"
```

---

### Task 13: `verify-reference.mjs` reads the message maps; the reference pages it checks

**Files:**
- Modify: `docs/scripts/verify-reference.mjs`, `docs/scripts/verify-reference.test.mjs`, `docs/src/content/docs/reference/statuses.md`, `docs/src/content/docs/reference/cli.md`, `docs/src/content/docs/reference/environment.md`, `docs/src/content/docs/reference/files.md`

**Interfaces:**
- Consumes: `messages/<code>.go`'s `var <Name> = map[string]string{…}` (Task 2's shape), `cli.usageText` (English, Task 9), `os.Getenv("AUTOMATION_LANG")` in `internal/cli/lang.go` (Task 8).
- Produces (script):
  - `readMessageMap(code)` → a JS object of `internal/i18n/messages/<code>.go`: regex `\bvar\s+\w+\s*=\s*map\[string\]string\s*\{`, body through `findMatchingDelimiter`, pairs `"key"\s*:\s*"value"` with Go escapes decoded by `JSON.parse` of each quoted side; `null` when the file or the literal is missing (reported as an error).
  - Check 4 (statuses): `extractStringConstants(stateGo, 'Status')` and `extractGoFuncBody(stateGo, 'StatusLabel')`+`extractReturnStrings` are replaced — every `status.*` key of `readMessageMap('en')` must be in `readMessageMap('fr')`, and both the English and the French value must appear in `reference/statuses.md` (`statusesMd.includes(label)`); the glyphs and no-run glyph extractions are unchanged.
  - `KEY_FILE_PATHS` gains `report.md`, `journal.log`, `output.json` and keeps `rapport.md`, `sortie.json` (the French `journal.log` was already listed).
  - `ENV_SOURCE_FILES` gains `internal/cli/lang.go`, so `AUTOMATION_LANG` is required in `reference/environment.md`.
  - Check 1 (`extractUsageSubcommands`) is unchanged: it reads the English `const usageText` block.
- Produces (pages): `reference/statuses.md` gains a *French* column beside the English label (one row per status, values = `fr.go`); `reference/cli.md`'s column *French usage text* becomes *Usage text (English)* and a second column *French* (one row per subcommand, values from `en.go`/`fr.go`'s `cli.usage` lines); `reference/environment.md` documents `AUTOMATION_LANG` (values `fr`/`en`, the second step of the order, the plist/wrapper knob) beside `AUTOMATIONS_CONFIG_DIR`; `reference/files.md` documents `preferences.toml` (the `lang` key, optional, read before anything else) and the two generations of artifact names (`report.md`, `journal.log`, `output.json`; `rapport.md` and `sortie.json` still read for one minor version).

- [ ] **Step 1: Write the failing script tests** in `docs/scripts/verify-reference.test.mjs` (node --test): `readMessageMap('en')` returns an object with `status.completed === 'completed'` and `readMessageMap('fr')` with `'réussie'`; `readMessageMap('xx')` returns `null`; `verifyReference(repoRoot)` returns no error mentioning `StatusLabel`; with a fixture copy of the repo where `reference/statuses.md` lacks `échec`, one error `reference/statuses.md: missing French label "échec"`.

- [ ] **Step 2: Run and confirm the failure**

Run (from `docs/`): `pnpm test 2>&1 | tail -20 && pnpm verify:reference; echo "exit $?"`
Expected: the new cases FAIL (`readMessageMap` undefined); `verify:reference` fails on `could not extract StatusLabel strings` and on `reference/files.md: missing key path "report.md"`.

- [ ] **Step 3: Implement** the script changes and the four pages.

- [ ] **Step 4: Run the docs checks that do not need the build**

Run (from `docs/`): `pnpm test && pnpm verify:reference`
Expected: `verify-reference: ok (N checks)` with N greater than before; node --test passes.

- [ ] **Step 5: Commit**

```bash
git add docs/scripts/verify-reference.mjs docs/scripts/verify-reference.test.mjs docs/src/content/docs/reference
git commit -m "docs(reference): read status labels from the message maps, document AUTOMATION_LANG, preferences.toml and the artifact names"
```

---

### Task 14: Site i18n infrastructure — locales, sidebar labels, footer keys, landing dictionary

**Files:**
- Modify: `docs/astro.config.mjs`, `docs/src/content.config.ts`, `docs/src/components/Footer.astro`, `docs/src/content/docs/index.mdx`, `docs/README.md`
- Create: `docs/src/content/i18n/en.json`, `docs/src/content/i18n/fr.json`, `docs/src/i18n/landing.ts`

**Interfaces:**
- Consumes: Starlight 0.43.2 i18n (`defaultLocale`, `locales`, per-locale `label` objects *(Amended 2026-12-18: Starlight 0.43.2 has no per-locale `label` object — the sidebar keeps the English `label` and adds `translations: { fr: … }`.)*, `Astro.locals.t`, `i18nSchema`), `Astro.currentLocale` (`root` → `en`) *(Amended 2026-12-18: MDX cannot read `Astro.currentLocale`, so the landing markup lives in `src/components/Landing.astro`.)*.
- Produces:
  - `astro.config.mjs`: `defaultLocale: 'root'`, `locales: { root: { label: 'English', lang: 'en' }, fr: { label: 'Français', lang: 'fr' } }`; the six sidebar groups keep the English `label` and get `translations: { fr: … }` *(Amended 2026-12-18: Starlight 0.43.2 has no per-locale `label` object)* with the French labels `Prise en main`, `Concepts`, `Guides`, `Référence`, `Décisions`, `Journal des modifications`. English pages stay where they are.
  - `content.config.ts`: an `i18n` collection (`defineCollection({ type: 'data', schema: i18nSchema({ extend: … }) })`) requiring the four custom keys `footer.docs`, `footer.changelog`, `footer.github`, `footer.builtFor`; `src/content/i18n/en.json` and `fr.json` hold them (French = the footer's current strings, verbatim; English = their translation). `Footer.astro` reads `Astro.locals.t` for the four keys; Starlight's own French UI strings (theme toggle, sidebar…) need nothing.
  - `src/i18n/landing.ts`: `export const landing = { en: { 'hero.eyebrow': …, 'hero.title': …, 'hero.lead': …, … }, fr: { …same keys… } }` — every hard-coded hero/landing string of `index.mdx` moves there (French verbatim, English translated); `Landing.astro` picks `landing[Astro.currentLocale === 'fr' ? 'fr' : 'en']` *(Amended 2026-12-18: MDX has no `Astro`, so the landing markup lives in `src/components/Landing.astro` and `index.mdx` renders `<Landing />`)*; the `lang-note` paragraph ("the interface is in French") is removed.
  - `docs/README.md`: the two locales, where a French page goes (`src/content/docs/fr/<same path>`), `pnpm snapshots` writes both languages.

- [ ] **Step 1: Write the failing check** — in `docs/scripts/check-dist.test.mjs` nothing changes (rules are the same); the failing observation is the build: `pnpm build` succeeds today but `dist/fr/` does not exist.

Run (from `docs/`): `mise exec node@22 -- pnpm build >/dev/null 2>&1; test -d dist/fr/index.html; echo "exit $?"`
Expected: `exit 1` (no French route).

- [ ] **Step 2: Implement** the five files and the three new files.

- [ ] **Step 3: Build and check**

Run (from `docs/`): `mise exec node@22 -- pnpm build 2>&1 | tail -5 && mise exec node@22 -- pnpm check:dist && ls dist/fr | head`
Expected: build OK; `check-dist` passes; `dist/fr/` exists (fallback pages for the English tree at this point — Starlight generates them for a declared locale; if Starlight instead refuses a locale without content, do Task 16's `fr/index.mdx` first and resume here). The footer on `/automations/` reads the English keys, on `/automations/fr/` the French ones (checked again in Task 16 once the pages exist).

- [ ] **Step 4: Commit**

```bash
git add docs/astro.config.mjs docs/src/content.config.ts docs/src/components/Footer.astro docs/src/content/i18n docs/src/i18n docs/src/content/docs/index.mdx docs/README.md
git commit -m "feat(docs): declare the French locale, per-locale sidebar, footer keys and landing dictionary"
```

---

### Task 15: Translation guard, locale-aware `TuiFrame`, captures in both languages

**Files:**
- Create: `docs/scripts/check-translations.mjs`, `docs/scripts/check-translations.test.mjs`
- Modify: `docs/src/components/TuiFrame.astro`, `docs/scripts/generate-snapshots.mjs`, `docs/src/assets/captures/{list,history,form,agenda,graph}.html` (regenerated in English), `docs/src/assets/captures/fr/{list,history,form,agenda,graph}.html` (new, French)

**Interfaces:**
- Consumes: `tui-snapshot -lang` (Task 11), `Astro.currentLocale`, `docs/src/content/docs/fr/` (Task 16).
- Produces:
  - `check-translations.mjs`: `export function checkTranslations(docsDir)` walks `docsDir/<locale>/**/*.md{,x}` for every directory directly under `docsDir` that is a Starlight locale other than the root (today `fr`), and returns `{ errors, missing }`: `errors` lists each file with no twin at the same relative path under `docsDir` (a French page with no English twin — a build error per the spec, caught here with a clear message); `missing` lists the English pages without a French twin (information). `pnpm test` runs it through `check-translations.test.mjs` (`node --test scripts/*.test.mjs` already globs it): the test calls `checkTranslations(new URL('../src/content/docs', import.meta.url).pathname)` on the real tree, asserts `errors` is empty, prints `missing` with `console.log` (28 pages today — the list Task 17 pastes into the issue), and checks a temp fixture with an orphan `fr/orphan.md` → one error.
  - `TuiFrame.astro`: `const locale = Astro.currentLocale === 'fr' ? 'fr/' : ''` picks `../../assets/captures/${locale}${Capture.name}.html`; the component's capture map imports both generations (`captures/<name>.html` and `captures/fr/<name>.html`); a missing localized import throws at build time with the page path (`Astro.url.pathname`) and the capture name in the message.
  - `generate-snapshots.mjs`: `const LANGS = ['en', 'fr']`; for each `view × lang` run `go run ./cmd/tui-snapshot -view <view> -lang <lang> -width 100 -height 24`, convert with the existing `ansi-to-html.mjs`, write `captures/<view>.html` for `en` and `captures/fr/<view>.html` for `fr` (`fs.mkdirSync(…, { recursive: true })`); `--check` compares both and prints `snapshots:check: ok (en: list, …; fr: list, …)`.

- [ ] **Step 1: Write the failing tests**: `check-translations.test.mjs` (fixture and real tree); `verify-reference.test.mjs`/`check-dist.test.mjs` unchanged. Run (from `docs/`): `mise exec node@22 -- pnpm test 2>&1 | tail -30`
Expected: FAIL — `check-translations.test.mjs` cannot import `checkTranslations`.

- [ ] **Step 2: Implement** the script and its test, `TuiFrame.astro`, `generate-snapshots.mjs`.

- [ ] **Step 3: Regenerate the captures and check them**

Run (from `docs/`): `mise exec node@22 -- pnpm snapshots && mise exec node@22 -- pnpm snapshots:check && ls src/assets/captures src/assets/captures/fr && rg -c 'Agenda —' src/assets/captures/agenda.html src/assets/captures/fr/agenda.html`
Expected: `snapshots:check: ok (…)`; ten files listed; `agenda.html` holds `Agenda — week` and `fr/agenda.html` holds `Agenda — semaine` (the English capture is the regenerated default, the French one today's content verbatim).

- [ ] **Step 4: Run the docs gate**

Run (from `docs/`): `mise exec node@22 -- pnpm test && mise exec node@22 -- pnpm verify:reference && mise exec node@22 -- pnpm snapshots:check && mise exec node@22 -- pnpm build && mise exec node@22 -- pnpm check:dist`
Expected: all exit 0; the test output lists the 28 pages without a French twin.

- [ ] **Step 5: Commit**

```bash
git add docs/scripts docs/src/components/TuiFrame.astro docs/src/assets/captures
git commit -m "feat(docs): guard translations, pick captures by locale, capture both languages"
```

---

### Task 16: The five French pages, and the English pages that described a French-only interface

**Files:**
- Create: `docs/src/content/docs/fr/index.mdx`, `docs/src/content/docs/fr/get-started/install.md`, `docs/src/content/docs/fr/get-started/first-automation.mdx`, `docs/src/content/docs/fr/reference/cli.md`, `docs/src/content/docs/fr/reference/statuses.md`
- Modify: `docs/src/content/docs/reference/keybindings.md`, `docs/src/content/docs/concepts/terminal-ui.mdx`, and every other English page that says the interface is in French (`rg -n -i 'french|français|en français' docs/src/content/docs --glob '!fr/**'` — expected: `get-started/install.md`, `get-started/first-automation.mdx`, `guides/troubleshooting.md`, `concepts/*.mdx`)

**Interfaces:**
- Consumes: `captures/fr/*.html` (Task 15), `TuiFrame` locale pick, the sidebar labels and footer keys (Task 14), `messages/fr.go` for the labels.
- Produces:
  - The five French pages: same file names and `sidebar.order` as their English twins; `title`/`description` translated; a translation of the English page's content (the English page stays the source of truth — a translated page never adds a section); every link to a page that has a French twin points at `/automations/fr/…`, every other link stays at the English root URL; `<TuiFrame capture="list" … />` works unchanged (it picks `captures/fr/` under `/fr/`).
  - `reference/keybindings.md`: a *French* column beside the English key hints (one row per binding, values from `fr.go`'s `tui.key.*`).
  - `concepts/terminal-ui.mdx`: the embedded captures are the English ones (the default since Task 15); each figure's caption names the French labels in parentheses where they differ (`LAST (DERNIER)`, `Agenda — week 50 (Agenda — semaine 50)`); a sentence says the interface follows the Mac's language and how to force it (`preferences.toml`, `AUTOMATION_LANG`).
  - Every English page drops "French" where it described a limitation; the pages keep their URLs.

- [ ] **Step 1: Create the five pages and update the English ones.**

- [ ] **Step 2: Run the translation guard and the docs gate**

Run (from `docs/`): `mise exec node@22 -- pnpm test 2>&1 | grep -E 'missing|orphan|error' ; mise exec node@22 -- pnpm verify:reference && mise exec node@22 -- pnpm snapshots:check && mise exec node@22 -- pnpm build 2>&1 | tail -3 && mise exec node@22 -- pnpm check:dist`
Expected: no orphan error; the `missing` list has exactly 23 lines (33 English pages − 5 translated − the 5 French ones are not counted: the list is of English pages without a French twin — 23 pages today become the issue's list if the count is 23; the spec's 28 counts before the five ship); build OK; `check:dist` passes.

- [ ] **Step 3: Verify the routes**

Run (from `docs/`): `for p in fr fr/get-started/install fr/get-started/first-automation fr/reference/cli fr/reference/statuses fr/reference/keybindings; do printf '%s: ' "$p"; rg -o -m1 'lang="[a-z]+"' "dist/$p/index.html"; done; rg -c 'fallback-notice' dist/fr/reference/keybindings/index.html; rg -c 'DERNIER|dernier' dist/fr/reference/statuses/index.html`
Expected: every page prints `lang="fr"`; the fallback page `fr/reference/keybindings` contains the `fallback-notice` element (English body, notice); the French statuses page contains the French labels.

- [ ] **Step 4: Commit**

```bash
git add docs/src/content/docs
git commit -m "docs: ship the five French pages, drop the French-only wording of the English pages"
```

---

### Task 17: ADR, superseded ADR, changelog, `README.md`, `AGENTS.md`, both gates

**Files:**
- Create: `docs/src/content/docs/decisions/user-language.md`
- Modify: `docs/src/content/docs/decisions/french-ui.md` (first line), `docs/src/content/docs/changelog.md` (*Unreleased*), `README.md`, `AGENTS.md` (*Language split*)

**Interfaces:**
- Consumes: everything above.
- Produces:
  - `decisions/user-language.md`: frontmatter (`title`, `description`, `sidebar.order` after the existing ADRs), the spec condensed — context (French-only tool, English-only site), decision (table of messages in `internal/i18n/messages`, `T`/`Count`, the four-step language order identical for every command, `i18n.Default()` for package-level error builders, English artifact names with the French ones readable, Starlight `root` + `fr` with five pages and a noticed fallback, a third language = one message file + one page directory), consequences (tests assert English; one French test per package; the French literal scan; 28 pages tracked by issue — its number once Task 18 has it, filled in by a one-line follow-up commit if the issue is created after this task), alternatives (go-i18n behind `T()`, English literals in code) kept as the spec states them.
  - `decisions/french-ui.md`: first line of the body `*Superseded by [Messages in the user's language](user-language.md) on 2026-12-18.*`, the rest untouched.
  - `changelog.md` *Unreleased*: `### Features` — language selection (`preferences.toml`, `AUTOMATION_LANG`, the system language, English by default), every message in French or English, the documentation site in French under `/fr/` (five pages, fallback with a notice), `tui-snapshot -lang`; `### Fixes` — none (omit the heading or write "None"); `### Breaking changes` — run artifacts are `report.md`, `journal.log`, `output.json`; runs recorded with `rapport.md`/`sortie.json` stay readable for one minor version; a Mac in English now gets the English interface (set `lang = "fr"` to keep French).
  - `README.md`: a *Language* section (the preference file, the variable, the fallback order, the one-line TOML example `lang = "fr"`) and the quick start naming `report.md` where it named `rapport.md`.
  - `AGENTS.md` *Language split*: "CLI/TUI messages are in the user's language through `internal/i18n`: a new message goes in `internal/i18n/messages/en.go` and `fr.go` first (never a literal in code — `message_test.go` fails on a French literal outside `messages/`), tests assert English and one test per package asserts French; French pages mirror English pages under `docs/src/content/docs/fr/` (same path, `check-translations.mjs` fails on an orphan); code, comments, commits, `README.md` and the English `docs/` stay in English."

- [ ] **Step 1: Write the ADR, the superseded line, the changelog, the README section, the AGENTS.md paragraph.**

- [ ] **Step 2: Run the orphan wording check**

Run: `rg -n -i 'in french|en français|interface (est )?en français|rapport\.md|sortie\.json' README.md docs/src/content/docs AGENTS.md`
Expected: only the changelog's breaking note, `reference/files.md`'s legacy paragraph, `fr/` pages, the ADR history and the `decisions/french-ui.md` body.

- [ ] **Step 3: Run both gates**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./... && cd docs && mise exec node@22 -- pnpm test && mise exec node@22 -- pnpm verify:reference && mise exec node@22 -- pnpm snapshots:check && mise exec node@22 -- pnpm build && mise exec node@22 -- pnpm check:dist`
Expected: every command exits 0.

- [ ] **Step 4: Commit**

```bash
git add docs/src/content/docs README.md AGENTS.md
git commit -m "docs: ADR on the user's language, changelog, README language section, AGENTS.md language split"
```

---

### Task 18: GitHub issue for the remaining French pages

**Files:** none in the repository (the issue lives on GitHub; the ADR's issue number is amended by a one-line commit `docs: link the translation issue in the ADR`).

**Interfaces:**
- Consumes: the `missing` list `pnpm test` prints (Task 15's guard).
- Produces: issue *i18n: translate the remaining documentation pages to French*, body listing every English page without a French twin by path (one `- docs/src/content/docs/<path>` bullet per page, in the guard's order), the rule (same path under `fr/`, the English page is the source, `pnpm test` fails on an orphan), and the two captures directories note (`captures/fr/` exists for every view already).

- [ ] **Step 1: Collect the list**

Run (from `docs/`): `mise exec node@22 -- pnpm test 2>&1 | grep -E '^- docs/src/content/docs/' | sort > /tmp/fr-pages.txt; wc -l /tmp/fr-pages.txt; gh issue list --search 'translate the remaining documentation pages' --state all`
Expected: the count is 23 (33 English pages − 5 translated − 5 that are the French ones' twins… if the guard counts the 28 the spec names, paste that list instead — the guard's output is the source); the search finds nothing (the issue does not exist yet).

- [ ] **Step 2: Create the issue**

Run: `gh issue create --title "i18n: translate the remaining documentation pages to French" --body-file /tmp/fr-issue.md` with `/tmp/fr-issue.md` written beforehand as: a one-paragraph intro (the five shipped pages, the fallback notice, the rule), the bullets of `/tmp/fr-pages.txt`, and the verification line (`pnpm test` prints no `missing` entry).
Expected: the command prints the issue URL; `gh issue view <number>` shows the title and the bullets.

- [ ] **Step 3: Reference it in the ADR and commit**

Run: `rg -n 'tracked by|issue' docs/src/content/docs/decisions/user-language.md` — then replace the placeholder with `#<number>`; `git add docs/src/content/docs/decisions/user-language.md && git commit -m "docs: link the translation issue in the ADR"`
Expected: one short commit; `git status --short` clean; `git log --oneline main..automation-i18n | wc -l` lists the branch's commits (18 tasks, one or two commits each).
