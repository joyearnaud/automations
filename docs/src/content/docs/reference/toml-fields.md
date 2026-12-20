---
title: TOML fields
description: Every key in ~/.config/automations/<slug>.toml in Encode order, defaults, validation constraints, schedule syntax, and unknown-key refusal.
sidebar:
  order: 2
---

Each automation is stored in one TOML file at `~/.config/automations/<slug>.toml` (or `$AUTOMATIONS_CONFIG_DIR/<slug>.toml`).

The slug itself (`Automation.Slug`, tagged `toml:"-"`) is derived from the filename stem and is never stored inside the file. It must match `^[a-z0-9]+(-[a-z0-9]+)*$` (lowercase ASCII letters and digits separated by single dashes; invalid stems fail validation with `slug "<slug>" invalid: lowercase letters, digits and dashes only`; French `identifiant « <slug> » invalide: lettres minuscules, chiffres et tirets uniquement`).

## Fields in `Encode` order

`registry.Encode` always writes all 14 keys in the exact order below (every scalar string as a TOML basic string, followed by `prompt` as a TOML multi-line literal string `'''\n...'''`). `Store.Save` validates first and writes atomically via `.<slug>.toml.tmp-<pid>` (`0o644`) + rename.

| # | Key | Type | Default (when omitted) | Constraints & notes |
|---|---|---|---|---|
| 1 | `name` | `string` | *(required)* | Non-empty display name (`the name is required`; French `le nom est obligatoire`). Used by `Slugify` to generate the slug on TUI creation. |
| 2 | `enabled` | `bool` | `true` | Controls whether `automation tick` schedules and launches the automation. Explicit `false` is preserved. |
| 3 | `agent` | `string` | *(required)* | Must be `pi`, `ante`, or `command` (`unknown agent "<v>": choose among pi, ante, command`; French `agent « <v> » inconnu: choisir parmi pi, ante, command`). |
| 4 | `model` | `string` | `""` | Optional model identifier passed via `--model <model>` to `pi` and `ante`. Ignored by `command` (and cleared to `""` when saved from the TUI form with `agent = "command"`). |
| 5 | `command` | `string` | `""` | Shell command passed to `sh -c <command>`. Required if and only if `agent = "command"` (`the command is required for the "command" agent`; French `la commande est obligatoire pour l'agent « command »`). Cleared to `""` by the TUI form for `pi` and `ante`. |
| 6 | `cwd` | `string` | *(required)* | Working directory for both `precheck` and the agent. A leading `~` or `~/` is expanded to the home directory; the resolved path must be absolute (`path "<p>" is relative: an absolute path is required`; French `chemin « <p> » relatif: un chemin absolu est requis`). Created automatically (`0o755`) if missing when a run executes. |
| 7 | `schedule` | `string` | *(required)* | One of the five schedule forms below, evaluated in `timezone`. Must parse and yield a future occurrence (`schedule "<s>": no future occurrence`; French `planification « <s> »: aucune occurrence future`). |
| 8 | `timezone` | `string` | `"Europe/Paris"` | IANA timezone name (such as `"Europe/Paris"`, `"UTC"`, `"America/New_York"`). Explicit `""` selects the system's local timezone (`time.Local`). Unknown names fail with `unknown timezone "<tz>"` (French `fuseau horaire « <tz> » inconnu`). |
| 9 | `grace_minutes` | `int` | `720` | Catch-up window in minutes (`>= 0`; negative fails with `grace_minutes must be zero or positive: <n>`; French `grace_minutes doit être positif ou nul: <n>`). Default is 12 hours. Explicit `0` is preserved (only the slot's own minute plus 1-minute tick tolerance is eligible). |
| 10 | `timeout_minutes` | `int` | `60` | Wall-clock cap for the agent/command in minutes (`>= 1`; `< 1` fails with `timeout_minutes must be at least 1: <n>`; French `timeout_minutes doit être au moins 1: <n>`). Exceeding it kills the child process group with `SIGKILL` and records `timeout`. |
| 11 | `precheck` | `string` | `""` | Optional shell command run via `sh -c <precheck>` in `cwd` on **scheduled runs only** (`trigger = "schedule"`). A non-zero exit or timeout skips the run as `skipped_precheck`. |
| 12 | `precheck_timeout_seconds` | `int` | `60` | Wall-clock cap for `precheck` in real seconds (`>= 1`; `< 1` fails with `precheck_timeout_seconds must be at least 1: <n>`; French `precheck_timeout_seconds doit être au moins 1: <n>`). **TOML-only**: not exposed in the TUI form, and preserved untouched when editing an existing automation in the TUI. |
| 13 | `caffeinate` | `bool` | `true` | Prevents macOS sleep while running via `/usr/bin/caffeinate -i -s -w <pid>` (covering `precheck`, agent execution, and report extraction) and defers due scheduled launches in `automation tick` while a MacBook's lid is closed on battery (within `grace_minutes`). Explicit `false` is preserved and disables both inhibition and closed-lid battery deferral. Exposed in the TUI form (`yes` / `no`, French `oui` / `non`) and detail pane. |
| 14 | `prompt` | `string` | *(required)* | Non-empty prompt text (`the prompt is required`; French `le prompt est obligatoire`). Must not contain three consecutive apostrophes `'''` (`the prompt must not contain three consecutive apostrophes`; French `le prompt ne doit pas contenir trois apostrophes consécutives`) or carriage returns `\r` (`the prompt must not contain a carriage return`; French `le prompt ne doit pas contenir de retour chariot`). |

## Schedule syntax

`schedule.Parse` splits `schedule` on whitespace. Keywords and weekday abbreviations are **case-sensitive**, and `HH:MM` requires strict two-digit 24-hour clock format (`00:00` through `23:59`):

| Form | Meaning | Example |
|---|---|---|
| `hourly` | Top of every hour (`:00`), takes no time argument | `hourly` |
| `daily HH:MM` | Every day at `HH:MM` | `daily 23:00` |
| `weekdays HH:MM` | Monday through Friday at `HH:MM` | `weekdays 09:00` |
| `weekly mon..sun HH:MM` | Once a week on `mon`, `tue`, `wed`, `thu`, `fri`, `sat`, or `sun` at `HH:MM` | `weekly mon 11:00` |
| `cron <5 fields>` | Standard 5-field cron expression (`minute hour dom month dow`) parsed by `robfig/cron/v3` `ParseStandard` | `cron */15 9-18 * * 1-5` |

## Unknown-key refusal and key casing

A key not defined on `Automation` (such as a typo like `timeout_minute = 5` or an extra TOML `[section]`) is never silently ignored. `registry.Decode` inspects `md.Undecoded()` and refuses the file with an error naming the first unknown key:

```text
file "<slug>": unknown key "<key>"
```

(French `fichier « <slug> »: clé inconnue « <key> »`.)

How callers surface that error differs between batch listing and direct loading:

- **`Store.List` wraps** `Decode`'s error with the filename (`file "<slug>.toml": file "<slug>": unknown key "<key>"`; French `fichier « <slug>.toml »: fichier « <slug> »: clé inconnue « <key> »`), skips the broken file so valid automations still list and tick, and joins all broken-file errors.
- **`Store.Load` does not wrap** `Decode`'s error — it returns `file "<slug>": unknown key "<key>"` (French `fichier « <slug> »: clé inconnue « <key> »`) directly.

Known struct keys are decoded **case-insensitively** by `BurntSushi/toml`, so writing a known key in another case (for example `NAME = "X"`) decodes into that field instead of failing as an unknown key. Always write canonical lowercase keys in hand-edited files, however, because absent-key default detection checks the exact lowercase names of the six defaulted keys in the table above.

---

*Source of truth: `internal/registry/registry.go`, `internal/registry/toml.go`, `internal/schedule/schedule.go`.*
