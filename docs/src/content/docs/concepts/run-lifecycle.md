---
title: Life of a run
description: The exact Execute pipeline from dead-PID reconciliation and single-run locking through precheck, agent resolution, timeout kill, report extraction, and finish.
sidebar:
  order: 4
---

Whether triggered by `launchd` (`automation execute <slug> --trigger schedule`), by the CLI (`automation run <slug>`), or from the TUI (`r`), every execution runs through the same `Runner.Execute` pipeline in `internal/runner/runner.go`.

## Detached launch from the minute tick

When `automation tick` decides a scheduled slot is due, it never blocks waiting for the agent. `systemSpawner` re-executes the current `automation` binary as:

```text
automation execute <slug> --trigger schedule
```

with stdin connected to `/dev/null`, stdout and stderr appended to `~/.local/state/automations/launchd.log`, and `SysProcAttr{Setsid: true}`. Paired with `AbandonProcessGroup = true` in the `launchd` plist, the spawned run survives after the 1-minute tick process exits.

## Exact `Runner.Execute` sequence

Inside `Execute(ctx, slug, trigger)`, steps execute in this exact order:

1. **Load the automation (`Store.Load`)** — decodes `<slug>.toml`. An unknown slug, unreadable file, or unknown TOML key refuses immediately without creating a run directory.
2. **Reconcile dead PIDs (`Dir.Reconcile`)** — scans existing `runs/*/meta.json` entries whose `status` is `running`. For any entry whose `pid <= 0` or whose process is no longer alive (`kill(pid, 0)` fails with anything other than `EPERM`), `Reconcile` rewrites `meta.json` to `status = "interrupted"`, `error = "interrompue (pid mort)"` *(interrupted (dead pid))*, and `finished_at = started_at`.
3. **Enforce single-run lock (`Dir.HasRunningRun`)** — if any `running` run for this slug still has a live PID, `Execute` refuses with:
   ```text
   exécution de « <slug> » déjà en cours
   ```
   *(English: "run of `<slug>` already in progress".)* At most one live run per slug can execute at a time.
4. **Resolve timezone, `cwd`, and trigger** — loads `a.Location()`, expands `a.Cwd` (`~` expanded, must be absolute), and normalizes any trigger other than `"schedule"` to `"manual"`.
5. **Claim the run (`Dir.StartRun`)** — formats `started_at` in the automation's timezone as `YYYYMMDDTHHMMSS`, atomically creates `<slug>/runs/<id>/` with `os.Mkdir` (appending `-2`, `-3`, … on same-second collisions), and writes `meta.json` with `status = "running"` and `pid = os.Getpid()`.
6. **Write `prompt.txt` and empty `rapport.md`** — saves `a.Prompt` to `prompt.txt` and immediately writes an empty `rapport.md` so every claimed run has a report file regardless of what fails next.
7. **Ensure working directory (`os.MkdirAll(cwd, 0o755)`)** — creates `cwd` if it does not exist yet, before the precheck runs (since the precheck also runs in `cwd`).
8. **Open `journal.log`** — opens `<runDir>/journal.log` (create + append, `0o644`) for precheck output and agent stderr.
9. **Scheduled-only `precheck`** — runs **only** when `trigger == "schedule"` and `a.Precheck != ""`. Manual runs (`automation run`, TUI `r`, `automation execute` without `--trigger schedule`) always skip the precheck.
   - Executes `sh -c <precheck>` in `cwd` with `agent.PrepareEnv(os.Environ())`, sending both stdout and stderr to `journal.log`, bounded by `precheck_timeout_seconds` real seconds (default `60`).
   - Non-zero exit (`pré-vérification: code de sortie <code>`), timeout (`pré-vérification: plafond de <N> s atteint`), or exec error ends the run with `status = "skipped_precheck"` and skips agent execution.
10. **Build plan (`agent.Build`) and resolve binary (`agent.Resolve`)**:
    - `pi` → `pi -p --no-session [--model <model>] <prompt>`, stdout → `rapport.md`.
    - `ante` → `ante -p <prompt> --output-format json [--model <model>]`, stdout → `sortie.json`.
    - `command` → `sh -c <command>`, stdout → `rapport.md`, with `AUTOMATION_PROMPT_FILE=<prompt.txt>` and `AUTOMATION_SLUG=<slug>` added to the environment.
    - All agents receive `agent.PrepareEnv(os.Environ())`.
    - For `pi` and `ante` (`plan.Argv[0] != "sh"`), `agent.Resolve` resolves the binary against the plan's prepared `PATH`; if missing or not executable, the run ends as `failed` (`exit_code = -1`, `« <name> » introuvable ou non exécutable dans le PATH`).
    - Opens the stdout target file (`rapport.md` or `sortie.json`, truncated).
11. **Start notification banner (scheduled runs only)** — if `trigger == "schedule"`, posts the start banner via `context.WithoutCancel(ctx)` **before** the agent timeout starts, so notification latency never consumes `timeout_minutes`.
12. **Execute under `timeout_minutes` with process-group kill** — wraps `ctx` in `context.WithTimeout` for `timeout_minutes` minutes. `systemExecutor.Run` starts the child with `stdin = /dev/null`, `stdout` → report/JSON file, `stderr` → `journal.log`, and `SysProcAttr{Setpgid: true}`. When the timeout expires or the caller cancels (`ctrl+c` / `SIGTERM`), `cmd.Cancel` sends `SIGKILL` to `-cmd.Process.Pid` — killing the entire child process group, not only the top-level shell or agent process.
13. **Extract `ante` report (`agent.ExtractReport`)** — when `plan.StdoutFile != "rapport.md"` (that is, `ante` wrote `sortie.json`), reads `sortie.json`, extracts the last JSON line's `event.AgentMessage` string (falling back to the raw bytes if none can be parsed), and writes the result to `rapport.md`.
14. **Classify outcome and reject empty reports** — checks the outcome in priority order:
    - Run timeout expired → `status = "timeout"`, `exit_code = -1`, `error = "plafond de <N> min atteint"` *(cap of `<N>` min reached)*.
    - Caller cancelled (`ctrl+c` / `SIGTERM`) → `status = "interrupted"`, `exit_code = -1`, `error = "annulée"` *(cancelled)*; CLI `run`/`execute` exits `130`.
    - Executor error → `status = "failed"`, `exit_code = -1`.
    - Non-zero child exit code → `status = "failed"`, `exit_code = <code>`, `error = "code de sortie <code>"`.
    - Exit code `0`, but `rapport.md` is 0 bytes → `status = "failed"`, `exit_code = 0`, `error = "rapport vide"` *(empty report)*; CLI `run`/`execute` maps this to exit code `1`.
    - Exit code `0` and non-empty `rapport.md` → `status = "completed"`, `exit_code = 0`.
15. **Finish run (`Dir.FinishRun`)** — records `finished_at` and `duration_seconds` and atomically rewrites `meta.json`.
16. **End notification banner (scheduled runs only)** — if `trigger == "schedule"` and the final status is notifiable (`completed`, `failed`, `timeout`, or `interrupted` — never `skipped_precheck`), reads `rapport.md` and posts the end banner using `context.WithoutCancel(ctx)`.

---

*Source of truth: `internal/runner/runner.go`, `internal/state/state.go`, `internal/agent/agent.go`.*
