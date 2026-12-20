---
title: Install
description: Install the automation binary with Homebrew, load the launchd minute clock, open the interface — and the rest on demand.
sidebar:
  order: 2
---

Three steps, and `automation` ticks every minute.

## 1. Install

```bash
brew tap joyearnaud/tap
brew install joyearnaud/tap/automation
```

## 2. Load the clock

```bash
automation install
```

## 3. Open the interface

```bash
automation
```

Press `n` to create the first automation.

Next: [Create your first automation](/automations/get-started/first-automation/).

---

## Everything else

<details>
<summary>Install with Go instead of Homebrew</summary>

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
```

`go install` places the binary in `$(go env GOPATH)/bin` (`~/go/bin` by default), which macOS does not include in `PATH`: add it to your current shell and to `~/.zshrc` so every new terminal finds `automation`.

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Homebrew needs no such step, since it links `automation` into its `bin` directory, already on `PATH`.

Check that it worked: `automation help` prints the command summary in the active language (`Usage: automation <command> [arguments]` in English, `Usage : automation <commande> [arguments]` in French) to stderr and exits with code `2`.

</details>

<details>
<summary>Install by short name with Homebrew</summary>

Homebrew 6 and later require tap trust; `brew install joyearnaud/tap/automation` trusts only that formula. To install by short name, trust it first:

```bash
brew tap joyearnaud/tap
brew trust --formula joyearnaud/tap/automation
brew install automation
```

</details>

<details>
<summary>What <code>automation install</code> does</summary>

1. Checks `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`. If the file does not exist yet, it creates `~/Library/LaunchAgents/` if needed, writes the plist using the running binary's absolute path, `~/.local/state/automations/launchd.log` (or `$AUTOMATIONS_STATE_DIR/launchd.log`), and your current shell `PATH` (falling back to a static list of standard directories if `PATH` is empty), and prints:

   ```text
   plist generated: /Users/your-name/Library/LaunchAgents/io.github.joyearnaud.automations.plist — editable by hand
   ```

   (French `plist généré : <path> — ajustable à la main`.) An existing plist is never overwritten, so hand edits to `PATH` or other keys are preserved across upgrades. If the plist cannot be written, the command prints `cannot write the plist "<path>" (<detail>)` (French `écriture du plist « <path> » impossible (<détail>)`) and exits `1`.

2. Creates the state root directory (`~/.local/state/automations`, or `AUTOMATIONS_STATE_DIR`) if it does not exist yet so `tick.state` and `launchd.log` can be written.

3. Builds the notifier: writes `open-automation.command` (runs the installed binary with the default terminal when a banner is clicked) and compiles the `AutomationNotifier.app` Swift helper with `swiftc`, signs it ad hoc with `codesign`, registers it with `lsregister`, then prints `notifier installed: <path>` (French `notificateur installé : <path>`). macOS attributes its banners to **Automation**, and a click opens the terminal on `automation`. If `swiftc` is missing or the build fails, a `notifier unavailable (...)` warning is printed on stderr (French `notificateur indisponible (...)`) and the clock still installs; notifications then keep using `osascript` (clicking those opens Script Editor).

4. Loads the agent with `launchctl bootstrap gui/<uid> ~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`.

5. If the agent is already loaded (`launchctl` reports `already` or `: 5: `), restarts it with `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` so the current binary runs right away.

On success it prints `clock installed` (French `horloge installée`) and exits `0`. If `launchctl` refuses `bootstrap` (or the fallback `kickstart`), it prints the `launchctl` error prefixed with `loading the clock refused by launchctl (...)` (French `chargement de l'horloge refusé par launchctl (...)`) and exits `1`.

> **Do not run `go run ./cmd/automation install`:** the generated plist would record Go's ephemeral build binary in `ProgramArguments[0]`, and because `automation install` never overwrites an existing plist, running `automation install` later from the installed binary will not repair it.

See [Managing launchd](/automations/guides/launchd/) for the generated plist's keys and how to adjust `EnvironmentVariables.PATH` or reload after editing it.

</details>

<details>
<summary>Check that notifications will show</summary>

Scheduled runs announce themselves with macOS notifications, and macOS can silence them without a word. Check once:

```bash
automation notify
```

It posts a test banner the way a scheduled run does and prints what to check when none appears — a Focus *(Concentration)* mode that mutes it, or **Automation** not allowed to notify (or **Script Editor** under the osascript fallback). See [Notifications](/automations/concepts/notifications/).

</details>

<details>
<summary>Unload the clock</summary>

To stop the minute clock:

```bash
automation uninstall
```

This runs `launchctl bootout gui/<uid>/io.github.joyearnaud.automations`:

- Prints `clock uninstalled` (French `horloge désinstallée`) and exits `0` when the agent was loaded.
- Prints `clock already absent` (French `horloge déjà absente`) and exits `0` when the service was not loaded (`could not find service`), so the command is safe to repeat.
- Exits `1` with `unloading the clock refused by launchctl (...)` (French `déchargement de l'horloge refusé par launchctl (...)`) if `launchctl` refuses for another reason.

`automation uninstall` only unloads the `launchd` job. It keeps the plist file, your TOML registry (`~/.config/automations/`), and all run state and reports (`~/.local/state/automations/`) intact.

</details>

<details>
<summary>Update</summary>

A Homebrew install updates with the usual `brew upgrade`. The plist points at the Homebrew link (`/opt/homebrew/bin/automation`, or `/usr/local/bin/automation` on Intel), which the upgrade moves to the new version: the next tick, within a minute, runs it. To relaunch the clock right away, run `automation install`, which kickstarts the already-loaded agent.

With a `go install` build:

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
automation install
```

`go install` replaces the binary at the same path, so `ProgramArguments[0]` keeps pointing at it, and `automation install` prints `clock installed` (French `horloge installée`) after kickstarting the loaded agent so the new version ticks right away, or bootstrapping it when it is not loaded. `automation upgrade`, which ran `go install` on the latest release until v0.1.9, was removed in v0.2.0.

```bash
automation version
```

`automation version` prints the version that runs — `v0.1.3` for a release, the pseudo-version of a build from a checkout (`v0.1.3-0.2026…`, `+dirty` when the tree had uncommitted changes), or `development (<commit>)` (French `développement (<commit>)`) for a build Go stamped no version into. It is the first thing to check when a changelog announces a feature the binary does not seem to have.

</details>

---

*Source of truth: `internal/cli/install.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `examples/launchd/io.github.joyearnaud.automations.plist`, `README.md`.*
