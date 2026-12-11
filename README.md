# automations

`automation` keeps a TOML registry of prompts and shell commands and runs them on a schedule through one `launchd` agent: a tick every minute decides what is due, catches up after sleep, and leaves a report per run. A terminal interface and text subcommands read and write the same registry and state.

## Requirements

- macOS (`launchd`, notifications through `osascript`)
- Go 1.27.1 or later (matching `go.mod`), to install
- [`pi`](https://github.com/earendil-works/pi) or [`ante`](https://github.com/AntigmaLabs/ante), only to run prompt automations

## Install

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

`go install` puts the binary in `$(go env GOPATH)/bin` (`~/go/bin` by default), which macOS omits from `PATH` by default — add that `export` line to `~/.zshrc`, then check with `automation help`.

## Quick start

1. Copy the launchd agent and adapt it: launchd expands neither `~` nor `$HOME`, so every path is absolute. Replace each `/Users/your-name` with your home directory, check the binary's path and make `PATH` reach your agents.

   ```bash
   mkdir -p ~/Library/LaunchAgents
   curl -fsSL -o ~/Library/LaunchAgents/fr.arnaudjoye.automations.plist \
     https://raw.githubusercontent.com/joyearnaud/automations/main/examples/launchd/fr.arnaudjoye.automations.plist
   ```

2. Load the clock: the plist must be in place first; otherwise the command exits 1 and says so.

   ```bash
   automation install
   ```

3. Create the first automation: run `automation` and press `n`, or drop a TOML file in `~/.config/automations/`, starting from one of `examples/status.toml`, `examples/inventory.toml`, and `examples/backup.toml` (copy the file, read its schedule and its folder).

   ```bash
   automation
   ```

   A key the registry does not know — a misspelt one — makes the file invalid; `automation list` names the file and the key.

4. Watch it: list the registry or trigger a run on demand.

   ```bash
   automation list
   automation run <slug>
   ```

## Documentation

Full documentation lives at <https://joyearnaud.github.io/automations/>: getting started, concepts, guides, reference (commands and exit codes), troubleshooting, and changelog.

The tool's messages are in French; the documentation translates every label it shows.

`automation help` prints the commands.

## Repository layout

```text
cmd/automation/                        CLI and terminal interface entry point
cmd/tui-snapshot/                      renders the interface for the documentation's captures
internal/                              registry, schedule, runner, state, notifications, CLI, and TUI
examples/
  status.toml                          weekday shell command example
  inventory.toml                       weekly prompt example (pi)
  backup.toml                          nightly shell command with a precheck
  launchd/
    fr.arnaudjoye.automations.plist    launchd agent template
docs/                                  Astro Starlight documentation site
```

## License

Apache-2.0 — see [LICENSE](LICENSE).
