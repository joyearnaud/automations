---
title: Troubleshooting
description: Diagnosing and fixing common issues with the launchd clock, TOML registry, agent PATH, empty reports, macOS notifications, interrupted runs, and updates.
sidebar:
  order: 6
---

The messages `automation` prints follow the active language — English or French (`preferences.toml`'s `lang`, `AUTOMATION_LANG`, the Mac's language). The table below maps the most common symptoms and messages to their cause and fix; the English message comes first, the French wording in parentheses.

## Quick diagnosis table

| Symptom / message | Likely cause | Fix |
|---|---|---|
| `command not found: automation` | `$(go env GOPATH)/bin` (`~/go/bin` by default) is not in your shell `PATH`, which macOS omits by default. | Run `export PATH="$PATH:$(go env GOPATH)/bin"`, add that line to `~/.zshrc`, and verify with `automation help`. |
| `clock stopped? — no tick yet` or `last tick: ... ago` (French `horloge arrêtée ? — aucun passage`, `dernier passage : il y a ...`) | The plist exists in `~/Library/LaunchAgents/`, but `tick.state` is missing, unreadable, or older than 3 minutes. | Inspect `launchctl print gui/$(id -u)/io.github.joyearnaud.automations` and `launchd.log`; check `ProgramArguments[0]`; run `automation uninstall && automation install`. |
| `cannot write the plist ".../io.github.joyearnaud.automations.plist" (...)` (French `écriture du plist « ... » impossible (...)`) | `automation install` could not create `~/Library/LaunchAgents/` or write the generated plist (permissions, read-only directory, or non-directory parent). | Fix permissions on `~/Library/LaunchAgents/` (or remove any blocking file) and run `automation install` again. |
| `invalid file: ... unknown key "<key>"` (French `fichier invalide: ... clé inconnue « <key> »`) | A TOML file contains an unrecognized key (typo such as `timeout_minute` or an unsupported `[section]`). | Fix or remove `<key>` in `~/.config/automations/<slug>.toml` and verify with `automation list`. Valid automations keep running in the meantime. |
| `empty report` (run `failed`, `exit_code = 0`; French `rapport vide`) | The agent or shell command exited `0` without writing anything to stdout (`report.md` is 0 bytes). | Check `<runDir>/journal.log` (and `output.json` for `ante`). For `command`, ensure stdout prints at least one line on success. |
| `"pi" not found or not executable in the PATH` (or `"ante"`; French `« pi » introuvable ou non exécutable dans le PATH`) | `launchd`'s `PATH` plus `agent.PrepareEnv`'s default directories do not contain the binary, or it lacks execute permission. | Find the binary with `which pi` / `which ante`, add its directory to `EnvironmentVariables.PATH` in the plist, then run `automation uninstall && automation install`. |
| No macOS notification banners appear, and `launchd.log` holds no `notification failed` (French `notification impossible`) | macOS silenced banners that were posted: a Focus *(Concentration)* mode delivers them without banner or sound, or **Automation** (the notifier helper) is not allowed to notify. Manual runs and `skipped_precheck` runs never notify at all. | Run `automation notify` and open Notification Center: a listed notification is muted by a Focus mode — allow **Automation** in the active mode; an absent one needs **Automation** allowed in **System Settings → Notifications**. With the osascript fallback the app is **Script Editor** instead. |
| Clicking a notification, or its **Show** *(Afficher)* button, opens **Script Editor** on a file-opening panel | The notifier helper app is absent (`AutomationNotifier.app` under the state root), so `osascript` posted the banner and macOS attributes it to **Script Editor**; launched without a document, it shows its opening panel. | Run `automation install` to build the helper app: banners then appear under **Automation** and a click opens the default terminal on `automation`. Meanwhile close the panel and read a run with `automation` or `automation report <slug>`. See `decisions/osascript-notifications`. |
| Clicking a notification opens Terminal instead of Ghostty (or iTerm) | A click opens the `.command` file with the application macOS associates with `.command` files, which is `Terminal.app` until changed. | In Finder, select a `.command` file, **Get Info → Open with → Ghostty → Change All** (make Ghostty the default handler for `.command` files). Ghostty then opens a new window on `automation` without its `.command` execution confirmation. |
| `interrupted (dead pid)` (French `interrompue (pid mort)`) | The `automation execute` process died before finishing (reboot/shutdown, `SIGKILL`, or `AbandonProcessGroup` missing from the plist). | Ensure `<key>AbandonProcessGroup</key><true/>` is in the plist; check `journal.log` and `launchd.log`; re-run with `automation run <slug>` if needed. |
| `run of "<slug>" already in progress` (French `exécution de « <slug> » déjà en cours`) | Another live run for the same slug is still active (`HasRunningRun`). | Wait for it to finish, inspect its PID in `<runDir>/meta.json`, or wait for `Reconcile` on the next run/tick if it already exited. |
| Run failed after >1 h with empty report and `ECONNRESET` / `Request timed out` in `journal.log` | macOS put the laptop back to sleep mid-run (`DarkWake` → `Maintenance Sleep`), freezing the agent until the next wake. | Keep `caffeinate = true` (default). On battery with the lid closed, rely on `grace_minutes` catch-up (or plug into AC). Note that lid-open battery idle-sleep `DarkWake` is not detected by clamshell state. |
| `warning: cannot run caffeinate (...)` (French `avertissement : caffeinate impossible (...)`) | `/usr/bin/caffeinate` could not start; the run still executes without sleep protection. | Verify `/usr/bin/caffeinate` exists and is executable; inspect the error in `<runDir>/journal.log` or `launchd.log`. |
| `<slug>: deferred (lid closed on battery, scheduled HH:MM)` (French `<slug>: reportée (capot fermé sur batterie, planifiée HH:MM)`) | Expected deferral in `launchd.log`: the MacBook lid was closed on battery during a `DarkWake` and `caffeinate = true`. | Normal behavior: `next_at` is kept and the run catches up when you open the lid or plug into AC within `grace_minutes`. Increase `grace_minutes` or plug into AC if slots expire as `missed`. |
| `automation version` still prints the old version after `brew upgrade` or `go install …@latest` | The `automation` on `PATH`, or `ProgramArguments[0]` in the plist, is another file than the one that was updated: a copy, a symlink to elsewhere, a second Go toolchain, a binary left in `$(go env GOPATH)/bin` beside the Homebrew one. | Compare `which -a automation` and `ProgramArguments[0]` with the updated file (`/opt/homebrew/bin/automation` for Homebrew, `$(go env GOPATH)/bin/automation` for `go install`); make your `PATH` and the plist point at that file (run `automation uninstall`, fix or delete the plist, then `automation install`), then check `automation version`. |

## Detailed checks

### `command not found: automation`

A Homebrew install links the binary into the Homebrew prefix's `bin` (`/opt/homebrew/bin` on Apple Silicon, `/usr/local/bin` on Intel), which is already on `PATH`. A `go install` build lands in `$(go env GOPATH)/bin` (`~/go/bin` by default), which macOS does not include in `PATH` by default.

1. Confirm where Go installed the binary:
   ```bash
   ls -l "$(go env GOPATH)/bin/automation"
   ```
2. Add that directory to your current shell and persist it in `~/.zshrc`:
   ```bash
   export PATH="$PATH:$(go env GOPATH)/bin"
   echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
   ```
3. Check that your shell finds the binary:
   ```bash
   automation help
   ```

`launchd` does not read `~/.zshrc`, so `ProgramArguments[0]` in your plist must still use the full absolute path (such as `/Users/your-name/go/bin/automation`). See [Install](/automations/get-started/install/).

### `clock stopped?` *(French `horloge arrêtée ?`)*

The TUI displays this red banner only when `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` exists on disk (`clockInstalled()`) and one of the following holds:

- `tick.state` does not exist yet (`clock stopped? — no tick yet`; French `horloge arrêtée ? — aucun passage`).
- `tick.state` cannot be read or parsed (`clock stopped? — <error>`).
- `last_tick_at` in `tick.state` is older than **3 minutes** (`clock stopped? — last tick: <delay> ago`; French `horloge arrêtée ? — dernier passage : il y a <delay>`).

If you upgraded from an earlier release that used the old personal `launchd` label, that old-label plist does not satisfy `clockInstalled()`, so the TUI hides the clock health check until `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` is installed with `automation install`.

Verify whether `launchd` is running the agent:

```bash
launchctl print gui/$(id -u)/io.github.joyearnaud.automations
cat ~/.local/state/automations/tick.state
tail -n 30 ~/.local/state/automations/launchd.log
```

Common causes:

- The agent was unloaded with `automation uninstall`, or the plist exists on disk without having been loaded with `automation install`.
- `ProgramArguments[0]` in the plist points to a stale path (for example after moving the binary or running `go run ./cmd/automation install`). Edit `ProgramArguments[0]` or delete the plist, then run `automation uninstall && automation install`.
- The Mac just woke from sleep; wait up to 60 seconds for the next tick (the TUI reloads automatically every minute).

### Plist write failure on `automation install`

When `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` does not exist yet, `automation install` generates it automatically. If creating `~/Library/LaunchAgents/` or writing the file fails (for example due to directory permissions or a non-file entry at that path), it exits `1` with:

```text
cannot write the plist "/Users/your-name/Library/LaunchAgents/io.github.joyearnaud.automations.plist" (<error>)
```

*(French: `écriture du plist « <path> » impossible (<error>)`.)* Check that `~/Library/LaunchAgents` is a writable directory owned by your user, then run `automation install` again. See [Install](/automations/get-started/install/) and [Managing launchd](/automations/guides/launchd/).

### Unknown TOML key (`invalid file: ... unknown key`)

`registry.Decode` refuses any key it does not recognize instead of silently falling back to a default:

- `automation list` prints `invalid file: file "<slug>.toml": file "<slug>": unknown key "<key>"` to stderr and exits `1`, while still listing all valid automations (French `fichier invalide: fichier « <slug>.toml »: fichier « <slug> »: clé inconnue « <key> »`).
- `automation tick` logs the same line to `launchd.log` and continues running every other valid automation.
- The TUI shows `⚠ ...` in amber at the top of the list view.
- Single-slug commands (`automation run`, `execute`, `enable`, `disable`) fail directly with `file "<slug>": unknown key "<key>"` (French `fichier « <slug> »: clé inconnue « <key> »`).

Open `~/.config/automations/<slug>.toml`, fix the misspelt key (or remove the stray `[table]`), and re-run `automation list` until it exits `0`.

### `empty report` *(French `rapport vide`)*

A run that exits with code `0` but produces a 0-byte `report.md` is marked `failed` with `error = "empty report"` (French `"rapport vide"`), and `automation run` / `automation execute` exits `1`.

- **For `command` automations**: stdout is the report; stderr goes to `journal.log`. If the command ran silently (for instance `rsync` with nothing to copy) or logged only to stderr, add a stdout summary line or redirect the relevant output to stdout.
- **For `pi` or `ante` automations**: check `<runDir>/journal.log` for CLI errors, authentication failures, or network timeouts. For `ante`, also check `<runDir>/output.json` to see what events (if any) were emitted before `ExtractReport` ran.

### `"pi" not found` or `"ante" not found` under `launchd`

When a run works interactively in your terminal (`automation run <slug>`) but fails under `launchd` with:

```text
"pi" not found or not executable in the PATH
```

*(French: `« pi » introuvable ou non exécutable dans le PATH`.)*

the binary is installed outside the directories `agent.PrepareEnv` prepends (`/opt/homebrew/bin`, `/usr/local/bin`, `~/.pi/agent/bin`, `~/.local/share/mise/shims`, `~/.ante/bin`, `~/bin`) and outside your plist's `EnvironmentVariables.PATH` (which `automation install` captured from your shell when the plist was first generated, and never overwrites afterward).

1. Find the binary location in your interactive shell:
   ```bash
   which pi
   ls -l "$(which pi)"
   ```
2. Add its parent directory (as an absolute path — `launchd` expands neither `~` nor `$HOME`) to `EnvironmentVariables.PATH` in `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`.
3. Reload the plist definition so `launchd` picks up the updated environment:
   ```bash
   automation uninstall && automation install
   ```

### Missing macOS notification banners

First verify that the run should notify at all:

- **Manual runs** (`automation run`, TUI `r`, `automation execute` without `--trigger schedule`) never notify.
- **Precheck skips** (`skipped_precheck`) never notify.
- **Dead-PID reconciliations** (`interrupted (dead pid)`; French `interrompue (pid mort)`) never notify.

For scheduled runs that did launch or miss a slot:

1. Post a test banner, the way a scheduled run does:
   ```bash
   automation notify
   ```
   The helper (or `osascript`, when the helper is absent) exits `0` whether macOS shows the banner or silences it, so a `0` from `notify` and an empty `launchd.log` only prove the banner was posted. Open Notification Center (click the clock in the menu bar) and find the `automation` notification of the test, or of a run: `✓ completed` (French `✓ réussie`) under the automation's name. With the helper installed, clicking the banner — or its **Show** *(Afficher)* button — opens the default terminal, the app macOS associates with `.command` files, running `automation`. Without the helper, the click opens **Script Editor** on its file-opening panel instead: run `automation install` to build the helper app.
2. **The notification is listed, without banner or sound**: a Focus *(Concentration)* mode muted it. Open **System Settings → Focus**, open the mode that is on, and add **Automation** (or **Script Editor** *(Éditeur de script)* with the osascript fallback) to its allowed apps — or turn the mode off. A mode left on permanently gives no sign of itself: the apps it allows keep notifying.
3. **The notification never reached Notification Center**: **Automation** is not allowed to send notifications — allow it in **System Settings → Notifications**. With the osascript fallback, **Script Editor** is not allowed and macOS never asks for the ones `osascript` sends: open **Script Editor**, run `display notification "Bonjour"` once, accept the prompt, then check **System Settings → Notifications → Script Editor**.
4. Check `~/.local/state/automations/launchd.log` for notification failures:
   ```bash
   grep 'notification failed' ~/.local/state/automations/launchd.log
   ```
   Typical causes logged there are `notifier: guard delay of 10 s exceeded` (French `notificateur: délai de garde de 10 s dépassé`) or `notifier failed (...)` (French `notificateur a échoué (...)`) — `osascript: …` when the fallback notifier runs.

### `interrupted (dead pid)` *(French `interrompue (pid mort)`)*

When `Dir.Reconcile` finds a `meta.json` still in `status = "running"` whose `pid` is no longer alive (`kill(pid, 0)` fails with anything other than `EPERM`), it rewrites `meta.json` to `status = "interrupted"`, `error = "interrupted (dead pid)"` (French `"interrompue (pid mort)"`), and `finished_at = started_at`.

Common causes:

- The Mac shut down, rebooted, or crashed while a run was executing.
- The process was killed externally with `SIGKILL`.
- `<key>AbandonProcessGroup</key><true/>` is missing from `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`, causing `launchd` to kill every spawned run as soon as the 1-minute `tick` exits.

Check the plist for `AbandonProcessGroup`, inspect the run's `journal.log` and `launchd.log`, and run `automation run <slug>` if you need to re-run the job manually.

### Sleep interruptions, `caffeinate impossible`, and closed-lid deferrals

- **Empty report + `ECONNRESET` or `Request timed out` after 1+ h** (the TUI shows it under `journal :` in the report view): macOS returned to sleep seconds after a `DarkWake` launched the agent. Ensure `caffeinate = true` is enabled on the automation. On AC power, `caffeinate -i -s` prevents maintenance sleep; on battery with the lid closed, `tick` defers the launch instead of starting during a short `DarkWake`. If the laptop was left on battery with the **lid open** and entered idle sleep before a `DarkWake`, clamshell detection sees `AppleClamshellState = No` and does not defer.
- **`warning: cannot run caffeinate (...)`** (French `avertissement : caffeinate impossible (...)`): logged to `<runDir>/journal.log` and `launchd.log` when `/usr/bin/caffeinate` could not start. The automation still runs (graceful degradation), but without sleep prevention.
- **`<slug>: deferred (lid closed on battery, scheduled HH:MM)`** (French `<slug>: reportée (capot fermé sur batterie, planifiée HH:MM)`): normal `launchd.log` entry when `caffeinate = true` and the MacBook lid is closed on battery. `next_at` is not consumed; once the lid opens or AC is connected within `grace_minutes`, the next tick runs the job. If `pmset` or `ioreg` fails, `tick` logs `power check failed (...)` (French `vérification alimentation impossible (...)`) once and proceeds without deferring.

## Where to look in the logs

All runtime logs live under `~/.local/state/automations/` (or `$AUTOMATIONS_STATE_DIR`):

```bash
# 1. Clock ticks, scheduled launches, missed slots, invalid TOML files, notification errors
tail -n 50 ~/.local/state/automations/launchd.log

# 2. Recent runs for one automation (ID, status, trigger, duration)
automation runs <slug>

# 3. Full metadata of a specific run (status, exit_code, pid, error)
cat ~/.local/state/automations/<slug>/runs/<run-id>/meta.json

# 4. Precheck stdout+stderr and agent/command stderr for a specific run
cat ~/.local/state/automations/<slug>/runs/<run-id>/journal.log

# 5. Raw JSON event stream (ante only)
cat ~/.local/state/automations/<slug>/runs/<run-id>/output.json
```

---

*Source of truth: `internal/cli/install.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `internal/registry/toml.go`, `internal/runner/runner.go`, `internal/runner/tick.go`, `internal/power/power.go`, `internal/notify/notify.go`, `internal/state/state.go`, `internal/tui/views.go`, `internal/agent/agent.go`.*
