---
title: Environment variables
description: Environment variables read by automation (AUTOMATIONS_CONFIG_DIR, AUTOMATIONS_STATE_DIR, AUTOMATION_LANG, LANG, LC_ALL, LC_MESSAGES, NO_COLOR, HOME, PATH) and variables exported for agent = "command" (AUTOMATION_PROMPT_FILE, AUTOMATION_SLUG).
sidebar:
  order: 6
---

`automation` reads nine environment variables to locate its directories, choose its language, control color output, and construct a `launchd`-safe `PATH`, and exports two additional variables exclusively to `agent = "command"` runs.

## Variables read by `automation`

| Variable | Read in | Behavior |
|---|---|---|
| `AUTOMATIONS_CONFIG_DIR` | `internal/registry/registry.go` (`DefaultDir`) | Overrides the default registry directory (`~/.config/automations`) when non-empty. Unset or empty falls back to `$HOME/.config/automations`. |
| `AUTOMATIONS_STATE_DIR` | `internal/state/state.go` (`DefaultRoot`) | Overrides the default state root (`~/.local/state/automations`) when non-empty. Unset or empty falls back to `$HOME/.local/state/automations`. |
| `AUTOMATION_LANG` | `internal/cli/lang.go` (`lang`) | Language of every message the binary prints: `fr` or `en`. Second step of the language detection order, after `preferences.toml` and before the locale variables; an unknown value is ignored and falls through silently. Set it in the `launchd` plist or a wrapper script to pin the language of background runs. |
| `LANG` | `internal/cli/lang.go` (`lang`) | First of the locale variables, third step of the detection order: its language prefix decides the language (`fr_FR.UTF-8` gives French, `de_DE.UTF-8` is skipped as unsupported). `C` or `POSIX` is skipped like any unsupported value, so the next step (the macOS `AppleLanguages` preference) decides. |
| `LC_ALL` | `internal/cli/lang.go` (`lang`) | Second of the locale variables; tested only when `LANG` holds no supported language, and the first supported locale wins. |
| `LC_MESSAGES` | `internal/cli/lang.go` (`lang`) | Third of the locale variables; tested only when neither `LANG` nor `LC_ALL` holds a supported language. |
| `NO_COLOR` | `internal/cli/terminal.go` (`colorsOn`) | Checked with `os.LookupEnv("NO_COLOR")`. **Any presence — even an empty value (`NO_COLOR=`) — disables colored glyphs in `automation list`.** When unset, `automation list` colors glyphs only on a TTY (`os.ModeCharDevice`). |
| `HOME` | `internal/agent/agent.go` (`PrepareEnv`), `os.UserHomeDir()` (`registry`, `state`, `cli`, `tui`) | Resolves default registry, state, and plist paths, expands leading `~` in `cwd`, and anchors home-relative `PATH` entries in `PrepareEnv` (falling back to `os.UserHomeDir()` if absent from the passed env slice). |
| `PATH` | `internal/agent/agent.go` (`PrepareEnv`, `Resolve`), `internal/cli/install.go` (`install`) | Read by `automation install` when generating `io.github.joyearnaud.automations.plist` (falling back to a static default list if empty), and augmented by `agent.PrepareEnv` for every agent and `precheck` invocation because `launchd` provides a minimal `PATH`. See below for the exact lookup order. |

### Language detection order

`cli.lang` resolves the language once per process, before any message is printed. Each step falls through on a missing, unsupported or unreadable source, so a bad value never keeps the tool from starting:

1. `preferences.toml` in the registry directory (`lang` key, optional — see [Files on disk](/automations/reference/files/)).
2. `AUTOMATION_LANG` (`fr` or `en`).
3. `LANG`, then `LC_ALL`, then `LC_MESSAGES` — the first supported locale wins.
4. The macOS `AppleLanguages` user default (System Settings → General → Language & Region).
5. English.

### `PATH` augmentation in `agent.PrepareEnv`

`agent.PrepareEnv` builds a new first-position `PATH` by prepending only the **existing directories** from the list below in priority order, followed by the inherited `PATH` entries, deduplicated (leaving all other inherited environment variables unchanged). If `PATH` is absent from the environment, `PrepareEnv` and `Resolve` fall back to `/usr/bin:/bin`.

1. `/opt/homebrew/bin`
2. `/usr/local/bin`
3. `~/.pi/agent/bin`
4. `~/.local/share/mise/shims`
5. `~/.ante/bin`
6. `~/bin`
7. Inherited `PATH` entries (or `/usr/bin:/bin` if unset)

For `pi` and `ante`, `Runner` resolves the executable against this prepared `PATH` via `agent.Resolve`, failing fast with `"<name>" not found or not executable in the PATH` (French `« <name> » introuvable ou non exécutable dans le PATH`). For `agent = "command"` and `precheck`, `sh` is left to `exec.CommandContext`.

## Variables set for `agent = "command"` only

`agent.Build` appends two variables to the prepared environment **only** when `agent = "command"` (`registry.AgentCommand`). Runs with `agent = "pi"`, `agent = "ante"`, or `precheck` commands do not receive them.

| Variable | Value |
|---|---|
| `AUTOMATION_PROMPT_FILE` | Absolute path to `<runDir>/prompt.txt`, containing the automation's `prompt` text written to disk before launch. |
| `AUTOMATION_SLUG` | The automation's slug (the `<slug>.toml` filename stem). |

Example usage inside a `command` automation:

```toml
agent = "command"
command = "my-cli --prompt-file \"$AUTOMATION_PROMPT_FILE\""
```

---

*Source of truth: `internal/registry/registry.go`, `internal/state/state.go`, `internal/cli/lang.go`, `internal/cli/terminal.go`, `internal/cli/install.go`, `internal/agent/agent.go`.*
