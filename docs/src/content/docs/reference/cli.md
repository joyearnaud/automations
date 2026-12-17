---
title: Command line and exit codes
description: Complete reference for every automation subcommand, output columns, and process exit code.
sidebar:
  order: 1
---

`automation` is a single binary whose subcommands inspect the registry, trigger runs, read reports, toggle schedules, and manage the `launchd` clock. Running it without arguments opens the interactive terminal interface.

## Subcommands

| Invocation | French usage text | Behavior |
|---|---|---|
| `automation` *(no args)* | `(sans argument) — ouvre l'interface texte` | Opens the interactive terminal UI (`tui.Run`) over the registry and state tree. Exits `0` on clean exit, `1` if directories cannot be resolved or the TUI fails to open. |
| `list` | `tableau des automatisations` | Prints all valid automations sorted by slug as a two-space-separated table (`SLUG`, `NOM`, `AGENT`, `HORAIRE`, `ACTIVÉE`, `PROCHAINE`, `DERNIER`). Colors the `DERNIER` glyph on a TTY unless `NO_COLOR` is set. Broken registry files are reported on stderr (`fichier invalide: <error>`) and cause exit `1` while valid rows still print. |
| `run <slug>` | `lance maintenant et affiche le rapport` | Runs `<slug>` in the foreground with `trigger = "manual"` (skips `precheck`, leaves `next_at` untouched, posts no macOS notification). Writes whatever `rapport.md` exists to stdout (even after failure) and writes any refusal or non-completed run error to stderr. `ctrl+c` (`SIGINT`) or `SIGTERM` interrupts the run and exits `130`. |
| `runs <slug>` | `historique des exécutions, la plus récente d'abord` | Lists `<slug>`'s runs newest `started_at` first (ties broken by `id` ascending), one line per run with two-space-separated fields: `id`, `status`, `trigger`, `duration`, `glyph`. Prints nothing and exits `0` when `<slug>` has no runs. |
| `report <slug> [id]` | `affiche le rapport d'une exécution (la dernière sans id)` | Prints `<runDir>/rapport.md` verbatim to stdout for run `id`, or for the latest run when `id` is omitted. Exits `1` if `<slug>` has no runs (`aucune exécution de « <slug> » à afficher`), if `id` does not exist, or if `rapport.md` is missing (for example on a `missed` run). |
| `prune <slug> --keep N \| --older-than JOURS` | `supprime les anciens runs, jamais le plus récent` | Deletes old run directories of `<slug>` (all files of each run): `--keep N` (`N >= 1`) keeps the `N` newest runs, `--older-than JOURS` (`JOURS >= 1`) deletes the runs started more than `JOURS` days ago. Exactly one flag is required; the latest run is never deleted. Prints each deleted run ID on stdout, prints nothing when nothing matches; a missing slug, both flags or an invalid number prints usage and exits `2`; an unreadable state tree or a failed removal exits `1`. Nothing is purged automatically. |
| `enable <slug>` | `active l'automatisation` | Loads `<slug>.toml` via `Store.Load`, sets `enabled = true`, saves atomically, and calls `Runner.AfterSave` (which recalculates `next_at` from now so re-enabling triggers neither a missed record nor an immediate catch-up). Prints `<slug> activée`. |
| `disable <slug>` | `désactive l'automatisation` | Loads `<slug>.toml` via `Store.Load`, sets `enabled = false`, saves atomically, and leaves `next_at` unchanged. Prints `<slug> désactivée`. |
| `install` | `charge l'horloge dans launchd` | If `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` is missing, generates it (capturing the running binary path, state log path, and shell `PATH`, or a static fallback if empty) and prints `plist généré : <chemin> — ajustable à la main` *(plist generated — editable by hand)*; leaves an existing plist untouched (exits `1` with `écriture du plist « ... » impossible` on write failure). Creates the state root (`0o755`), writes `open-automation.command` (runs the installed binary; opened by a click on a banner in the default terminal) and compiles the `AutomationNotifier.app` Swift helper with `swiftc`, signs it ad hoc with `codesign` and registers it with `lsregister` (bundle name **Automation**): prints `notificateur installé : <path>`, or a `notificateur indisponible (...)` warning on stderr and keeps `osascript` as the notifier when the build fails. Loads the agent via `launchctl bootstrap gui/<uid> <plist>` (falling back to `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` if already loaded). Prints `horloge installée` *(clock installed)*. |
| `uninstall` | `décharge l'horloge de launchd` | Runs `launchctl bootout gui/<uid>/io.github.joyearnaud.automations`. Prints `horloge désinstallée` *(clock uninstalled)*, or `horloge déjà absente` *(clock already absent)* when `launchctl` reports `could not find service` — exiting `0` in both cases without deleting registry or state files. |
| `upgrade` | `met à jour le binaire (dernière version publiée) et relance l'horloge` | Installs the latest published release over the running binary and relaunches the clock. On a binary Homebrew manages (its resolved path is in a `Cellar/automation/` folder) it refuses before querying `go`, printing `automation est installé par Homebrew : lancez « brew upgrade automation »` *(installed by Homebrew: run brew upgrade automation)* on stderr and exiting `1`. Asks the `go` tool which version `@latest` resolves to (`go list -m -json github.com/joyearnaud/automations@latest`). Prints `automation déjà à jour (<version>)` *(already up to date)* and exits `0` without installing when the running build is that version (build metadata such as `+dirty` does not count), or `automation <version> est plus récente que la dernière version publiée (<latest>) : mise à jour ignorée` *(newer than the latest published version: update ignored)* when the running build is newer — a build from a checkout after the last tag is never replaced by an older release. Otherwise runs `go install github.com/joyearnaud/automations/cmd/automation@<latest>`, at the version it just read, prints `automation mise à jour : <old> → <new>` *(updated)*, warns on stderr with `attention : « <path> » n'est pas le binaire remplacé (« <path> ») : vérifie le PATH et ProgramArguments[0] du plist` *(warning: not the replaced binary — check `PATH` and the plist's `ProgramArguments[0]`)* when the running binary is not the file `go install` wrote, then runs `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations`: `horloge relancée` *(clock relaunched)*, or `horloge non chargée : rien à relancer` *(clock not loaded: nothing to relaunch)* when `launchctl` reports `could not find service`, leaving it unloaded. Exits `1` with `go introuvable dans le PATH (...)` *(go not found on `PATH`)*, `dernière version introuvable (...)` *(latest version not found)*, `mise à jour impossible (...)` *(update impossible)*, or `relance de l'horloge refusée par launchctl (...)` *(relaunch refused by launchctl)*. Needs the `go` tool and network access; never writes the plist. |
| `version` | `affiche la version installée` | Prints `automation <version>` to stdout and exits `0`: the tag injected at build time (`v0.1.3` for a release binary, including Homebrew installs), the version `go install` stamped into the binary (`v0.1.3`), the pseudo-version of a build from a checkout (`v0.1.3-0.20261212222225-bc54610dd518`, followed by `+dirty` when the tree had uncommitted changes), or `développement (<commit>[ modifié])` *(development)* when Go stamped no version. |
| `notify` | `envoie une notification de test et dit quoi vérifier si rien n'apparaît` | Posts one test notification through the production notifier — the `AutomationNotifier.app` helper when installed, `/usr/bin/osascript` otherwise — title `automation`, subtitle `notification de test`, a message saying the scheduled runs will notify the same way — exactly as a scheduled run posts its banners. Prints `notification de test envoyée` *(test notification sent)*, then what to check when no banner appeared: `osascript` exits `0` whether macOS shows the banner or silences it, so the command cannot know. A notification listed in Notification Center without banner or sound is muted by a Focus mode — allow **Automation** (or **Script Editor** *(Éditeur de script)* under the osascript fallback) in **System Settings → Focus → `<mode>`**; a notification that never reaches Notification Center means that app is not allowed to notify (**Automation** is allowed under **System Settings → Notifications**; for **Script Editor**, which macOS never asks for `osascript` since macOS 15, run `display notification "Bonjour"` once in **Script Editor**, then allow it). It also says what a click opens: the default terminal (the app associated with `.command` files) running `automation` with the helper, **Script Editor**'s file-opening panel under the osascript fallback. Reads neither the registry nor the state tree. |
| `execute <slug> [--trigger schedule\|manual]` | `exécute une automatisation sans interface` | Executes `<slug>` headlessly in the foreground without printing `rapport.md` to stdout (errors go to stderr). Defaults to `--trigger manual`; `tick` spawns it with `--trigger schedule`. Missing `<slug>` prints usage and exits `2`; an unknown `--trigger` value (`déclencheur « <v> » inconnu: choisir schedule ou manual`) or unexpected extra arguments (`arguments inattendus: ...`) exits `1`. |
| `tick` | `un passage de l'horloge (utilisé par launchd)` | Runs one clock pass (`Runner.Tick`): writes nothing to stdout, logs timestamped lines to stderr (`launchd.log`), saves `tick.state`, reconciles dead PIDs, records overdue slots as `missed`, and spawns due runs detached. Exits `0` even when individual registry files are broken or automations are skipped; exits `1` only if the registry directory itself cannot be read. |
| `help` | `cette aide` | Prints the French usage summary to stderr and exits `2` (handled by the same path as unknown commands and wrong argument counts). |

## Output columns

### `automation list`

Header line (French labels verbatim, separated by two spaces):

```text
SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER
```

| Column | Translation | Content |
|---|---|---|
| `SLUG` | Slug | Registry filename stem (`<slug>`) |
| `NOM` | Name | Automation `name` |
| `AGENT` | Agent | `pi`, `ante`, or `command` |
| `HORAIRE` | Schedule | Canonical schedule string (`hourly`, `daily HH:MM`, `weekdays HH:MM`, `weekly ddd HH:MM`, or `cron <5 fields>`) |
| `ACTIVÉE` | Enabled | `oui` *(yes)* or `non` *(no)* |
| `PROCHAINE` | Next | `next_at` in the automation's timezone (`mar. 08/12 09:00`), or `—` when no state exists yet or `next_at` is zero |
| `DERNIER` | Latest | Latest run's status glyph and start timestamp (`✓ 03/12 09:00` in the automation's timezone), or `∅` when never run. The glyph (including `∅`) is colored with `tui.RunColor` on a terminal (`os.ModeCharDevice`) unless `NO_COLOR` is set (even empty): the status color, or the color of the verdict's sign for a `completed` run whose report opens with `🟢`, `🟡` or `🔴` — as the interface colors the same run's glyph at the end of its row. |

Every row is built before any line is printed so an unreadable state file never leaves a half-printed table.

### `automation runs <slug>`

No header line; each run prints one line with five two-space-separated fields:

| Position | Field | Format |
|---|---|---|
| 1 | `id` | Run directory ID (`YYYYMMDDTHHMMSS`, plus `-2`, `-3`… on same-second collisions) |
| 2 | `status` | Status code (`completed`, `failed`, `timeout`, `interrupted`, `skipped_precheck`, `missed`, `running`) |
| 3 | `trigger` | `schedule` or `manual` |
| 4 | `duration` | Short French duration from `runner.Delay` (for example `30 s`, `2 min`, `1 h 5 min`, `4 j 3 h`) |
| 5 | `glyph` | Status mark from `state.Glyph` (`✓`, `✗`, `⏱`, `⚠`, `–`, `⊘`, `…`, `?`) |

## Exit codes

| Exit code | Meaning |
|---|---|
| `0` | Success: clean TUI exit, `list` with no broken registry files, `runs`, `report`, `prune`, `enable`/`disable`, `install`/`uninstall`, `version`, `upgrade` (installed, already up to date, or ignored because the running build is newer), `notify` (the test notification was posted), `tick`, or a `run`/`execute` whose run finished `completed`. |
| `1` | Failure or refusal: unreadable registry or state, broken registry file(s) in `list`, refusal before starting a run (unknown slug, run already in progress), empty report (`rapport vide`, even though the agent itself exited `0`), timeout (`exit_code = -1`), missing agent binary, unreadable/missing report in `report`, invalid `--trigger` or unexpected extra arguments on `execute`, plist write failure, `launchctl` refusal, a notification `notify` could not post (`notification impossible (...)`), or `upgrade` refusing a Homebrew-managed binary, finding no `go` tool, failing to read the latest version, seeing `go install` fail, or getting the relaunch refused. |
| `2` | Usage error: `help`, an unrecognized subcommand, or a wrong number of arguments. Usage text is written to stderr. |
| `130` | Interrupted run: `SIGINT` (`ctrl+c`) or `SIGTERM` received during `run` or `execute` (`StatusInterrupted`). |
| Positive child exit code (`> 0`) | Forwarded verbatim by `run` and `execute` when the underlying agent or command exited with a positive non-zero status code (`exitCode` returns `m.ExitCode`). |

---

*Source of truth: `internal/cli/cli.go`, `internal/cli/list.go`, `internal/cli/report.go`, `internal/cli/prune.go`, `internal/cli/install.go`, `internal/cli/upgrade.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `internal/cli/toggle.go`, `internal/cli/terminal.go`.*
