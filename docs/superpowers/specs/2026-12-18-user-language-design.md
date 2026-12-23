# Messages in the user's language

## Intent

`automation` speaks one language today, French, in every message it prints or posts, and its
documentation site speaks one language, English. This change makes both bilingual (French and
English) on a base that takes a third language as one file of messages and one directory of
pages, not a rewrite. The user's Mac being in English should no longer mean reading a French
interface, and a French-speaking reader should get the wiki in French. Decided on 2026-12-18;
supersedes [French tool interface, English documentation](../../src/content/docs/decisions/french-ui.md).

## Goals

- The binary prints every user-facing string — TUI labels, footers, inline help, CLI usage and
  table headers, errors, `launchd.log` lines, macOS notification banners — in one language,
  French or English, chosen as *Language selection* says.
- The documentation site serves English at the root (every current URL unchanged) and French
  under `/automations/fr/`, with a language switcher and a fallback to English on a page that is
  not translated yet, carrying a notice.
- Run artifacts use English names (`report.md`, `journal.log`, `output.json`); only `report.md`
  has a readable legacy name (`rapport.md`), and `output.json` — like `sortie.json` — is never
  read back by a command or the interface.
- Adding a language is: one `internal/i18n/messages/<code>.go` file, one entry in
  `i18n.Supported`, and — for the site — the locale in `astro.config.mjs`, a dictionary in
  `src/i18n/landing.ts`, its code in `LANGS` in `scripts/generate-snapshots.mjs`, a
  `src/assets/captures/<code>/` directory and a `src/content/docs/<code>/` directory. A test
  fails while the message file misses a key.

## Non-goals

- Translating the prompt or the report of a run: the user writes those, the agent answers them.
- Translating every documentation page in one go: this change ships the mechanism and five
  French pages (landing, install, first automation, CLI, statuses); of the 34 English pages,
  the 29 without a French twin are the object of a GitHub issue opened at the end of the branch.
- Translating the notes vault (`~/Project/notes`): it stays as it is.
- Localizing TOML keys, environment variables, status and trigger codes, CLI subcommands,
  example files, or the `usage` of `cmd/tui-snapshot`: machine-facing, they stay English.
- A per-automation language: one language per machine, the one the user runs the tool with.
- Right-to-left layout, plural categories beyond one/other, formats per locale beyond French
  and English: the design leaves room (see *Left to the builder*) without building them.

## Anti-goals

- A language switch that depends on the shell only: `launchd` runs `tick` and `execute` with no
  `LANG`, so a shell-only detection would post English banners to a French Mac.
- Two sources for one message: no string duplicated between Go and the site's translations.
- A translated page that silently diverges from its English twin: the fallback notice is the
  contract, not a paraphrase.

## Constraints

- Go 1.27.1, `golang.org/x/text` v0.44.0 already a dependency (`language` is the only new
  import); no new Go module.
- Tests run with no host `pi`, `ante`, `caffeinate`, `pmset`, `ioreg`, `osascript`, `swiftc`,
  `launchctl`: language detection reads a variable or a function a test replaces, never the host.
- Site: Starlight 0.43.2, Astro 7.5.0, Node >= 22.23.4, pnpm 12.29.0; base path `/automations`;
  `check-dist.mjs` must keep passing (no third-party asset, every internal link resolves, both
  theme tokens present).
- Documentation is English at the root and French under `/fr/`; code, comments, commits, plans
  and ADRs stay English (repo `AGENTS.md`).
- `verify-reference.mjs` keeps extracting from Go sources by regex; it reads message tables, not
  `switch` bodies.

## Approaches considered

1. **A table of messages per language in a new `internal/i18n` package** (chosen): a
   `map[string]string` per language in `internal/i18n/messages/`, keys in English
   (`status.completed`), a `T(key, args…)` lookup, zero new dependency, keys checked by tests,
   and a `go/parser` test that forbids French literals outside `messages/`.
2. **`nicksnyder/go-i18n` with embedded TOML files**: CLDR plurals ready for later, but one more
   dependency, untyped keys, and the literal-forbidding test gets harder. Can be adopted later
   behind `T()` without touching callers.
3. **English literals in the code, French as an overlay**: faster to start, but 11 000 lines of
   tests assert exact French messages and would all be rewritten; English would become the only
   source language.

## Design

### Package `internal/i18n`

- `type Language string` with constants `French Language = "fr"`, `English Language = "en"`.
- `var Supported = []Language{English, French}` — the order is the site's language switcher order
  and the fallback order.
- `func Parse(s string) (Language, bool)`: accepts `fr`, `fr_FR`, `fr-FR`, `fr_CA`, `en`, `en_GB`,
  `en_US` (case-insensitive, `_` or `-`, region and script ignored through
  `language.ParseAcceptLanguage`/`language.MatchStrings` or an equivalent on the primary
  subtag); `false` for anything else.
- `func T(lang Language, key string, args ...any) string`: the message of `key` in `lang`, `args`
  passed to `fmt.Sprintf` when any; `key` itself when the language misses it (and English is
  always complete, by test). Plural messages are two keys (`x.one`, `x.other`) chosen by the
  caller with `i18n.Count(lang, n, "x")`.
- `func Count(lang Language, n int, key string) string`: `key+".one"` when `n == 1`,
  `key+".other"` otherwise, formatted with `n` as the only arg.
- `func WeekdayAbbr(lang Language, d time.Weekday) string`: `Sun`…`Sat` (English, three
  letters, no dot) or `dim.`…`sam.` (French).
- `func DateFormat(lang Language) (short, day, clock string)`: English `01/02` (MM/DD), `02`,
  `15:04`; French `02/01` (DD/MM), `02`, `15:04`. Callers format user-facing dates through
  these; the rule covers user-facing formatting only — `RunID`'s `"20060102T150405"` and
  schedule's parse `"15:04"` stay as they are. A date followed by a time in words (`02/01 à
  15:04`) is a message with two `%s`, never a layout.
- `func Delay(lang Language, d time.Duration) string`: the compact duration (`4 d 3 h` /
  `4 j 3 h`, `30 s`, `2 min`, `5 h 5 min`), replacing `runner.Delay`; the only callers are
  the runner, the CLI and the TUI, all carrying a language.
- `internal/i18n/messages/en.go` and `fr.go`: `var Messages = map[string]string{…}`, one entry
  per key, grouped by prefix. The file lists every message the tool prints; a message is added
  there first, then used.
- `internal/i18n/messages/message_test.go`:
  - every key of `fr` is in `en` and vice versa; no empty value;
  - for every `Language` in `Supported` other than the two, the file exists (the test fails on a
    missing `messages/<code>.go` — this is what makes a third language one file);
  - no message value contains a `%` that is not a `fmt` verb;
  - every `T` call site in the repository uses a key that exists in `en`: found by `go/parser`
    over `internal/` and `cmd/`, every `i18n.T(…)` call's first string argument must be a key of
    `en`; the same walk flags any string literal (outside `internal/i18n/messages/`) that
    matches `FrenchLiteral` — a lowercase word of 3+ letters among the 150 most common French
    words (`le`, `la`, `les`, `de`, `du`, `des`, `une`, `est`, `et`, `à`, `pour`, `dans`, `avec`,
    `sur`, `par`, `que`, `qui`, `pas`, `plus`, `ou`, `où`, `ce`, `ces`, `aux`, `cette`, `au`,
    `aux`…) or any word carrying one of `é è ê à ç ô û î ï ù â` — unless it is a test file, a
    comment, a TOML key, a file name, a status or trigger code, an environment variable, a cron
    or schedule keyword, or one of the allow-listed literals in `messages/allow.go`
    (`"caffeinate"`, `"cron"`, `"prompt"`, `"rapport.md"`, `"journal.log"`, `"sortie.json"` —
    the English words and legacy artifact names the literal scan allows). The literal scan runs over the non-test files of
    `internal/` and `cmd/` and treats `internal/tui/demo.go` (the demonstration registry's user
    data: names, folders, prompts) like a test file.

### Language selection

Order, first supported value wins:

1. `lang = "fr"` in `~/.config/automations/preferences.toml` (the registry directory,
   `AUTOMATIONS_CONFIG_DIR` moves it too). The file is optional; a missing file, a missing key,
   an unknown value, or an unreadable or unparsable file falls through to 2 with no error printed — the tool
   never refuses to start over a preference. A `preferences.toml` that `automation list` would
   read as a registry file is excluded by name from the registry (it is not `<slug>.toml`).
2. `AUTOMATION_LANG=fr|en` when set — the one knob a launchd plist or a wrapper script can set.
3. The system language, the same order for every command including `tick` and `execute`:
   - the first of `LANG`/`LC_ALL`/`LC_MESSAGES` that `i18n.Parse` accepts; absent under
     launchd, present in a shell;
   - then the `AppleLanguages` user default, read by
     `cli.systemLanguages = func() []string` (production: `defaults read -g AppleLanguages`,
     which prints `("fr", "en")` or `{ "fr"; "en"; }` depending on the format; the parser
     keeps the quoted items in order); tests replace the variable. The first entry `i18n.Parse`
     accepts wins.
4. English.

`internal/cli` resolves the language once per process: `cli.lang()` (the four steps above,
returning `i18n.English` when `registry.DefaultDir()` fails, so the failure's own message has
a language) is called at the top of `Run` and stored in a package variable `cli.current`, which
`usage()`, `version()`, `install()`, `uninstall()` and the argument errors of `execute` read
before any `prodEnv()`; `prodEnv()` copies it into `env.lang`. `env.runner()` sets
`r.SetLanguage(lang)` on the runner; `openTUI` passes it to
`tui.Run(ctx, st, sd, lang)`. The TUI model and the runner carry it; nothing reads the
environment twice. No line about the language is logged.

- **How packages that produce user-facing errors learn the language.** A process-wide default,
  not signature churn: `i18n.Default() Language` returns `English` until `i18n.SetDefault(lang)`
  is called — `cli.Run` calls it once, right after `cli.lang()`. Package-level functions that
  build errors with no receiver (`registry.Validate`, `registry.Decode`, `registry.ExpandPath`,
  `registry.DefaultDir`, `state.DefaultRoot`, `state.Reconcile`, `agent.Build`, `agent.Resolve`,
  `power` checks, `notify` errors) call `i18n.T(i18n.Default(), …)`. Receivers that already
  carry a language (`Runner`, the TUI model) pass it explicitly, so a test can exercise one
  language while the default is another. `registry.Store` and `state.Dir` gain nothing.
- **Existing tests are rewritten in English.** English is the zero value and the default, so
  every existing assertion of an exact French message becomes its English twin; `go test`
  asserts French only in `internal/i18n` (each key's French message), in one test per package
  that sets `i18n.SetDefault(i18n.French)` (or passes `French` to a receiver) and checks the
  user-facing strings of that package once, and in the TUI snapshot tests, which assert the
  French captures verbatim as today and the English captures verbatim as the new default.

- `registry.Store` gains nothing: `preferences.toml` is read by `cli.lang()` with
  `os.ReadFile(filepath.Join(dir, "preferences.toml"))` and `BurntSushi/toml` into
  `struct{ Lang string \`toml:"lang"\` }`; the registry loader skips the file by name.
- The runner gains `lang Language` (zero value `""` meaning English) and
  `SetLanguage(Language)`.

### Run artifact names

- `runner.reportFile = "report.md"`, `journalFile = "journal.log"`, `agent.stdoutFile =
  "report.md"`, `sortie.json` becomes `"output.json"` for a JSON agent. Writers use these.
- Only the report keeps a legacy name: `state.ReadReport` and, through it, `cli.report`,
  `automation run`, the TUI's report view and `state.Dir.ReadReport` fall back from `report.md`
  to `rapport.md`; the helper `state.readArtifact(runDir, english, french string) ([]byte,
  error)` tries the English name then the French one when one is given, and returns
  `fs.ErrNotExist` only when every name is missing. `journal.log` never changed (`ReadJournal`
  passes no French name). `output.json` is written by `ante` runs and never read back by a
  command or the interface; `sortie.json` has no reader. `rapport.md` stays readable for one
  minor version after this release, then disappears with a changelog line.
- `verify-reference.mjs` `KEY_FILE_PATHS` gains `report.md`, `journal.log`, `output.json` and
  keeps `rapport.md`; `sortie.json` stays listed so `files.md` names it where it says it is
  not read. Its *French label* extraction moves from
  the `StatusLabel` switch body to `messages/fr.go`: `extractStringConstants` is replaced by a
  `readMessageMap(file)` that parses the `Messages` map literal of `messages/<code>.go` into a
  JS object, and the statuses check requires every `status.*` key of `en` to be in `fr` and to
  appear in `reference/statuses.md` (both languages). The usage-text extraction keeps reading
  `usageText` from `cli.go`, which becomes a `const` built from `i18n.T(i18n.English, "cli.usage")`:
  since the regex needs a literal, `cli.go` keeps a `const usageText = ` + backtick block holding
  the English usage, and a test asserts it equals the message `cli.usage` of `en` — the two
  never diverge.

### Site

- `astro.config.mjs`: `defaultLocale: 'root'`, `locales: { root: { label: 'English', lang: 'en'
  }, fr: { label: 'Français', lang: 'fr' } }`. English pages stay where they are.
- `docs/src/content/docs/fr/`: the French pages, same file names as the English ones. Shipped
  now: `index.mdx`, `get-started/install.md`, `get-started/first-automation.mdx`,
  `reference/cli.md`, `reference/statuses.md`. Each links its siblings with `/automations/fr/…`
  links. A French page with no English twin is a build error (Starlight's fallback is the other
  way round); an English page with no French twin gets the fallback and the notice.
- Landing (`index.mdx`): the hard-coded hero text moves to a `landing` dictionary
  (`docs/src/i18n/landing.ts`, `en` and `fr` objects keyed `hero.eyebrow`, `hero.title`,
  `hero.lead`, …), and `Astro.currentLocale` (root → `en`) is read by the component that renders
  it. The `lang-note` paragraph is removed: the interface is now in the reader's language.
  *(Amended 2026-12-18: MDX has no `Astro`, so the landing markup lives in
  `docs/src/components/Landing.astro`; `index.mdx` imports and renders `<Landing />`.)*
- Footer (`Footer.astro`): `Astro.locals.t` with custom keys in `src/content/i18n/{en,fr}.json`
  (`footer.docs`, `footer.changelog`, `footer.github`, `footer.builtFor`); `content.config.ts`
  declares the `i18n` collection with `i18nSchema({ extend: … })` for these keys.
- Sidebar (`astro.config.mjs`): the six hand-written group labels get their French label so
  `/fr/` shows a French navigation; the six French labels are `Prise en main`, `Concepts`,
  `Guides`, `Référence`, `Décisions`, `Journal des modifications`.
  *(Amended 2026-12-18: Starlight 0.43.2 takes the English `label` plus
  `translations: { fr: 'Prise en main' }`, not a per-locale `label` object.)*
- Orphan French page: a `docs/scripts/check-translations.mjs` script (run by `pnpm test` through
  a `node --test` case that calls its exported `checkTranslations(docsDir)`) walks
  `docs/src/content/docs/<locale>/**/*.md{,x}` and fails for any file with no twin at the same
  relative path at the root; it also lists the English pages without a French twin, as information
  in the test's output (29 today).
- TuiFrame (`TuiFrame.astro`): picks the capture by `Astro.currentLocale`: `captures/<name>.html`
  at the root, `captures/fr/<name>.html` under `/fr/`; throws when the localized capture is
  missing (a French page that uses a capture must have it).
- `cmd/tui-snapshot`: `-lang fr|en` flag (default `en`), passed to `tui.Snapshot(view, lang,
  width, height)`; `tui.Run` takes the language too. The demo registry's names and folders stay
  as they are (user data).
- `generate-snapshots.mjs`: `VIEWS × LANGS`, writes `captures/<view>.html` and
  `captures/fr/<view>.html`, `--check` compares both.
- `check-dist.mjs`: no change in rules; `/automations/fr/` pages are ordinary internal links.
- Site's UI strings: Starlight ships French; the footer keys and the sidebar labels above are
  the only additions.
- `docs/README.md`: the two locales, where a French page goes, `pnpm snapshots` for both
  languages.

### Documentation and repo surfaces

- New ADR `docs/src/content/docs/decisions/user-language.md` (this document, condensed);
  `french-ui.md` gets a first line *Superseded by … on 2026-12-18* and stays for history.
- Every English page drops "French" where it described a limitation: `reference/cli.md`'s
  column *French usage text* becomes *Usage text (English)* and a second column
  *French*; `reference/statuses.md`, `reference/keybindings.md` gain a French column;
  `concepts/terminal-ui.mdx` quotes English captures and shows the French labels in parentheses.
- `README.md`: a *Language* section (the preference, the variable, the fallback) and the
  English message names in the quick start.
- `docs/src/content/docs/changelog.md` *Unreleased*: Features (language selection, English
  messages, French site, English artifact names), Fixes (none), and the breaking note on file
  names.
- `reference/environment.md` gains `AUTOMATION_LANG`; `reference/files.md` documents
  `preferences.toml` and the two generations of artifact names.
- GitHub issue at the end of the branch: *i18n: translate the remaining documentation pages to
  French*, listing the 29 pages by path.
- `AGENTS.md` *Language split*: CLI/TUI messages are in the user's language through
  `internal/i18n`; new messages go in `messages/en.go` and `fr.go` first; French pages mirror
  English pages under `docs/src/content/docs/fr/`.

## What is left to the builder

- Key grammar (`status.completed`, `cli.usage`, `form.label.nom`, `form.help.nom`, `tui.footer.*`,
  `notify.*`): grouped by prefix, one naming style throughout.
- The exact French and English wording of each message where the French exists today: keep the
  current French verbatim, translate it faithfully, and keep each label short enough for the
  80-column footer rule (`helpLines`).
- The layout of `preferences.toml` beyond `lang` (comments only).
- The regex and the word list of `FrenchLiteral` in `messages/message_test.go`.
- The status glyph table (`state.Glyph`) stays language-neutral; only labels move.

## Review focus

- `preferences.toml` exists, is empty (zero bytes): no error, falls to the system language.
- `LANG=fr_FR.UTF-8` set, `preferences.toml` absent: French everywhere, including the
  notifications posted by `tick` with `AppleLanguages` returning `(fr, en)`.
- `LANG=de_DE.UTF-8` set (unsupported), `AppleLanguages` returning `(fr, "en-US")`: French — an
  unsupported `LANG` step is skipped, not fatal; `C` or `POSIX` as the only `LANG`: skipped, so
  `AppleLanguages` decides.
- `AUTOMATION_LANG=xx` (unsupported): ignored like an unset variable, no error.
- A registry file named `preferences.toml`: skipped by the registry, never listed as invalid.
- `automation report <slug>` on a run recorded before this change (`rapport.md`): prints it.
- A French page under `/automations/fr/` that uses `<TuiFrame capture="list" />` before
  `captures/fr/list.html` exists: the build fails with the page's path in the error.
