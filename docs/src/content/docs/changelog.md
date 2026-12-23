---
title: Changelog
description: Release history for automation.
---

## Unreleased

### Features

- The binary prints every message in the user's language, French or English: the language is chosen once per process from `lang = "fr"` in `~/.config/automations/preferences.toml` (optional — a missing file, a missing key, an unknown value or an unreadable or unparsable file falls through with no error), then `AUTOMATION_LANG`, then the system language (`LANG`/`LC_ALL`/`LC_MESSAGES`, then the macOS `AppleLanguages` preference), then English. Every command follows that order, `tick` and `execute` included, so a Mac in English now gets the English interface — TUI labels, inline help, CLI usage and table headers, errors, `launchd.log` lines and macOS notification banners.
- The documentation site serves French under `/automations/fr/` — landing, install, first automation, CLI reference and statuses — with a language switcher beside the English pages at their unchanged URLs; a page not translated yet falls back to English with a notice.
- `tui-snapshot -lang fr|en` renders the interface captures in either language (`en` by default).

### Fixes

- None.

### Breaking changes

- Run artifacts are renamed `rapport.md` → `report.md` and `sortie.json` → `output.json` (`journal.log` is unchanged). Only the report keeps a readable legacy name: for one minor version, `automation report`, `automation run`, the TUI's report view and `state.Dir.ReadReport` fall back to `rapport.md` when `report.md` is absent. `output.json` is written by `ante` runs and never read back by a command or the interface, and the old `sortie.json` name is not read.
- An automation named `preferences` (file `preferences.toml`) is now refused by validation and saving, because that file name holds the language preference — rename it before upgrading.
- A Mac in English now shows the English interface instead of French. Set `lang = "fr"` in `~/.config/automations/preferences.toml` (or `AUTOMATION_LANG=fr`) to keep French.

### Internal

- `pnpm check:translations` runs in `scripts/verify`: a French page with no English page at the same path fails the gate, while English-only pages are counted.

## v0.2.1

### Fixed

- The edit form scrolls with the focused field when its fields, above all a long prompt, are taller than the terminal: the field being edited stays in view, the top fields come back with shift+tab, and tabs in a prompt are expanded to spaces so lines never wrap and shift the screen. The cursor highlights the character under it without drawing it twice.

### Documentation

- The install page gives the Homebrew route in three steps and folds every other explanation (Go install and its `PATH` step, tap trust, what `automation install` does, the notifications check, uninstall, update) into sections closed by default. Long inline code now wraps on phones instead of running off-screen.

### Internal

- `scripts/verify` runs the Go and docs gates and stops at the first failure; a `pre-push` hook in `.githooks/` runs it once enabled per clone. CI validates the release config on every push and pull request (snapshot release, tag stamped into both binaries, formula license) and checks that no documentation page scrolls sideways at 390 px.

## v0.2.0

### Removed

- `automation upgrade`. Homebrew is the update path; a `go install` build updates with `go install github.com/joyearnaud/automations/cmd/automation@latest` followed by `automation install`. `automation version` is unchanged.

## v0.1.9

### Features

- `automation` is installable through Homebrew from the `joyearnaud/homebrew-tap` tap (`brew tap joyearnaud/tap`, then `brew install joyearnaud/tap/automation`): tag releases publish prebuilt `darwin` binaries for `arm64` and `amd64` with checksums, and the release workflow updates the formula. Update a Homebrew install with the usual `brew upgrade`; `automation upgrade` now refuses a Homebrew-managed binary with `automation est installé par Homebrew : lancez « brew upgrade automation »` on stderr and exits `1`, so the formula stays the owner of that file. Release binaries stamp the tag into `automation version`.
- With **Ghostty** as the default `.command` handler, a banner click opens a new Ghostty window running `automation` through Ghostty's scripting dictionary instead of executing the `.command` script, so Ghostty's confirmation prompt does not appear on every click.
- Clicking a notification banner — or its **Show** *(Afficher)* button — now opens the default terminal (the application macOS associates with `.command` files, `Terminal.app` unless changed, for example to Ghostty) running `automation`, the interface where the run's detail is read. `automation install` builds a small Swift notifier app (`AutomationNotifier.app`, bundle name **Automation**) with `swiftc`, signs it ad hoc and registers it with LaunchServices, plus the `open-automation.command` file it opens; banners are attributed to **Automation** instead of Script Editor. `/usr/bin/osascript` remains the fallback notifier when the app is absent or its build fails (for example without Xcode Command Line Tools), and `automation notify` explains the settings of whichever notifier runs.

## v0.1.8

### Features

- New weekly agenda view (`a`): one ISO week derived from the registry, the schedules and the recorded runs — one row per automation, one column per day, each cell bearing the status glyphs of the day's runs and the `·`, `…`, `⊘` and `+` marks of its pending, catch-up, missed and left-out slots, above a summary line of the week — with the actions of the list view and a return to the view it was opened from, the report, the history, the form and the delete confirmation included. A detail panel under the grid lists the selected day's entries: `tab` focuses it, `↑↓` picks an entry and `enter` opens that entry's report.
- New success/failure graph view (`g`): the fourteen days ending today for the selected automation in two stacked-bar charts — execution count by outcome, failures at the bottom and successes on top on a real count axis, and total duration by execution on a real duration axis with one segment per execution — beside a compact list of every automation with its aligned success percentage and counted days, and the selected day's detail panel; navigation and actions are those of the list view.
- Run identifiers are styled in the history view and in the report header: the year dimmed, the month in bold yellow, the day bold, the `T` dimmed and the time in bright blue; the raw text of the ID is unchanged.

### Fixes

- The graph counts every recorded execution — scheduled or manual, matched to a slot or not — plus the missed slots derived from schedules, consistently in the left chart, the stats line, the compact list and the sparkline. Pending slots stay out, and the agenda's summary line stays slot-based.
- The graph's compact list no longer draws the unreadable block sparkline; its percentage and day columns are aligned instead.

## v0.1.7

### Features

- A run that wrote no report now says why in the TUI, in the detail pane and in the full report view: the status glyph and label, the error recorded in `meta.json` (`✗ échec : code de sortie 1`, `⏱ délai dépassé : plafond de 5 min atteint`, …), then the last ten lines of its `journal.log` under `journal :`, led by `…` when earlier lines were dropped — so an agent failure such as `terminated: read ECONNRESET` is read without opening the state directory. This explanation is not shown as a verdict.
- New `automation prune <slug> --keep N | --older-than JOURS`: deletes old run directories with all their files, prints each deleted run ID, and never deletes the latest run. Nothing is purged automatically; the retention section of the reports and state page describes it.

### Fixes

- A run's `duration_seconds` is measured on the monotonic clock reading: the time the Mac spends asleep is not counted, so a run frozen by sleep for hours reports the seconds it actually ran instead of the wall-clock span. Runs recorded before this change keep their wall-clock value.

## v0.1.6

### Fixes

- A list row no longer starts with a bullet (`●` / `○`): a disabled automation is shown dimmed, with no other mark, since the row is the only place that says it does not run. The row ends with the status's own sign (`✓`, `✗`, `⏱`, `⊘`, `∅`, …), one family of signs of one width.
- The glyph of a completed run takes the color of the report's opening sign (`🟢`, `🟡`, `🔴`) instead of the status color: the row glyph, the glyph of `dernière :`, the history glyph and the `DERNIER` glyph of `automation list` all read the same, so a yellow report reads as a yellow run everywhere.

## v0.1.5

### Fixes

- `automation notify` says what a click opens: macOS attributes its banner to **Script Editor**, so clicking the banner — or its **Show** *(Afficher)* button — launches that app on its file-opening panel, where nothing is to be picked. The notifications page, the troubleshooting guide and the `osascript` decision record say so too.

## v0.1.4

### Features

- `automation notify` posts a test macOS notification the way a scheduled run does, then prints what to check when no banner appeared. Two macOS settings silence every banner without a trace in `launchd.log`: a Focus *(Concentration)* mode, which delivers it without banner or sound, and **Script Editor** not allowed to notify — the app macOS attributes `osascript` notifications to, and for which it never asks since macOS 15. The notifications page, the install guide and the troubleshooting guide explain both.

## v0.1.3

### Features

- New `caffeinate` option (default `true`): every run holds `/usr/bin/caffeinate -i -s -w <pid>` until it finishes, so the Mac stays awake on AC power and while a MacBook is open. A scheduled launch is deferred while the lid is closed on battery — where macOS lets no non-root process prevent sleep — so `grace_minutes` runs it at the next wake. The form, the `ctrl+h` help and the detail pane expose it as `caffeinate` (`oui` / `non`).
- `automation version` prints the version the Go toolchain stamped into the binary: `v0.1.3` for a release, the pseudo-version (commit) of a build from a checkout.
- `automation upgrade` installs the latest published release with `go install` and relaunches the clock. It installs nothing when the running build is that release or newer (`automation déjà à jour`, or `mise à jour ignorée`), and warns when the file it replaced is not the binary that runs.

### Fixes

- A warning the runner logs (for example `caffeinate` failing to start) no longer reaches the terminal over the interface's alternate screen; it still goes to `journal.log`.

## v0.1.2

### Features

- `automation install` now generates `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` automatically when absent (capturing the binary path, state log path, and current shell `PATH`, with a static fallback if empty) without overwriting an existing plist, streamlining installation to a single `automation install` command (#2).
- Renamed the `launchd` agent label from the author's personal reverse-DNS name to `io.github.joyearnaud.automations` (and renamed the reference template in `examples/launchd/`).

## v0.1.1

## Fixes

- A missing `~/.config/automations` folder now behaves as an empty registry: `automation list` and the TUI start cleanly on a fresh machine (#1).
- The install guide documents that `go install` places the binary in `$(go env GOPATH)/bin`, which macOS does not put on `PATH` by default (#2).

Thanks to @UrszulaCzerwinska for the first user reports.

## v0.1.0

Initial public release of `automation`, a macOS `launchd` scheduler and terminal interface for recurring agent prompts and shell commands.

- **Single `launchd` clock and TOML registry:** one `launchd` agent runs `automation tick` every minute over `~/.config/automations/*.toml` (`AUTOMATIONS_CONFIG_DIR`), re-read on every tick without reloads. Unknown TOML keys are refused with an error naming the file and key while valid automations keep running.
- **Five schedule forms:** `hourly`, `daily HH:MM`, `weekdays HH:MM`, `weekly <day> HH:MM`, and standard 5-field `cron`, evaluated in each automation's IANA `timezone` (`Europe/Paris` by default, or local time when empty).
- **Post-sleep catch-up grace window:** slots missed while the Mac was asleep or off run once within `grace_minutes` (default 720 min, plus a 1-minute clock-interval tolerance); overdue slots past the window are recorded as `missed` instead of silently dropped.
- **Three agents:** [`pi`](https://github.com/earendil-works/pi) (`pi -p --no-session`), [`ante`](https://github.com/AntigmaLabs/ante) (`ante -p ... --output-format json`, extracting the last `AgentMessage` into `rapport.md` with raw fallback), and `command` (`sh -c` with `AUTOMATION_PROMPT_FILE` and `AUTOMATION_SLUG`), all with launchd-safe `PATH` preparation.
- **Precheck gate:** optional `precheck` shell command on scheduled runs (bounded by `precheck_timeout_seconds`, default 60 s); non-zero exit or timeout records `skipped_precheck` without launching the agent or notifying.
- **Timeout cap and process isolation:** per-run `timeout_minutes` (default 60 min) with process-group cleanup (`Setpgid` + negative-PID `SIGKILL`), detached scheduled runs (`Setsid` + `AbandonProcessGroup`), single-run locking per slug, and dead-PID reconciliation (`interrompue (pid mort)`).
- **Per-run reports and history:** atomic state files and run artifacts under `~/.local/state/automations/` (`AUTOMATIONS_STATE_DIR`) — `meta.json`, `prompt.txt`, `rapport.md`, `journal.log`, and `sortie.json` (`ante`) — with empty-report rejection (`rapport vide`) and CLI subcommands (`list`, `run`, `runs`, `report`, `enable`, `disable`, `install`, `uninstall`, `execute`, `tick`, `help`).
- **Two-pane terminal UI:** responsive side-by-side / stacked layout (`automation` with no arguments) with status colors, light Markdown and table rendering, colored `🟢`/`🟡`/`🔴` verdict line, run history, full-screen reports, create/edit form with `ctrl+h` field help and live `pi --list-models` lookup, minute auto-reload, and `horloge arrêtée ?` clock health banner.
- **macOS notifications via `/usr/bin/osascript`:** banners with sound for scheduled run starts, completions/failures (including the report's verdict line), and missed slots, bounded by a 10-second guard delay; silent for manual runs and precheck skips.

*Note: the tool's runtime interface, errors, and notifications are in French for `v0.1.0`; English documentation translates every label.*
