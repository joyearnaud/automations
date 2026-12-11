---
title: Install
description: Install the automation binary, generate and load the launchd minute clock, or unload it.
sidebar:
  order: 2
---

Installing `automation` takes three steps: installing the Go binary, adding Go's `bin` directory to your `PATH`, and loading the `launchd` agent that ticks once a minute.

## 1. Install the binary

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
```

## 2. Add Go's `bin` directory to your `PATH`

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
3. Loads the agent with `launchctl bootstrap gui/<uid> ~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`.
4. If the agent is already loaded (`launchctl` reports `already` or `: 5: `), restarts it with `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` so the current binary runs right away.

> **Do not run `go run ./cmd/automation install`:** the generated plist would record Go's ephemeral build binary in `ProgramArguments[0]`, and because `automation install` never overwrites an existing plist, running `automation install` later from the installed binary will not repair it.

On success it prints `horloge installée` *(clock installed)* and exits `0`. If `launchctl` refuses `bootstrap` (or refuses the fallback `kickstart`), it prints the `launchctl` error prefixed with `chargement de l'horloge refusé par launchctl (...)` and exits `1`.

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

Next: [Create your first automation](/automations/get-started/first-automation/).

---

*Source of truth: `internal/cli/install.go`, `examples/launchd/io.github.joyearnaud.automations.plist`, `README.md`.*
