---
title: The registry
description: One TOML file per automation under ~/.config/automations/, slugs, atomic saves, defaults, and unknown-key refusal.
sidebar:
  order: 1
---

Every automation lives in its own TOML file:

```text
~/.config/automations/<slug>.toml
```

Set `AUTOMATIONS_CONFIG_DIR` to point the registry at another directory. Subdirectories and files that do not end in `.toml` are ignored. A missing `~/.config/automations/` folder behaves as an empty registry rather than an error (other read errors still fail); create it with `mkdir -p ~/.config/automations` when you want to be explicit, or let `Store.Save` create it on the first save.

## Re-read on every tick and reload

There is no resident daemon caching configuration and no reload command:

- `launchd` invokes `automation tick` once a minute, and each tick reads `~/.config/automations/` from disk via `Store.List`.
- The terminal interface reloads the registry every minute (`reloadEvery = 1m`) and after every write action.

Adding, editing, or deleting a `.toml` file takes effect automatically on the next tick or TUI reload.

## Slugs and `Slugify`

The automation's identifier (`Slug`, tagged `toml:"-"`) comes solely from the filename stem (`<slug>.toml`) and is never written inside the file.

`Validate` requires every slug to match:

```text
^[a-z0-9]+(-[a-z0-9]+)*$
```

Lowercase ASCII letters and digits separated by single dashes, never empty. An invalid filename fails validation with:

```text
slug "<slug>" invalid: lowercase letters, digits and dashes only
```

(French `identifiant « <slug> » invalide: lettres minuscules, chiffres et tirets uniquement`.)

When creating an automation in the TUI form, `registry.Slugify(name)` derives the slug from `name`:

1. Lowercases the string and applies Unicode NFKD decomposition.
2. Drops any non-ASCII runes (including combining accent marks left over from NFKD).
3. Keeps ASCII letters and digits (`a-z`, `0-9`) and collapses runs of any other characters into a single `-`.
4. Trims leading and trailing `-`.

For example, `"Sauvegarde de documents"` becomes `sauvegarde-de-documents`. If nothing survives (such as punctuation-only input), `Slugify` returns `""` and creation is refused.

## Fixed layout, defaults, and atomic writes

`Store.Save` validates the automation, encodes it with `Encode`, creates the registry directory (`0o755`) if needed, writes to a sibling temporary file `.{slug}.toml.tmp-{pid}` (`0o644`), and atomically replaces `<slug>.toml` via `os.Rename` (cleaning up the temporary file if rename fails).

`Encode` always writes the 14 keys in a fixed order: `name`, `enabled`, `agent`, `model`, `command`, `cwd`, `schedule`, `timezone`, `grace_minutes`, `timeout_minutes`, `precheck`, `precheck_timeout_seconds`, `caffeinate`, followed by `prompt` as a TOML multi-line literal string (`'''\n...'''`). Because `prompt` is encoded inside `'''...'''`, `Validate` refuses prompts containing three consecutive apostrophes (`'''`) or carriage returns (`\r`).

When `Decode` reads a hand-written file that omits optional keys, it applies these defaults:

| Key | Default when omitted |
|---|---|
| `enabled` | `true` |
| `timezone` | `"Europe/Paris"` |
| `grace_minutes` | `720` |
| `timeout_minutes` | `60` |
| `precheck_timeout_seconds` | `60` |
| `caffeinate` | `true` |

Explicit zero values (such as `enabled = false`, `caffeinate = false`, `timezone = ""`, or `grace_minutes = 0`) are preserved because `Decode` checks which keys were present in the TOML metadata before applying defaults.

## Unknown-key refusal and key casing

A key the registry does not define — such as a misspelt `timeout_minute = 5` or an extra `[section]` table — is never ignored silently. `Decode` checks `md.Undecoded()` and refuses the file with an error naming the first unknown key:

```text
file "<slug>": unknown key "<key>"
```

(French `fichier « <slug> »: clé inconnue « <key> »`.)

How that error is surfaced depends on the caller:

- **`Store.List`** (used by `automation list`, `automation tick`, and the TUI) skips the broken file so all valid automations still list and run, and **wraps** `Decode`'s error with the filename:
  ```text
  file "<slug>.toml": file "<slug>": unknown key "<key>"
  ```
  (French `fichier « <slug>.toml »: fichier « <slug> »: clé inconnue « <key> »`.) `automation list` prints `invalid file: <error>` (French `fichier invalide: <error>`) to stderr and exits `1`; `tick` logs `invalid file: <error>` to `launchd.log`; the TUI displays `⚠ <error>` at the top of the list view.
- **`Store.Load`** (used by single-automation commands: `automation run`, `automation execute`, `automation enable`, `automation disable`, and TUI edits/toggles) returns `Decode`'s error **unwrapped**:
  ```text
  file "<slug>": unknown key "<key>"
  ```
  (French `fichier « <slug> »: clé inconnue « <key> »`.)

On decode, `BurntSushi/toml` matches known struct keys **case-insensitively** — so `NAME = "X"` decodes into `name` rather than triggering an unknown-key error. Still, keep hand-edited keys in canonical lowercase (as `Encode` writes them), because absent-key default detection checks the lowercase key names (`enabled`, `timezone`, `grace_minutes`, `timeout_minutes`, `precheck_timeout_seconds`, `caffeinate`).

## Validation rules

Before saving — and for every file returned by `Store.List` — `Validate` checks:

- `name` and `prompt` are non-empty; `prompt` contains neither `'''` nor `\r`.
- `agent` is one of `pi`, `ante`, or `command`; `command` is non-empty when `agent = "command"`.
- `schedule` parses in `timezone` and has at least one future occurrence (`s.Next(time.Now())` is non-zero).
- `timezone` is either `""` (local time) or a valid IANA timezone name.
- `cwd` expands a leading `~` or `~/` to the home directory and resolves to an absolute path.
- `grace_minutes >= 0`, `timeout_minutes >= 1`, `precheck_timeout_seconds >= 1`.
- `preferences` is a reserved slug: `Validate` refuses it (`slug "preferences" is reserved: preferences.toml holds the language preference`; French `identifiant « preferences » réservé : preferences.toml contient la préférence de langue`) because `preferences.toml` holds the language preference (see [Files on disk](/automations/reference/files/)), not an automation.

---

*Source of truth: `internal/registry/registry.go`, `internal/registry/toml.go`.*
