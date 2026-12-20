---
title: Using the pi agent
description: How automation invokes pi headlessly, passes models and prompts, resolves pi under launchd, lists models in TUI help, and reads the verdict line.
sidebar:
  order: 1
---

Setting `agent = "pi"` runs your prompt non-interactively through [`pi`](https://github.com/earendil-works/pi) and saves its final answer as the run's `report.md`.

## Command invoked

`agent.Build` builds the argument vector directly — **without a shell**:

```text
pi -p --no-session [--model <model>] <prompt>
```

- `-p` runs `pi` in non-interactive print mode so it never waits for keyboard input.
- `--no-session` starts a clean, unpersisted session for every run.
- `--model <model>` is included **only when `model` is non-empty**. Leaving `model = ""` omits the flag so `pi` uses its own default model.
- `<prompt>` is passed directly as the last argv element (`exec.CommandContext`), not through `sh -c`. Quotes, dollar signs, backticks, and multi-line paragraphs in `prompt` are delivered verbatim without shell escaping.

What goes where during a run:

- **stdin**: connected to `/dev/null`.
- **stdout**: captured straight into `<runDir>/report.md`.
- **stderr**: appended to `<runDir>/journal.log`.
- **`prompt.txt`**: `Runner` still writes the exact prompt to `<runDir>/prompt.txt` before execution as a permanent record, even though `pi` receives the prompt inline (neither `AUTOMATION_PROMPT_FILE` nor `AUTOMATION_SLUG` is set for `pi`).
- **`command`**: ignored by `pi`; the TUI form dims the `command` (`commande`) field when `agent = "pi"` and clears it on save.

If `pi` exits `0` without writing anything to stdout (a 0-byte `report.md`), `automation` marks the run `failed` with `empty report` (French `rapport vide`) rather than succeeding silently.

## Choosing a model

The `model` field takes the `provider/model` identifier expected by `pi --model` (for example `google/gemini-2.5-flash`) and forwards it unchanged. `registry.Validate` does not verify the model name when saving a file.

In the terminal interface, press `ctrl+h` inside the create or edit form (`n` / `m`) while `agent` is set to `pi`:

- The form help invokes `pi --list-models` with a **5-second timeout** (`modelsTimeout = 5 * time.Second`, `WaitDelay = 1s`).
- Lines formatted as `provider model ...` are parsed into `provider/model` IDs (skipping the `provider model` header and blank lines) and listed grouped by provider under `pi's models on this machine (pi --list-models):` (French `Modèles de pi sur cette machine (pi --list-models) :`).
- A successful listing is **cached for the lifetime of the TUI process** (`cachedOnSuccess`). If `pi --list-models` fails or times out, the help shows `list unavailable: pi --list-models` (French `liste indisponible : pi --list-models`) and retries the next time you open help.

You can also inspect available models directly in your shell with `pi --list-models`.

## Finding `pi` under `launchd`

Before launching `pi`, `Runner` builds a launchd-safe environment with `agent.PrepareEnv` (prepending `/opt/homebrew/bin`, `/usr/local/bin`, `~/.pi/agent/bin`, `~/.local/share/mise/shims`, `~/.ante/bin`, and `~/bin` when they exist) and resolves `pi` against that prepared `PATH` via `agent.Resolve`.

If `pi` is missing or not executable in that `PATH`, the run fails immediately with:

```text
« pi » introuvable ou non exécutable dans le PATH
```

*(English: "`pi` not found or not executable in PATH".)* See [Troubleshooting](/automations/guides/troubleshooting/) if your `pi` binary lives in a non-standard directory.

## Prompt verdict line convention

`state.Verdict` (`internal/state/state.go`) is the **first non-empty trimmed line** of `report.md`: the TUI detail pane (`verdict:`; French `verdict :`), the end-of-run macOS notification, and the color of the run's glyph in the TUI list all take it from there. Asking `pi` to start its reply with one of the three verdict signs gives color-coded status at a glance:

- `🟢` — green (succeeded / all clear)
- `🟡` (or `⚠` / `⚠️`) — yellow (partly done / needs attention)
- `🔴` — red (failed / action required)

See [Reports and state](/automations/concepts/reports-and-state/) for details on verdict rendering and TUI Markdown formatting.

## Example (`examples/inventory.toml`)

```toml
# A prompt for the agent pi, every Monday morning. The report is what pi prints.
name = "Old downloads inventory"
enabled = true
agent = "pi"
model = ""                         # empty: the agent's default model
command = ""
cwd = "~/Downloads"
schedule = "weekly mon 11:00"
timezone = "Europe/Paris"          # an IANA name: put your own zone
grace_minutes = 720                # a missed slot is still run within 12 h
timeout_minutes = 60
precheck = ""
precheck_timeout_seconds = 60

prompt = '''
List the files of this folder older than one year, grouped by type, largest first.
For each group, propose what to archive or delete. Change nothing.
Start your answer with one line: 🟢 done, 🟡 partly done, or 🔴 failed.
'''
```

---

*Source of truth: `internal/agent/agent.go`, `internal/runner/runner.go`, `internal/tui/form.go`, `internal/tui/form_help.go`, `internal/tui/model.go`, `examples/inventory.toml`.*
