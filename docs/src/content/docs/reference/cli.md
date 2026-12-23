---
title: Command line and exit codes
description: Complete reference for every automation subcommand, output columns, and process exit code.
sidebar:
  order: 1
---

`automation` is a single binary whose subcommands inspect the registry, trigger runs, read reports, toggle schedules, and manage the `launchd` clock. Running it without arguments opens the interactive terminal interface.

## Subcommands

| Invocation | Usage text (English) | French | Behavior |
|---|---|---|---|
| `automation` *(no args)* | `(no argument) opens the text interface` | `(sans argument) ouvre l'interface texte` | Opens the interactive terminal UI (`tui.Run`) over the registry and state tree. Exits `0` on clean exit, `1` if directories cannot be resolved or the TUI fails to open. |
| `list` | `table of the automations` | `tableau des automatisations` | Prints all valid automations sorted by slug as a two-space-separated table whose header and cells follow the active language (`SLUG`, `NAME`, `AGENT`, `SCHEDULE`, `ENABLED`, `NEXT`, `LAST` in English; `SLUG`, `NOM`, `AGENT`, `HORAIRE`, `ACTIVÉE`, `PROCHAINE`, `DERNIER` in French). Colors the last-run glyph on a TTY unless `NO_COLOR` is set. Broken registry files are reported on stderr (`invalid file: <error>` / `fichier invalide: <error>`) and cause exit `1` while valid rows still print. |
| `run <slug>` | `runs now and prints the report` | `lance maintenant et affiche le rapport` | Runs `<slug>` in the foreground with `trigger = "manual"` (skips `precheck`, leaves `next_at` untouched, posts no macOS notification). Writes whatever `report.md` exists to stdout (even after failure; a legacy run's `rapport.md` is read when the English name is absent) and writes any refusal or non-completed run error to stderr. `ctrl+c` (`SIGINT`) or `SIGTERM` interrupts the run and exits `130`. |
| `runs <slug>` | `run history, the most recent first` | `historique des exécutions, la plus récente d'abord` | Lists `<slug>`'s runs newest `started_at` first (ties broken by `id` ascending), one line per run with two-space-separated fields: `id`, `status`, `trigger`, `duration`, `glyph`. Prints nothing and exits `0` when `<slug>` has no runs. |
| `report <slug> [id]` | `prints the report of a run (the latest without id)` | `affiche le rapport d'une exécution (la dernière sans id)` | Prints `<runDir>/report.md` verbatim to stdout for run `id`, or for the latest run when `id` is omitted (a legacy run's `rapport.md` is read when `report.md` is absent). Exits `1` if `<slug>` has no runs (`no run of "<slug>" to display` / `aucune exécution de « <slug> » à afficher`), if `id` does not exist, or if neither `report.md` nor `rapport.md` exists (for example on a `missed` run). |
| `prune <slug> --keep N \| --older-than DAYS` | `deletes the old runs, never the most recent` | `supprime les anciens runs, jamais le plus récent` | Deletes old run directories of `<slug>` (all files of each run): `--keep N` (`N >= 1`) keeps the `N` newest runs, `--older-than DAYS` (`DAYS >= 1`) deletes the runs started more than `DAYS` days ago. Exactly one flag is required; the latest run is never deleted. Prints each deleted run ID on stdout, prints nothing when nothing matches; a missing slug, both flags or an invalid number prints usage and exits `2`; an unreadable state tree or a failed removal exits `1`. Nothing is purged automatically. |
| `enable <slug>` | `enables the automation` | `active l'automatisation` | Loads `<slug>.toml` via `Store.Load`, sets `enabled = true`, saves atomically, and calls `Runner.AfterSave` (which recalculates `next_at` from now so re-enabling triggers neither a missed record nor an immediate catch-up). Prints `<slug> enabled` (`<slug> activée` in French). |
| `disable <slug>` | `disables the automation` | `désactive l'automatisation` | Loads `<slug>.toml` via `Store.Load`, sets `enabled = false`, saves atomically, and leaves `next_at` unchanged. Prints `<slug> disabled` (`<slug> désactivée` in French). |
| `install` | `loads the clock into launchd` | `charge l'horloge dans launchd` | If `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` is missing, generates it (capturing the running binary path, state log path, and shell `PATH`, or a static fallback if empty) and prints `plist generated: <path> — editable by hand` (French `plist généré : <chemin> — ajustable à la main`); leaves an existing plist untouched (exits `1` with `cannot write the plist "<path>" (<detail>)` on write failure, French `écriture du plist « <chemin> » impossible (<détail>)`). Creates the state root (`0o755`), writes `open-automation.command` (runs the installed binary; opened by a click on a banner in the default terminal) and compiles the `AutomationNotifier.app` Swift helper with `swiftc`, signs it ad hoc with `codesign` and registers it with `lsregister` (bundle name **Automation**): prints `notifier installed: <path>` (French `notificateur installé : <path>`), or a `notifier unavailable (...)` warning on stderr (French `notificateur indisponible (...)`) and keeps `osascript` as the notifier when the build fails. Loads the agent via `launchctl bootstrap gui/<uid> <plist>` (falling back to `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` if already loaded). Prints `clock installed` (French `horloge installée`). |
| `uninstall` | `unloads the clock from launchd` | `décharge l'horloge de launchd` | Runs `launchctl bootout gui/<uid>/io.github.joyearnaud.automations`. Prints `clock uninstalled` (French `horloge désinstallée`), or `clock already absent` (French `horloge déjà absente`) when `launchctl` reports `could not find service` — exiting `0` in both cases without deleting registry or state files. |
| `version` | `prints the installed version` | `affiche la version installée` | Prints `automation <version>` to stdout and exits `0`: the tag injected at build time (`v0.1.3` for a release binary, including Homebrew installs), the version `go install` stamped into the binary (`v0.1.3`), the pseudo-version of a build from a checkout (`v0.1.3-0.20261212222225-bc54610dd518`, followed by `+dirty` when the tree had uncommitted changes), or `development (<commit>[ modified])` (French `développement (<commit>[ modifié])`) when Go stamped no version. |
| `notify` | `sends a test notification and says what to check if nothing appears` | `envoie une notification de test et dit quoi vérifier si rien n'apparaît` | Posts one test notification through the production notifier — the `AutomationNotifier.app` helper when installed, `/usr/bin/osascript` otherwise — title `automation`, subtitle `test notification` (French `notification de test`), a message saying the scheduled runs will notify the same way — exactly as a scheduled run posts its banners. Prints `test notification sent` (French `notification de test envoyée`), then what to check when no banner appeared: `osascript` exits `0` whether macOS shows the banner or silences it, so the command cannot know. A notification listed in Notification Center without banner or sound is muted by a Focus mode — allow **Automation** (or **Script Editor** *(Éditeur de script)* under the osascript fallback) in **System Settings → Focus → `<mode>`**; a notification that never reaches Notification Center means that app is not allowed to notify (**Automation** is allowed under **System Settings → Notifications**; for **Script Editor**, which macOS never asks for `osascript` since macOS 15, run `display notification "Bonjour"` once in **Script Editor**, then allow it). It also says what a click opens: the default terminal (the app associated with `.command` files) running `automation` with the helper, **Script Editor**'s file-opening panel under the osascript fallback. Reads neither the registry nor the state tree. |
| `execute <slug> [--trigger schedule\|manual]` | `runs an automation without the interface` | `exécute une automatisation sans interface` | Executes `<slug>` headlessly in the foreground without printing `report.md` to stdout (errors go to stderr). Defaults to `--trigger manual`; `tick` spawns it with `--trigger schedule`. Missing `<slug>` prints usage and exits `2`; an unknown `--trigger` value (`unknown trigger "<v>": choose schedule or manual`; French `déclencheur « <v> » inconnu: choisir schedule ou manual`) or unexpected extra arguments (`unexpected arguments: ...`; French `arguments inattendus: ...`) exits `1`. |
| `tick` | `one pass of the clock (used by launchd)` | `un passage de l'horloge (utilisé par launchd)` | Runs one clock pass (`Runner.Tick`): writes nothing to stdout, logs timestamped lines to stderr (`launchd.log`), saves `tick.state`, reconciles dead PIDs, records overdue slots as `missed`, and spawns due runs detached. Exits `0` even when individual registry files are broken or automations are skipped; exits `1` only if the registry directory itself cannot be read. |
| `help` | `this help` | `cette aide` | Prints the usage summary (in the active language) to stderr and exits `2` (handled by the same path as unknown commands and wrong argument counts). |

## Output columns

### `automation list`

Header line (labels of the active language, separated by two spaces); English first, French second:

```text
SLUG  NAME  AGENT  SCHEDULE  ENABLED  NEXT  LAST
SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER
```

| Column | Content |
|---|---|
| `SLUG` | Registry filename stem (`<slug>`) |
| `NAME` *(French `NOM`)* | Automation `name` |
| `AGENT` | `pi`, `ante`, or `command` |
| `SCHEDULE` *(French `HORAIRE`)* | Canonical schedule string (`hourly`, `daily HH:MM`, `weekdays HH:MM`, `weekly ddd HH:MM`, or `cron <5 fields>`) |
| `ENABLED` *(French `ACTIVÉE`)* | `yes` / `oui` or `no` / `non` |
| `NEXT` *(French `PROCHAINE`)* | `next_at` in the automation's timezone (`Tue 12/08 09:00` / `mar. 08/12 09:00`), or `—` when no state exists yet or `next_at` is zero |
| `LAST` *(French `DERNIER`)* | Latest run's status glyph and start timestamp (`✓ 12/03 09:00` in the automation's timezone), or `∅` when never run. The glyph (including `∅`) is colored with `tui.RunColor` on a terminal (`os.ModeCharDevice`) unless `NO_COLOR` is set (even empty): the status color, or the color of the verdict's sign for a `completed` run whose report opens with `🟢`, `🟡` or `🔴` — as the interface colors the same run's glyph at the end of its row. |

Every row is built before any line is printed so an unreadable state file never leaves a half-printed table.

### `automation runs <slug>`

No header line; each run prints one line with five two-space-separated fields:

| Position | Field | Format |
|---|---|---|
| 1 | `id` | Run directory ID (`YYYYMMDDTHHMMSS`, plus `-2`, `-3`… on same-second collisions) |
| 2 | `status` | Status code (`completed`, `failed`, `timeout`, `interrupted`, `skipped_precheck`, `missed`, `running`), printed as the raw code in every language — never the localized label |
| 3 | `trigger` | `schedule` or `manual`, printed as the raw code in every language |
| 4 | `duration` | Short duration from `i18n.Delay` in the active language (for example `30 s`, `2 min`, `1 h 5 min`, `4 d 3 h` in English; the day unit is `j`, for example `4 j 3 h` in French) |
| 5 | `glyph` | Status mark from `state.Glyph` (`✓`, `✗`, `⏱`, `⚠`, `–`, `⊘`, `…`, `?`) |

## Exit codes

| Exit code | Meaning |
|---|---|
| `0` | Success: clean TUI exit, `list` with no broken registry files, `runs`, `report`, `prune`, `enable`/`disable`, `install`/`uninstall`, `version`, `notify` (the test notification was posted), `tick`, or a `run`/`execute` whose run finished `completed`. |
| `1` | Failure or refusal: unreadable registry or state, broken registry file(s) in `list`, refusal before starting a run (unknown slug, run already in progress), empty report (`rapport vide` in French, even though the agent itself exited `0`), timeout (`exit_code = -1`), missing agent binary, unreadable/missing report in `report`, invalid `--trigger` or unexpected extra arguments on `execute`, plist write failure, `launchctl` refusal, a notification `notify` could not post (`notification failed (<detail>)`; French `notification impossible (<détail>)`). |
| `2` | Usage error: `help`, an unrecognized subcommand, or a wrong number of arguments. Usage text is written to stderr. |
| `130` | Interrupted run: `SIGINT` (`ctrl+c`) or `SIGTERM` received during `run` or `execute` (`StatusInterrupted`). |
| Positive child exit code (`> 0`) | Forwarded verbatim by `run` and `execute` when the underlying agent or command exited with a positive non-zero status code (`exitCode` returns `m.ExitCode`). |

---

*Source of truth: `internal/cli/cli.go`, `internal/cli/lang.go`, `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`, `internal/cli/list.go`, `internal/cli/report.go`, `internal/cli/prune.go`, `internal/cli/install.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `internal/cli/toggle.go`, `internal/cli/terminal.go`.*
