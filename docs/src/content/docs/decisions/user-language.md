---
title: Messages in the user's language
description: Why the automation binary and the documentation site speak English and French, how the language is chosen, why run artifacts took English names, and how a third language is added.
sidebar:
  order: 10
---

## Context

Until now the `automation` binary spoke French only — TUI labels, inline help, CLI usage and table headers, errors, `launchd.log` lines and macOS notification banners — while its documentation site was English only. A Mac in English showed a French interface, and a French-speaking reader got the wiki in English. Both languages were hard-coded in opposite halves of the product: French string literals in `internal/`, hand-written English pages in `docs/`. [French tool interface, English documentation](/automations/decisions/french-ui/) deferred runtime localization to a later release; this record takes that decision back.

## Decision

### One table of messages per language

`internal/i18n/messages/en.go` and `internal/i18n/messages/fr.go` each hold one `map[string]string` literal (`English`, `French`), registered in `messages.go` under the codes `en` and `fr`. Keys are dot-separated lowerCamelCase English codes grouped by area (`status.completed`, `cli.usage`, `runner.precheckExit`, `tui.key.quit`, `form.help.folder`, `notify.start.subtitle`, `error.registry.unknownKey`); a plural message is two keys, `x.one` and `x.other`, chosen through `i18n.Count`.

`internal/i18n` exposes `T(lang, key, args…)` (a `fmt.Sprintf` when arguments are given; the key itself when the language misses it, while English is complete by test), `Count`, `WeekdayAbbr`, `DateFormat`, `Delay`, `Parse` and `Supported`. `Language` has zero value `""`, which every function treats as English: English is the default, not just the first entry of the fallback order.

Packages that build user-facing errors without a receiver (`registry`, `state`, `agent`, `power`, `notify`) read a process-wide default, `i18n.Default()`, which `cli.Run` sets once with `i18n.SetDefault`; the receivers that carry a language (`Runner` through `SetLanguage`, the TUI model) pass it explicitly, so a test can exercise one language while the default is another.

### Language selection

Resolved once per process at the top of `cli.Run`, so every command sees the same language — `tick` and `execute` included, with no shell variable in sight. First supported value wins:

1. `lang = "fr"` in `~/.config/automations/preferences.toml` (the registry directory, `AUTOMATIONS_CONFIG_DIR` moves it too). The file is optional: a missing file, a missing key, an unknown value or an unreadable or unparsable file falls through to 2 with no error printed — the tool never refuses to start over a preference. The registry loader skips `preferences.toml` by name, so the file is never listed as an invalid automation.
2. `AUTOMATION_LANG=fr|en` — the one knob a `launchd` plist or a wrapper script can set; an unsupported value is ignored like an unset variable.
3. The system language: the first of `LANG`, `LC_ALL` or `LC_MESSAGES` that names a supported language (absent under `launchd`, present in a shell), then the first entry of the macOS `AppleLanguages` user default that `i18n.Parse` accepts, read through `cli.systemLanguages` so tests replace it. An unsupported value is skipped, never fatal — `C` or `POSIX` alone leaves the next step to decide.
4. English.

### Run artifact names

`rapport.md` becomes `report.md`, `sortie.json` becomes `output.json` (`journal.log` is unchanged); writers only produce the English names. Only the report has a legacy name that stays readable: `state.readArtifact` tries `report.md` then `rapport.md`, so `automation report`, `automation run`, the TUI's report view and `state.Dir.ReadReport` still open runs recorded before the rename, for one minor version after this release, then the fallback disappears with a changelog line. `output.json` is written by `ante` runs and never read back by a command or the interface; `sortie.json` is not read.

### Documentation site

Starlight serves English at the root — every current URL unchanged — and French under `/automations/fr/`, with a language switcher (`defaultLocale: 'root'`, `locales: { root, fr }`). The sidebar entries keep their English `label` and carry `translations: { fr: … }`; the footer keys live in `src/content/i18n/{en,fr}.json`; the landing text lives in the `landing` dictionary of `src/i18n/landing.ts`, rendered by `src/components/Landing.astro`, which reads `Astro.currentLocale`. The captures follow the locale (`captures/<name>.html`, `captures/fr/<name>.html`), and `tui-snapshot -lang fr|en` renders either generation.

An English page with no French twin falls back to English with a notice; a French page with no English twin fails the build (`scripts/check-translations.mjs`). Five French pages ship with this change — landing, install, first automation, CLI reference, statuses. The remaining 29 English pages are tracked by issue #7.

### A third language

One `internal/i18n/messages/<code>.go` file with its map literal, one registration in `messages.go`, one entry in `i18n.Supported`, and for the site: the locale in `docs/astro.config.mjs`, a dictionary object in `docs/src/i18n/landing.ts`, its code in `LANGS` in `docs/scripts/generate-snapshots.mjs`, the captures directory `docs/src/assets/captures/<code>/` and the pages directory `docs/src/content/docs/<code>/`. Tests fail while a message file misses a key of English or a declared language lacks its file, so the compiler and the test suite say what is missing.

## Consequences

- **English everywhere by default.** English is the zero value of `Language` and the default; existing tests assert the English messages, one test per package asserts that package's French strings, and `internal/i18n` asserts every key in both languages. `messages/message_test.go` walks the repository with `go/parser` and fails on a French literal outside `internal/i18n/messages/`, on a `T` call site naming a key that English lacks, and on a message value holding a `%` that is not a `printf` verb; test files, `internal/tui/demo.go` (the demonstration registry's user data) and the allow-listed legacy names and machine-facing codes are exempt.
- **No duplicated strings between Go and the site.** `docs/scripts/verify-reference.mjs` reads the message maps of `en.go` and `fr.go` instead of the old `StatusLabel` switch, so the reference pages and the binary quote the same wording.
- **Machine-facing interfaces stay English**: subcommands, flags, TOML keys, environment variables, status and trigger codes, example files and the `usage` of `cmd/tui-snapshot`.
- **Translation debt is visible, not silent.** The French tree holds five pages today; the fallback notice says a reader is reading the English page, and the issue tracks the rest.
- **One language per machine**, not per automation: the language the user runs the tool with. A different language for a single automation is not expressible.

## Alternatives considered

1. **A table of messages per language in a new `internal/i18n` package** (chosen): a `map[string]string` per language, keys in English, a `T(key, args…)` lookup, zero new dependency, keys checked by tests, and a `go/parser` test that forbids French literals outside `messages/`.
2. **`nicksnyder/go-i18n` with embedded TOML files**: CLDR plurals ready for later, but one more dependency, untyped keys, and the literal-forbidding test gets harder. It can be adopted later behind `T()` without touching callers.
3. **English literals in the code, French as an overlay**: faster to start, but the existing tests assert exact French messages and would all be rewritten; English would become the only source language, and every message would sit in code instead of one file per language.

---

*Source of truth: `internal/i18n/`, `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`, `internal/cli/lang.go`, `internal/cli/cli.go`, `internal/state/state.go`, `docs/astro.config.mjs`, `docs/scripts/check-translations.mjs`, `docs/scripts/verify-reference.mjs`.*
