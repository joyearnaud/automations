---
title: Using the ante agent
description: How automation invokes ante with JSON output, extracts the last AgentMessage into rapport.md, handles fallback output, and selects models via ante catalog.
sidebar:
  order: 2
---

Setting `agent = "ante"` runs your prompt headlessly through [`ante`](https://github.com/AntigmaLabs/ante), captures its structured JSON event stream, and extracts the final assistant reply into `rapport.md`.

## Command invoked

`agent.Build` constructs the argv directly without a shell:

```text
ante -p <prompt> --output-format json [--model <model>]
```

- `-p <prompt>` passes the prompt inline in non-interactive mode.
- `--output-format json` tells `ante` to emit its newline-delimited JSON event stream on stdout.
- `--model <model>` is appended **only when `model` is non-empty**. Leaving `model = ""` lets `ante` use its own default model.

During execution:

- **stdin**: connected to `/dev/null`.
- **stdout**: written to `<runDir>/sortie.json` (not `rapport.md`).
- **stderr**: appended to `<runDir>/journal.log`.
- **`prompt.txt`**: saved in `<runDir>/prompt.txt` before launch as a record of the exact prompt sent.
- **`command`**: ignored by `ante`; dimmed and cleared by the TUI form when `agent = "ante"`.

## Report extraction (`sortie.json` → `rapport.md`)

Because `ante` emits a stream of JSON events rather than plain Markdown, `Runner` runs `agent.ExtractReport` after `ante` finishes:

1. Reads `<runDir>/sortie.json` and splits it into lines.
2. Trims each line, skipping blank lines and any line that is not valid JSON.
3. Unmarshals each line's `"event"` object and checks whether it contains an `"AgentMessage"` string field — for example:
   ```json
   {"timestamp":"2026-01-05T08:30:03.000000Z","id":"evt_06","event":{"AgentMessage":"🟢 All checks passed."}}
   ```
4. Keeps the **last** `AgentMessage` in the stream (so earlier intermediate assistant messages are replaced by the final answer) and writes it to `<runDir>/rapport.md`.
5. **Fallback**: if no `AgentMessage` string can be extracted — for instance because `ante` printed plain text or exited before emitting an assistant message — `ExtractReport` returns the raw bytes of `sortie.json` unchanged and writes them to `rapport.md`.

Both files remain in `<runDir>/`: `rapport.md` for normal reading in the TUI and `automation report`, and `sortie.json` when you want to inspect the full event stream (turns, tool calls, token usage).

Empty-report rejection still applies after extraction: if `ante` exits `0` and `rapport.md` is 0 bytes, the run is marked `failed` with `rapport vide` *(empty report)*.

## Choosing a model (`ante catalog`)

Unlike `pi`, the TUI form help (`ctrl+h`) does **not** run a live model query for `ante`. When `agent = "ante"`, the help section under `modèle` displays:

```text
voir le catalogue d'ante (ante catalog)
```

*(English: "see ante's catalogue (`ante catalog`)".)*

Run `ante catalog` in your shell to see the model identifiers available on your machine, then paste the desired identifier into `model` (or leave `model = ""` for `ante`'s default). `registry.Validate` does not check model names at save time.

## Finding `ante` under `launchd`

`agent.PrepareEnv` prepends `/opt/homebrew/bin`, `/usr/local/bin`, `~/.pi/agent/bin`, `~/.local/share/mise/shims`, `~/.ante/bin`, and `~/bin` (when they exist) before the inherited `PATH`, and `agent.Resolve` resolves `ante` against that prepared `PATH`. If `ante` cannot be found or is not executable, the run fails immediately with:

```text
« ante » introuvable ou non exécutable dans le PATH
```

*(English: "`ante` not found or not executable in PATH".)*

## Example

```toml
name = "Weekly dependency check"
enabled = true
agent = "ante"
model = ""                         # empty: ante's default (or pick from `ante catalog`)
command = ""
cwd = "~/projects/app"
schedule = "weekly mon 09:00"
timezone = "Europe/Paris"
grace_minutes = 720
timeout_minutes = 60
precheck = ""
precheck_timeout_seconds = 60

prompt = '''
Review outdated dependencies in this repository without modifying any files.
Start your answer with one line: 🟢 up to date, 🟡 updates available, or 🔴 security issue.
'''
```

As with `pi`, asking `ante` to open its final message with a `🟢` / `🟡` / `🔴` line enables colored verdicts in the TUI detail pane, colors the run's bullet and glyph in the TUI list accordingly, and gives clear end-of-run macOS notifications.

---

*Source of truth: `internal/agent/agent.go`, `internal/runner/runner.go`, `internal/tui/form.go`, `internal/tui/form_help.go`.*
