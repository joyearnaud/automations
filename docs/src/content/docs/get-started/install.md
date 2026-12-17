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

```bash
automation upgrade
```

`automation upgrade` installs the latest published release over the running binary and relaunches the clock:

1. On a Homebrew-managed binary it refuses before querying `go`: it prints `automation est installé par Homebrew : lancez « brew upgrade automation »` *(installed by Homebrew: run brew upgrade automation)* on stderr and exits `1`. Update a Homebrew install with `brew upgrade automation` instead; the plist keeps pointing at the Homebrew-linked path, so the next tick runs the new binary.
2. It asks the `go` tool which version `@latest` resolves to (`go list -m -json github.com/joyearnaud/automations@latest`). Without a `go` tool on `PATH`, or without access to the Go module proxy, it exits `1` with `go introuvable dans le PATH (...)` *(go not found on `PATH`)* or `dernière version introuvable (...)` *(latest version not found)*.
3. When the running build is that version — build metadata such as `+dirty` does not count — it prints `automation déjà à jour (<version>)` *(already up to date)* and exits `0` without installing. A build newer than the latest release — one made from a checkout after the last tag — is kept as well: `automation <version> est plus récente que la dernière version publiée (<latest>) : mise à jour ignorée` *(newer than the latest published version: update ignored)*.
4. Otherwise it runs `go install github.com/joyearnaud/automations/cmd/automation@<latest>`, at the version it just read, and prints `automation mise à jour : <old> → <new>` *(updated)*. A refused install exits `1` with `mise à jour impossible (...)` *(update impossible)*.
5. When the binary you ran is not the file `go install` just wrote (where `go env GOBIN`, or the first `GOPATH` entry's `bin` folder, points), it warns on stderr: `attention : « <path> » n'est pas le binaire remplacé (« <path> ») : vérifie le PATH et ProgramArguments[0] du plist` *(warning: not the replaced binary — check `PATH` and the plist's `ProgramArguments[0]`)*.
6. It relaunches the clock with `launchctl kickstart -k`, so the new binary ticks right away: `horloge relancée` *(clock relaunched)*. An agent that is not loaded stays that way: `horloge non chargée : rien à relancer` *(clock not loaded: nothing to relaunch)*. A refusal exits `1` with `relance de l'horloge refusée par launchctl (...)` *(relaunch refused by launchctl)*.

The plist is never rewritten: `ProgramArguments[0]` keeps pointing at the same path, where `go install` put the new binary. The trade-offs behind this flow are recorded in [Updating through go install at the latest tag](/automations/decisions/go-install-upgrade/) and [Distributing through Homebrew](/automations/decisions/homebrew-distribution/).

```bash
automation version
```

`automation version` prints the version that runs — `v0.1.3` for a release, the pseudo-version of a build from a checkout (`v0.1.3-0.2026…`, `+dirty` when the tree had uncommitted changes), or `développement (<commit>)` *(development)* for a build Go stamped no version into. It is the first thing to check when a changelog announces a feature the binary does not seem to have.

Without the command, the two steps are `go install github.com/joyearnaud/automations/cmd/automation@latest` (the next tick, within a minute, runs the new binary) followed by `automation install`, which kickstarts the already-loaded agent.

Next: [Create your first automation](/automations/get-started/first-automation/).

---

*Source of truth: `internal/cli/install.go`, `internal/cli/upgrade.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `examples/launchd/io.github.joyearnaud.automations.plist`, `README.md`.*
