---
title: French tool interface, English documentation
description: Why the automation binary keeps French UI, error messages, and notifications in v0.1.0 while the public documentation is written in English.
sidebar:
  order: 4
---

*Superseded by [Messages in the user's language](user-language.md) on 2026-12-18.*

## Decision

For **`v0.1.0`**:

- The `automation` binary — its TUI screens, field labels, inline help, CLI table headers, error messages, `launchd.log` lines, and macOS notification banners — **remains in French**.
- The **public documentation** (README and this wiki) is written in **English** and translates every French label, status, and error message it quotes.
- Localizing or translating the tool's runtime messages is explicitly deferred to a **separate future release**.

## Rationale

`automation` was originally written with French user-facing strings across every internal package (`registry`, `state`, `agent`, `runner`, `notify`, `cli`, and `tui`), with unit tests asserting exact French messages and deterministic TUI captures built from the live UI.

Rewriting or internationalizing all runtime strings before `v0.1.0` would have coupled two independent changes:

1. Publishing the existing, tested scheduler and documentation site.
2. Refactoring every user-facing message, status table, inline form help paragraph, notification template, and test suite for runtime localization.

Keeping `v0.1.0` focused on the verified codebase avoids regressions while making the language contract explicit on the landing page, in the README, and on every page that quotes tool output.

## What is language-neutral vs. French in `v0.1.0`

| Area | Language in `v0.1.0` | Examples |
|---|---|---|
| CLI subcommands and flags | English | `list`, `run`, `runs`, `report`, `enable`, `disable`, `install`, `uninstall`, `execute --trigger schedule\|manual`, `tick`, `help` |
| TOML keys and schedule keywords | English | `name`, `enabled`, `agent`, `model`, `command`, `cwd`, `schedule`, `timezone`, `grace_minutes`, `timeout_minutes`, `precheck`, `precheck_timeout_seconds`, `caffeinate`, `prompt`; `hourly`, `daily`, `weekdays`, `weekly mon..sun`, `cron` |
| Environment variables | English | `AUTOMATIONS_CONFIG_DIR`, `AUTOMATIONS_STATE_DIR`, `AUTOMATION_PROMPT_FILE`, `AUTOMATION_SLUG` |
| `meta.json` keys, status codes, and triggers | English | `completed`, `failed`, `timeout`, `interrupted`, `skipped_precheck`, `missed`, `running`; `schedule`, `manual` |
| Run artifact filenames | French / mixed | `rapport.md`, `journal.log`, `sortie.json`, `prompt.txt`, `meta.json` |
| TUI labels, CLI headers, errors, logs, and notifications | French | `réussie`, `échec`, `délai dépassé`, `horloge arrêtée ?`, `rapport vide`, `fichier invalide: ... clé inconnue` |

Because every machine-facing interface (CLI commands, TOML schema, JSON status codes, exit codes, and environment variables) is already English, scripts and automation files stay portable regardless of future UI localization.

---

*Source of truth: `README.md`, `internal/cli/cli.go`, `internal/registry/toml.go`, `internal/state/state.go`, `internal/tui/tui.go`, `internal/runner/notify.go`.*
