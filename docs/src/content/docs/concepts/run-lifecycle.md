---
title: Life of a run
description: The exact Execute pipeline from dead-PID reconciliation and single-run locking through precheck, agent resolution, timeout kill, report extraction, and finish.
sidebar:
  order: 4
---

Whether triggered by `launchd` (`automation execute <slug> --trigger schedule`), by the CLI (`automation run <slug>`), or from the TUI (`r`), every execution runs through the same `Runner.Execute` pipeline in `internal/runner/runner.go`.

## Detached launch from the minute tick

When `automation tick` decides a scheduled slot is due, it evaluates the slot in this order before spawning:

1. **Grace window expired (`late > grace_minutes + 1 min`):** advances `next_at`, records `status = "missed"`, and posts the missed notification.
2. **Already running (`Dir.HasRunningRun`):** advances `next_at` and logs `<slug>: run already in progress` (French `<slug>: exécution déjà en cours`).
3. **Closed lid on battery (`caffeinate = true`):** lazily queries `power.Checker.LidClosedOnBattery` at most once per tick (`pmset -g ps` + `ioreg`). When `true`, leaves `next_at` untouched (writing no run directory and posting no notification) and logs `<slug>: deferred (lid closed on battery, scheduled HH:MM)` (French `<slug>: reportée (capot fermé sur batterie, planifiée HH:MM)`). Once the lid opens or AC is connected within `grace_minutes`, a later tick catches up; if the lid stays closed past `grace_minutes + 1 min`, step 1 marks the slot `missed`. On probe error, `tick` logs `power check failed (...)` (French `vérification alimentation impossible (...)`) once and fails open without deferring.
4. **Eligible:** advances `next_at` and spawns the detached run.

`systemSpawner` never blocks waiting for the agent; it re-executes the current `automation` binary as:

```text
automation execute <slug> --trigger schedule
```

with stdin connected to `/dev/null`, stdout and stderr appended to `~/.local/state/automations/launchd.log`, and `SysProcAttr{Setsid: true}`. Paired with `AbandonProcessGroup = true` in the `launchd` plist, the spawned run survives after the 1-minute tick process exits.

## Exact `Runner.Execute` sequence

Inside `Execute(ctx, slug, trigger)`, steps execute in this exact order:

1. **Load the automation (`Store.Load`)** — decodes `<slug>.toml`. An unknown slug, unreadable file, or unknown TOML key refuses immediately without creating a run directory.
2. **Reconcile dead PIDs (`Dir.Reconcile`)** — scans existing `runs/*/meta.json` entries whose `status` is `running`. For any entry whose `pid <= 0` or whose process is no longer alive (`kill(pid, 0)` fails with anything other than `EPERM`), `Reconcile` rewrites `meta.json` to `status = "interrupted"`, `error = "interrupted (dead pid)"` (French `interrompue (pid mort)`), and `finished_at = started_at`.
3. **Enforce single-run lock (`Dir.HasRunningRun`)** — if any `running` run for this slug still has a live PID, `Execute` refuses with:
   ```text
   run of "<slug>" already in progress
   ```
   (French `exécution de « <slug> » déjà en cours`.) At most one live run per slug can execute at a time.
4. **Resolve timezone, `cwd`, and trigger** — loads `a.Location()`, expands `a.Cwd` (`~` expanded, must be absolute), and normalizes any trigger other than `"schedule"` to `"manual"`.
5. **Claim the run (`Dir.StartRun`)** — formats `started_at` in the automation's timezone as `YYYYMMDDTHHMMSS`, atomically creates `<slug>/runs/<id>/` with `os.Mkdir` (appending `-2`, `-3`, … on same-second collisions), and writes `meta.json` with `status = "running"` and `pid = os.Getpid()`.
6. **Write `prompt.txt` and empty `report.md`** — saves `a.Prompt` to `prompt.txt` and immediately writes an empty `report.md` so every claimed run has a report file regardless of what fails next.
7. **Ensure working directory (`os.MkdirAll(cwd, 0o755)`)** — creates `cwd` if it does not exist yet, before the precheck runs (since the precheck also runs in `cwd`).
8. **Open `journal.log`** — opens `<runDir>/journal.log` (create + append, `0o644`) for precheck output and agent stderr.
9. **Acquire sleep inhibition (`caffeinate = true`)** — when `a.Caffeinate` is `true` and an `Inhibitor` is configured (both CLI runs and TUI manual runs), spawns `/usr/bin/caffeinate -i -s -w <os.Getpid()>` in its own process group and defers its release until `run()` exits (covering `precheck`, agent execution, and `ante` report extraction, regardless of whether the run completes, skips precheck, fails, times out, or is cancelled). The `-w <pid>` flag ensures macOS drops the assertion automatically even if `automation execute` dies abruptly (`SIGKILL`). If `caffeinate` fails to start, `Runner` writes `warning: cannot run caffeinate (...)` (French `avertissement : caffeinate impossible (...)`) to `journal.log`, logs the warning, and continues running the automation.
10. **Scheduled-only `precheck`** — runs **only** when `trigger == "schedule"` and `a.Precheck != ""`. Manual runs (`automation run`, TUI `r`, `automation execute` without `--trigger schedule`) always skip the precheck.
   - Executes `sh -c <precheck>` in `cwd` with `agent.PrepareEnv(os.Environ())`, sending both stdout and stderr to `journal.log`, bounded by `precheck_timeout_seconds` real seconds (default `60`).
   - Non-zero exit (`precheck: exit code <code>`, French `pré-vérification: code de sortie <code>`), timeout (`precheck: cap of <N> s reached`, French `pré-vérification: plafond de <N> s atteint`), or exec error (`precheck: <err>`, French `pré-vérification: <err>`) ends the run with `status = "skipped_precheck"` and skips agent execution.
11. **Build plan (`agent.Build`) and resolve binary (`agent.Resolve`)**:
    - `pi` → `pi -p --no-session [--model <model>] <prompt>`, stdout → `report.md`.
    - `ante` → `ante -p <prompt> --output-format json [--model <model>]`, stdout → `output.json`.
    - `command` → `sh -c <command>`, stdout → `report.md`, with `AUTOMATION_PROMPT_FILE=<prompt.txt>` and `AUTOMATION_SLUG=<slug>` added to the environment.
    - All agents receive `agent.PrepareEnv(os.Environ())`.
    - For `pi` and `ante` (`plan.Argv[0] != "sh"`), `agent.Resolve` resolves the binary against the plan's prepared `PATH`; if missing or not executable, the run ends as `failed` (`exit_code = -1`, `"<name>" not found or not executable in the PATH`; French `« <name> » introuvable ou non exécutable dans le PATH`).
    - Opens the stdout target file (`report.md` or `output.json`, truncated).
12. **Start notification banner (scheduled runs only)** — if `trigger == "schedule"`, posts the start banner via `context.WithoutCancel(ctx)` **before** the agent timeout starts, so notification latency never consumes `timeout_minutes`.
13. **Execute under `timeout_minutes` with process-group kill** — wraps `ctx` in `context.WithTimeout` for `timeout_minutes` minutes. `systemExecutor.Run` starts the child with `stdin = /dev/null`, `stdout` → report/JSON file, `stderr` → `journal.log`, and `SysProcAttr{Setpgid: true}`. When the timeout expires or the caller cancels (`ctrl+c` / `SIGTERM`), `cmd.Cancel` sends `SIGKILL` to `-cmd.Process.Pid` — killing the entire child process group, not only the top-level shell or agent process.
14. **Extract `ante` report (`agent.ExtractReport`)** — when `plan.StdoutFile != "report.md"` (that is, `ante` wrote `output.json`), reads `output.json`, extracts the last JSON line's `event.AgentMessage` string (falling back to the raw bytes if none can be parsed), and writes the result to `report.md`.
15. **Classify outcome and reject empty reports** — checks the outcome in priority order:
    - Run timeout expired → `status = "timeout"`, `exit_code = -1`, `error = "cap of <N> min reached"` (French `plafond de <N> min atteint`).
    - Caller cancelled (`ctrl+c` / `SIGTERM`) → `status = "interrupted"`, `exit_code = -1`, `error = "cancelled"` (French `annulée`); CLI `run`/`execute` exits `130`.
    - Executor error → `status = "failed"`, `exit_code = -1`.
    - Non-zero child exit code → `status = "failed"`, `exit_code = <code>`, `error = "exit code <code>"` (French `code de sortie <code>`).
    - Exit code `0`, but `report.md` is 0 bytes → `status = "failed"`, `exit_code = 0`, `error = "empty report"` *(French `rapport vide`)*; CLI `run`/`execute` maps this to exit code `1`.
    - Exit code `0` and non-empty `report.md` → `status = "completed"`, `exit_code = 0`.
16. **Finish run (`Dir.FinishRun`)** — records `finished_at` and `duration_seconds` and atomically rewrites `meta.json`.
17. **End notification banner (scheduled runs only)** — if `trigger == "schedule"` and the final status is notifiable (`completed`, `failed`, `timeout`, or `interrupted` — never `skipped_precheck`), reads `report.md` and posts the end banner using `context.WithoutCancel(ctx)`.

---

*Source of truth: `internal/runner/runner.go`, `internal/runner/tick.go`, `internal/power/power.go`, `internal/state/state.go`, `internal/agent/agent.go`.*
