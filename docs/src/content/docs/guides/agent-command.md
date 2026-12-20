---
title: Using the command agent
description: Running arbitrary shell commands with sh -c, AUTOMATION_PROMPT_FILE and AUTOMATION_SLUG, stdout/stderr capture, empty-report failure, and model handling.
sidebar:
  order: 3
---

Setting `agent = "command"` runs any shell command or script on your schedule without needing `pi` or `ante`. It works both for plain maintenance commands (backups, disk checks, health probes) and as an adapter to invoke any other CLI or agent binary.

## Command invoked and environment

`agent.Build` runs your `command` string through `sh`:

```text
sh -c <command>
```

- **Working directory**: `cwd` (with leading `~` expanded; created automatically via `os.MkdirAll(cwd, 0o755)` if it does not exist yet).
- **stdin**: connected to `/dev/null`.
- **Environment**: starts from `agent.PrepareEnv(os.Environ())` (which prepends existing standard tool directories for `launchd`) and adds two variables specific to `command`:
  - `AUTOMATION_PROMPT_FILE` — absolute path to `<runDir>/prompt.txt`, containing the automation's `prompt` text written before launch.
  - `AUTOMATION_SLUG` — the automation's slug (the `<slug>.toml` filename stem).
- **Shell lookup**: unlike `pi` and `ante`, `Runner` does not run `agent.Resolve` on `sh` (`plan.Argv[0] != "sh"`), leaving `exec.CommandContext` to locate `sh` directly.
- **Process-group cleanup**: the shell starts in its own process group (`Setpgid: true`). If `timeout_minutes` expires or the run is cancelled (`ctrl+c`), `SIGKILL` is sent to `-pid`, terminating the shell and every child process in its pipeline.

## Output streams and failure rules

| Stream / condition | Destination or outcome |
|---|---|
| Standard output (`stdout`) | Written to `<runDir>/report.md` |
| Standard error (`stderr`) | Appended to `<runDir>/journal.log` |
| Non-zero exit code (`code != 0`) | `status = "failed"`, `exit_code = <code>`, `error = "exit code <code>"` (French `code de sortie <code>`) |
| Exit code `0`, `report.md` is 0 bytes | `status = "failed"`, `exit_code = 0`, `error = "empty report"` *(French `rapport vide`; CLI `run`/`execute` exits `1`)* |
| Exit code `0`, `report.md` is non-empty | `status = "completed"`, `exit_code = 0` |

**Watch out for quiet commands:** `automation` never treats an empty report as a success. Commands that print nothing on success (such as `rsync -a` without `-v`/`--stats` when zero files changed, or scripts that write only to stderr) will fail with `empty report` (French `rapport vide`). If a command can succeed quietly, print a status line to stdout — for example:

```toml
command = "rsync -ai --delete ~/Documents/ /Volumes/Backup/Documents/ && echo '🟢 Backup complete'"
```

Printing a `🟢` / `🟡` / `🔴` first line on stdout also feeds the TUI verdict color, the color of the run's glyph in the TUI list, and the end-of-run macOS notification banner.

## Fields specific to `command`

- **`command`** — required when `agent = "command"`. Leaving it empty fails validation with `the command is required for the "command" agent` (French `la commande est obligatoire pour l'agent « command »`).
- **`model`** — ignored by `agent.Build` for `command`. In the TUI form, the `model` (`modèle`) field is dimmed and skipped when `agent = "command"`, and saving clears `model = ""` (`form.value`).
- **`prompt`** — still required by `registry.Validate` (`the prompt is required`; French `le prompt est obligatoire`). You can use it either as a human description of what the command does (as in `examples/status.toml` and `examples/backup.toml`) or as the actual prompt text read by a custom wrapper via `"$AUTOMATION_PROMPT_FILE"`.

### Wrapping another CLI with `AUTOMATION_PROMPT_FILE`

Because `prompt.txt` is written to disk before the command starts, any script or third-party CLI can consume the prompt cleanly without shell-quoting hazards:

```toml
agent = "command"
command = "my-cli --prompt-file \"$AUTOMATION_PROMPT_FILE\""
```

## Examples

### Weekday status report (`examples/status.toml`)

```toml
# A shell command every weekday morning. Its standard output is the report.
name = "Morning status report"
enabled = true
agent = "command"
model = ""
command = "uptime; df -h / | tail -1"
cwd = "~"
schedule = "weekdays 09:00"
timezone = "Europe/Paris"           # an IANA name: put your own zone
grace_minutes = 720                # a missed slot is still run within 12 h
timeout_minutes = 60
precheck = ""
precheck_timeout_seconds = 60

prompt = '''
Runs `uptime` and `df -h /`: the report is their output, kept as is.
'''
```

### Nightly backup with a precheck (`examples/backup.toml`)

```toml
# A shell command every night, skipped while the backup drive is not plugged in.
name = "Nightly backup"
enabled = true
agent = "command"
model = ""
command = "rsync -a --delete ~/Documents/ /Volumes/Backup/Documents/"
cwd = "~"
schedule = "daily 23:00"
timezone = "Europe/Paris"          # an IANA name: put your own zone
grace_minutes = 720                # a missed slot is still run within 12 h
timeout_minutes = 60
precheck = "test -d /Volumes/Backup"   # a non-zero exit skips the run
precheck_timeout_seconds = 60

prompt = '''
Copies Documents to the backup drive with rsync. The report lists the
transferred files.
'''
```

---

*Source of truth: `internal/agent/agent.go`, `internal/runner/runner.go`, `internal/registry/registry.go`, `internal/tui/form.go`, `internal/tui/form_help.go`, `examples/status.toml`, `examples/backup.toml`.*
