---
title: Install
description: Install the automation binary, generate and load the launchd minute clock, unload it, or update the binary.
sidebar:
  order: 2
---

Installing `automation` takes three steps: installing the binary, making sure it is on your `PATH`, and loading the `launchd` agent that ticks once a minute.

## 1. Install the binary

With Homebrew (prebuilt `darwin` binary, no Go toolchain needed):

```bash
brew tap joyearnaud/tap
brew install joyearnaud/tap/automation
```

Homebrew 6 and later require tap trust: installing the fully qualified name trusts only that formula. To install by short name instead, trust it first with `brew trust --formula joyearnaud/tap/automation`.

Or with Go:

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
```

## 2. Add the binary to your `PATH`

Homebrew already links `automation` into its `bin` directory, which is on `PATH`: skip to step 3.

`go install` places binaries in `$(go env GOPATH)/bin` (`~/go/bin` by default), which macOS does not include in `PATH` by default. Add it to your current shell and add the same line to `~/.zshrc` so every new terminal finds `automation`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Check that `automation` is on your `PATH`:

```bash
automation help
```

`automation help` prints the French command summary (`Usage : automation <commande> [arguments]`) to stderr and exits with code `2`.

## 3. Load the clock

```bash
automation install
```

What `automation install` does:

1. Checks `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`. If the file does not exist yet, it creates `~/Library/LaunchAgents/` if needed, writes the plist using the running binary's absolute path, `~/.local/state/automations/launchd.log` (or `$AUTOMATIONS_STATE_DIR/launchd.log`), and your current shell `PATH` (falling back to a static list of standard directories if `PATH` is empty), and prints:

   ```text
   plist généré : /Users/your-name/Library/LaunchAgents/io.github.joyearnaud.automations.plist — ajustable à la main
   ```

   *(English: "plist generated: `<path>` — editable by hand".)* An existing plist is never overwritten, so hand edits to `PATH` or other keys are preserved across upgrades. If the plist cannot be written, the command prints `écriture du plist « <path> » impossible (...)` *(cannot write plist)* and exits `1`.
2. Creates the state root directory (`~/.local/state/automations`, or `AUTOMATIONS_STATE_DIR`) if it does not exist yet so `tick.state` and `launchd.log` can be written.
3. Builds the notifier: writes `open-automation.command` (runs the installed binary with the default terminal when a banner is clicked) and compiles the `AutomationNotifier.app` Swift helper with `swiftc`, signs it ad hoc with `codesign`, registers it with `lsregister`, then prints `notificateur installé : <path>`. macOS attributes its banners to **Automation**, and a click opens the terminal on `automation`. If `swiftc` is missing or the build fails, a `notificateur indisponible (...)` warning is printed on stderr and the clock still installs; notifications then keep using `osascript` (clicking those opens Script Editor).
4. Loads the agent with `launchctl bootstrap gui/<uid> ~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`.
5. If the agent is already loaded (`launchctl` reports `already` or `: 5: `), restarts it with `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` so the current binary runs right away.

> **Do not run `go run ./cmd/automation install`:** the generated plist would record Go's ephemeral build binary in `ProgramArguments[0]`, and because `automation install` never overwrites an existing plist, running `automation install` later from the installed binary will not repair it.

On success it prints `horloge installée` *(clock installed)* and exits `0`. If `launchctl` refuses `bootstrap` (or refuses the fallback `kickstart`), it prints the `launchctl` error prefixed with `chargement de l'horloge refusé par launchctl (...)` and exits `1`.

Scheduled runs announce themselves with macOS notifications, and macOS can silence them without a word. Check once that they will show:

```bash
automation notify
```

It posts a test banner the way a scheduled run does and prints what to check when none appears — a Focus *(Concentration)* mode that mutes it, or **Automation** not allowed to notify (or **Script Editor** under the osascript fallback). See [Notifications](/automations/concepts/notifications/).

See [Managing launchd](/automations/guides/launchd/) for the generated plist's keys and how to adjust `EnvironmentVariables.PATH` or reload after editing it.

## 4. Unload the clock

To stop the minute clock:

```bash
automation uninstall
```

This runs `launchctl bootout gui/<uid>/io.github.joyearnaud.automations`:

- Prints `horloge désinstallée` *(clock uninstalled)* and exits `0` when the agent was loaded.
- Prints `horloge déjà absente` *(clock already absent)* and exits `0` when the service was not loaded (`could not find service`), so the command is safe to repeat.
- Exits `1` with `déchargement de l'horloge refusé par launchctl (...)` if `launchctl` refuses for another reason.

`automation uninstall` only unloads the `launchd` job. It keeps the plist file, your TOML registry (`~/.config/automations/`), and all run state and reports (`~/.local/state/automations/`) intact.

## 5. Update

With a Homebrew install:

```bash
brew upgrade automation
```

The plist points at the Homebrew link (`/opt/homebrew/bin/automation`, or `/usr/local/bin/automation` on Intel), which `brew upgrade` moves to the new version: the next tick, within a minute, runs it. To relaunch the clock right away, run `automation install`, which kickstarts the already-loaded agent.

With a `go install` build:

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
automation install
```

`go install` replaces the binary at the same path, so `ProgramArguments[0]` keeps pointing at it, and `automation install` prints `horloge installée` *(clock installed)* after kickstarting the loaded agent so the new version ticks right away, or bootstrapping it when it is not loaded.

`automation upgrade`, which ran `go install` on the latest release until v0.1.9, was removed in v0.2.0.

```bash
automation version
```

`automation version` prints the version that runs — `v0.1.3` for a release, the pseudo-version of a build from a checkout (`v0.1.3-0.2026…`, `+dirty` when the tree had uncommitted changes), or `développement (<commit>)` *(development)* for a build Go stamped no version into. It is the first thing to check when a changelog announces a feature the binary does not seem to have.


Next: [Create your first automation](/automations/get-started/first-automation/).

---

*Source of truth: `internal/cli/install.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `examples/launchd/io.github.joyearnaud.automations.plist`, `README.md`.*
