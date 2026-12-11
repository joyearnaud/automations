---
title: Detached runs and process groups
description: Why tick spawns runs with Setsid and AbandonProcessGroup while Execute isolates every child with Setpgid and negative-PID SIGKILL.
sidebar:
  order: 3
---

## Decision

Separate **scheduled-run survival** from **child-tree cleanup** with two complementary POSIX process-isolation mechanisms:

1. **Tick → Run (`Setsid` + `AbandonProcessGroup`):** `automation tick` spawns `automation execute <slug> --trigger schedule` in a new session (`SysProcAttr{Setsid: true}`), releases the process (`cmd.Process.Release()`), and pairs that with `<key>AbandonProcessGroup</key><true/>` in the `launchd` plist.
2. **Run → Child (`Setpgid` + negative-PID `SIGKILL`):** inside `automation execute`, `systemExecutor.Run` launches every precheck and agent process in its own process group (`SysProcAttr{Setpgid: true}`) and cancels it with `syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)`.

## The two opposing failure modes

A background scheduler running under `launchd` faces two opposite hazards:

- **Killing too early (at tick exit):** `automation tick` runs every 60 seconds and must exit immediately rather than blocking on a 30-minute agent run. By default, when a `launchd` job exits, `launchd` terminates every process left in the job's process group. Without `Setsid` in the spawner and `AbandonProcessGroup` in the plist, `launchd` would kill every scheduled run milliseconds after `tick` launched it.
- **Killing too little (at timeout or `ctrl+c`):** an automation often invokes a shell (`sh -c ...`) or an agent binary that spawns child tools and pipelines. Sending `SIGKILL` only to the direct child PID can leave grandchildren running in the background — holding stdout/stderr pipes open or continuing to consume CPU and disk long after `timeout_minutes` expired or the user pressed `ctrl+c`.

## How the two layers fit together

```text
launchd (AbandonProcessGroup = true)
  └── automation tick                              (exits immediately after spawning)
        └── [Setsid] automation execute <slug>     (outlives tick; owns meta.json PID)
              └── [Setpgid] precheck / agent       (entire group killed with SIGKILL to -pid
                    └── child tools / pipelines     on timeout_minutes or ctrl+c)
```

- Because `automation execute` runs in its own session and `launchd` abandons the process group, `tick` exits `0` immediately while scheduled runs continue unattended.
- Because `systemExecutor.Run` puts the precheck and agent child in its own process group and overrides `cmd.Cancel` with `syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)`, both timeout expiry (`timeout_minutes` / `precheck_timeout_seconds`) and manual cancellation (`ctrl+c` / `SIGTERM`) tear down the entire child tree at once. (The `osascript` notifier in `internal/notify/notify.go` uses the exact same `Setpgid` + `-pid` `SIGKILL` + `WaitDelay = 1s` pattern for its 10-second guard delay.)

## Safety nets for detached processes

Detaching scheduled runs means `tick` never waits for their exit status. Two safeguards in `internal/state/state.go` keep state accurate if an `execute` process dies abruptly (for example on shutdown or external `SIGKILL`):

- **PID tracking and reconciliation:** `StartRun` records `os.Getpid()` in `meta.json` (`status = "running"`). Before starting a new run or advancing a tick, `Dir.Reconcile` probes each `running` PID with `kill(pid, 0)`; any dead PID is rewritten to `status = "interrupted"`, `error = "interrompue (pid mort)"`, `finished_at = started_at`.
- **Single-run lock:** `Dir.HasRunningRun` prevents overlapping executions for the same slug whenever a recorded `running` PID is still alive.

---

*Source of truth: `internal/runner/tick.go`, `internal/runner/runner.go`, `internal/state/state.go`, `internal/notify/notify.go`, `examples/launchd/io.github.joyearnaud.automations.plist`.*
