---
title: Managing launchd
description: Every key in fr.arnaudjoye.automations.plist, Setsid detachment, inspecting the agent with launchctl print, and how automation install and uninstall work.
sidebar:
  order: 5
---

`automation` relies on a single macOS user `launchd` agent (`fr.arnaudjoye.automations`) to run `automation tick` once every minute.

## Anatomy of `fr.arnaudjoye.automations.plist`

Copy the template from `examples/launchd/fr.arnaudjoye.automations.plist` to `~/Library/LaunchAgents/fr.arnaudjoye.automations.plist` and replace every `/Users/your-name` with your home directory. Because **`launchd` expands neither `~` nor `$HOME`**, every path in the plist must be absolute:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>fr.arnaudjoye.automations</string>

    <key>ProgramArguments</key>
    <array>
        <string>/Users/your-name/go/bin/automation</string>
        <string>tick</string>
    </array>

    <key>StartInterval</key>
    <integer>60</integer>

    <key>RunAtLoad</key>
    <true/>

    <key>AbandonProcessGroup</key>
    <true/>

    <key>EnvironmentVariables</key>
    <dict>
        <key>PATH</key>
        <string>/opt/homebrew/bin:/usr/local/bin:/Users/your-name/.pi/agent/bin:/Users/your-name/.ante/bin:/Users/your-name/bin:/usr/bin:/bin</string>
    </dict>

    <key>StandardOutPath</key>
    <string>/Users/your-name/.local/state/automations/launchd.log</string>

    <key>StandardErrorPath</key>
    <string>/Users/your-name/.local/state/automations/launchd.log</string>
</dict>
</plist>
```

What each key does:

| Key | Value | Purpose |
|---|---|---|
| `Label` | `fr.arnaudjoye.automations` | Service identifier expected by `automation install`, `automation uninstall`, and the TUI's clock-health check (`~/Library/LaunchAgents/fr.arnaudjoye.automations.plist`). Keep this exact label. |
| `ProgramArguments` | `[<binary>, "tick"]` | Absolute path to `automation` (typically `$(go env GOPATH)/bin/automation`) followed by `tick`. |
| `StartInterval` | `60` | Tells `launchd` to invoke `automation tick` every 60 seconds. |
| `RunAtLoad` | `<true/>` | Runs a tick immediately when the agent loads at login or on `automation install` instead of waiting a full minute. |
| `AbandonProcessGroup` | `<true/>` | Prevents `launchd` from killing detached child runs when the short-lived `tick` process exits. Required alongside `Setsid`. |
| `EnvironmentVariables.PATH` | Colon-separated absolute dirs | Gives `tick` and spawned runs a usable `PATH` under `launchd` (add any custom directory where `pi`, `ante`, or command tools live). `agent.PrepareEnv` also prepends existing standard directories, including `~/.local/share/mise/shims`. |
| `StandardOutPath` | `.../.local/state/automations/launchd.log` | Captures stdout of the launchd job (`tick` itself writes nothing to stdout). |
| `StandardErrorPath` | `.../.local/state/automations/launchd.log` | Captures `tick`'s timestamped log lines (stderr) and any `launchd` launch errors. |

## How detachment works (`Setsid` + `AbandonProcessGroup`)

Each `automation tick` finishes quickly and never waits for an agent to complete. When an automation is due, `systemSpawner.Spawn` in `internal/runner/tick.go`:

1. Re-executes the current `automation` binary as `automation execute <slug> --trigger schedule`.
2. Connects stdin to `/dev/null` and appends stdout and stderr to `~/.local/state/automations/launchd.log`.
3. Starts the child in a new session (`SysProcAttr{Setsid: true}`) and immediately calls `cmd.Process.Release()`.

Without `AbandonProcessGroup = true` in the plist, `launchd` would tear down the tick's process tree as soon as `tick` exits — killing runs mid-flight so the next tick marks them `interrompue (pid mort)`. See [Detached runs and process groups](/automations/decisions/detached-runs/) for the full design rationale.

## Loading and reloading (`automation install`)

```bash
automation install
```

`internal/cli/install.go` performs these steps in order:

1. Checks that `~/Library/LaunchAgents/fr.arnaudjoye.automations.plist` exists on disk. If it is missing, it exits `1` and tells you to copy and adapt the template first.
2. Creates the state root (`~/.local/state/automations`, or `AUTOMATIONS_STATE_DIR`) if missing so `tick.state` and `launchd.log` can be written.
3. Runs `launchctl bootstrap gui/<uid> ~/Library/LaunchAgents/fr.arnaudjoye.automations.plist`.
4. If the service is already loaded (`launchctl` outputs `already` or `: 5: `), runs `launchctl kickstart -k gui/<uid>/fr.arnaudjoye.automations` instead so the current binary starts right away.
5. Prints `horloge installée` *(clock installed)* and exits `0`. If `bootstrap` fails for another reason — or if the fallback `kickstart` fails — it prints `chargement de l'horloge refusé par launchctl (...)` and exits `1`.

> **After editing the plist file itself:** `kickstart -k` restarts the already-bootstrapped definition rather than re-reading modified XML keys (such as an updated `PATH` or `ProgramArguments`). Whenever you edit `fr.arnaudjoye.automations.plist`, unload and reload it:
>
> ```bash
> automation uninstall && automation install
> ```

Rebuilding or upgrading the `automation` binary without changing the plist only requires `automation install` (which kickstarts the new binary) — or waiting for the next 60-second tick.

## Unloading (`automation uninstall`)

```bash
automation uninstall
```

`automation uninstall` runs `launchctl bootout gui/<uid>/fr.arnaudjoye.automations`:

- Prints `horloge désinstallée` *(clock uninstalled)* and exits `0` when the service was loaded.
- Prints `horloge déjà absente` *(clock already absent)* and exits `0` when `launchctl` replies `could not find service`, making `uninstall` safe and idempotent to run repeatedly.
- Prints `déchargement de l'horloge refusé par launchctl (...)` and exits `1` on any other `launchctl` error.

Uninstalling only unloads the `launchd` job. It never removes the plist file, `~/.config/automations/`, or `~/.local/state/automations/`.

## Inspecting the running agent

Check the live service state directly with `launchctl`:

```bash
launchctl print gui/$(id -u)/fr.arnaudjoye.automations
```

Look for:

- `last exit code = 0` — confirms `automation tick` is succeeding (`tick` exits `0` unless the registry directory itself cannot be read).
- `runs = <N>` — increments once per minute.
- `path = .../fr.arnaudjoye.automations.plist` and `environment` → `PATH` — verifies which plist and `PATH` `launchd` loaded.

You can also verify the clock's own heartbeat and log file:

```bash
cat ~/.local/state/automations/tick.state
tail -n 30 ~/.local/state/automations/launchd.log
```

`tick.state` holds `{"last_tick_at": "..."}` updated at the start of every tick; the TUI uses it to show the `horloge arrêtée ?` banner if more than 3 minutes pass without a tick.

---

*Source of truth: `examples/launchd/fr.arnaudjoye.automations.plist`, `internal/cli/install.go`, `internal/runner/tick.go`, `internal/tui/tui.go`.*
