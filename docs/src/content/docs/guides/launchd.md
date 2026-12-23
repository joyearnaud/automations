---
title: Managing launchd
description: Every key in io.github.joyearnaud.automations.plist, Setsid detachment, inspecting the agent with launchctl print, and how automation install and uninstall work.
sidebar:
  order: 5
---

`automation` relies on a single macOS user `launchd` agent (`io.github.joyearnaud.automations`) to run `automation tick` once every minute.

## Anatomy of `io.github.joyearnaud.automations.plist`

`automation install` generates `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` automatically when it does not exist yet (and never overwrites an existing plist). `examples/launchd/io.github.joyearnaud.automations.plist` is kept in the repository as a reference model. Because **`launchd` expands neither `~` nor `$HOME`**, every path in the plist is absolute:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>io.github.joyearnaud.automations</string>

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
| `Label` | `io.github.joyearnaud.automations` | Service identifier expected by `automation install`, `automation uninstall`, and the TUI's clock-health check (`~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`). Keep this exact label. |
| `ProgramArguments` | `[<binary>, "tick"]` | Absolute path to `automation` (captured from `os.Executable()` when generated, typically `$(go env GOPATH)/bin/automation`) followed by `tick`. |
| `StartInterval` | `60` | Tells `launchd` to invoke `automation tick` every 60 seconds. |
| `RunAtLoad` | `<true/>` | Runs a tick immediately when the agent loads at login or on `automation install` instead of waiting a full minute. |
| `AbandonProcessGroup` | `<true/>` | Prevents `launchd` from killing detached child runs when the short-lived `tick` process exits. Required alongside `Setsid`. |
| `EnvironmentVariables.PATH` | Colon-separated absolute dirs | Captured from your shell's `PATH` when `automation install` generates the plist (or set to a static default list if `PATH` is empty). Gives `tick` and spawned runs a usable `PATH` under `launchd`; `agent.PrepareEnv` also prepends existing standard directories, including `~/.local/share/mise/shims`. |
| `StandardOutPath` | `.../.local/state/automations/launchd.log` | Captures stdout of the launchd job (`tick` itself writes nothing to stdout). |
| `StandardErrorPath` | `.../.local/state/automations/launchd.log` | Captures `tick`'s timestamped log lines (stderr) and any `launchd` launch errors. |

## How detachment works (`Setsid` + `AbandonProcessGroup`)

Each `automation tick` finishes quickly and never waits for an agent to complete. When an automation is due, `systemSpawner.Spawn` in `internal/runner/tick.go`:

1. Re-executes the current `automation` binary as `automation execute <slug> --trigger schedule`.
2. Connects stdin to `/dev/null` and appends stdout and stderr to `~/.local/state/automations/launchd.log`.
3. Starts the child in a new session (`SysProcAttr{Setsid: true}`) and immediately calls `cmd.Process.Release()`.

Without `AbandonProcessGroup = true` in the plist, `launchd` would tear down the tick's process tree as soon as `tick` exits — killing runs mid-flight so the next tick marks them `interrupted (dead pid)` (French `interrompue (pid mort)`). See [Detached runs and process groups](/automations/decisions/detached-runs/) for the full design rationale.

## Loading and reloading (`automation install`)

```bash
automation install
```

`internal/cli/install.go` performs these steps in order:

1. Checks `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`. If it does not exist yet, it creates `~/Library/LaunchAgents/` if needed, generates the plist (recording the running binary path, state log path, and current shell `PATH`, or the static fallback if `PATH` is empty), and prints `plist generated: <path> — editable by hand` (French `plist généré : <path> — ajustable à la main`). If the plist already exists, it is left untouched.
2. Creates the state root (`~/.local/state/automations`, or `AUTOMATIONS_STATE_DIR`) if missing so `tick.state` and `launchd.log` can be written.
3. Runs `launchctl bootstrap gui/<uid> ~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`.
4. If the service is already loaded (`launchctl` outputs `already` or `: 5: `), runs `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` instead so the current binary starts right away.
5. Prints `clock installed` (French `horloge installée`) and exits `0`. If writing the plist fails, it prints `cannot write the plist "<path>" (<detail>)` (French `écriture du plist « <path> » impossible (<détail>)`) and exits `1`; if `bootstrap` fails for another reason — or if the fallback `kickstart` fails — it prints `loading the clock refused by launchctl (...)` (French `chargement de l'horloge refusé par launchctl (...)`) and exits `1`.

Because `automation install` never overwrites an existing plist and `kickstart -k` restarts the already-bootstrapped definition rather than re-reading modified XML keys, follow the matching recovery procedure when you change your setup:

- **After hand-editing the plist** (for example updating `EnvironmentVariables.PATH`): unload and reload so `launchd` reads the modified XML:

  ```bash
  automation uninstall && automation install
  ```

- **After moving the `automation` binary to a new path** (or if the plist was generated from a temporary `go run` build): edit `ProgramArguments[0]` in `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` **or** delete the plist first so `install` regenerates it from the new binary location, then reload:

  ```bash
  rm ~/Library/LaunchAgents/io.github.joyearnaud.automations.plist
  automation uninstall && automation install
  ```

Rebuilding or upgrading the `automation` binary in place without changing its path or the plist only requires `automation install` (which kickstarts the new binary) — or waiting for the next 60-second tick.

## Unloading (`automation uninstall`)

```bash
automation uninstall
```

`automation uninstall` runs `launchctl bootout gui/<uid>/io.github.joyearnaud.automations`:

- Prints `clock uninstalled` (French `horloge désinstallée`) and exits `0` when the service was loaded.
- Prints `clock already absent` (French `horloge déjà absente`) and exits `0` when `launchctl` replies `could not find service`, making `uninstall` safe and idempotent to run repeatedly.
- Prints `unloading the clock refused by launchctl (...)` (French `déchargement de l'horloge refusé par launchctl (...)`) and exits `1` on any other `launchctl` error.

Uninstalling only unloads the `launchd` job. It never removes the plist file, `~/.config/automations/`, or `~/.local/state/automations/`.

## Inspecting the running agent

Check the live service state directly with `launchctl`:

```bash
launchctl print gui/$(id -u)/io.github.joyearnaud.automations
```

Look for:

- `last exit code = 0` — confirms `automation tick` is succeeding (`tick` exits `0` unless the registry directory itself cannot be read).
- `runs = <N>` — increments once per minute.
- `path = .../io.github.joyearnaud.automations.plist` and `environment` → `PATH` — verifies which plist and `PATH` `launchd` loaded.

You can also verify the clock's own heartbeat and log file:

```bash
cat ~/.local/state/automations/tick.state
tail -n 30 ~/.local/state/automations/launchd.log
```

`tick.state` holds `{"last_tick_at": "..."}` updated at the start of every tick; the TUI uses it to show the `clock stopped?` banner (French `horloge arrêtée ?`) if more than 3 minutes pass without a tick.

## Sleep, `DarkWake`, and battery deferral

macOS laptops periodically wake briefly from sleep (`DarkWake`, typically 2–45 seconds) for maintenance tasks, during which `launchd` runs `automation tick`:

- **On AC power:** `automation execute` holds `/usr/bin/caffeinate -i -s -w <pid>` for any automation with `caffeinate = true` (the default). The `-s` (`PreventSystemSleep`) assertion keeps the Mac awake across a `DarkWake` until the run finishes.
- **On battery with the lid closed:** macOS forbids non-root processes from preventing `Maintenance Sleep` (`-s` is ignored on battery and `-i` only blocks idle sleep). Rather than burning the scheduled slot in a 6-second wake and letting the agent freeze mid-request, `tick` checks `pmset -g ps` and `ioreg` (`AppleClamshellState = Yes`) and logs:

  ```text
  <slug>: deferred (lid closed on battery, scheduled HH:MM)
  ```

  (French `<slug>: reportée (capot fermé sur batterie, planifiée HH:MM)`.) `next_at` is left untouched so a subsequent tick catches up once the lid opens or AC power is connected, as long as the delay stays within `grace_minutes`. If the lid remains closed past `grace_minutes + 1 min`, the slot is recorded as `missed` as usual.

See [Requirements](/automations/get-started/requirements/) and [Sleep prevention with caffeinate and battery deferral](/automations/decisions/sleep-and-caffeinate/) for full details and limits.

---

*Source of truth: `examples/launchd/io.github.joyearnaud.automations.plist`, `internal/cli/install.go`, `internal/runner/tick.go`, `internal/power/power.go`, `internal/tui/tui.go`.*
