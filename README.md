# automations

`automation` keeps a TOML registry of prompts and shell commands and runs them on a schedule through one `launchd` agent: a tick every minute decides what is due, catches up after sleep, prevents macOS sleep while running (`caffeinate`), and leaves a report per run. A terminal interface and text subcommands read and write the same registry and state.

## Requirements

- macOS (`launchd`, notifications through a small `Automation` helper app built by `automation install` with `osascript` as fallback, sleep prevention through `caffeinate`, and closed-lid battery checks through `pmset`/`ioreg` — all built in). On laptops, `caffeinate = true` (default) keeps runs awake on AC or while open, and defers scheduled launches while the lid is closed on battery so `grace_minutes` catches up at next wake.
- Go 1.27.1 or later (matching `go.mod`), only when installing or updating with `go install` — the Homebrew formula ships prebuilt binaries
- [`pi`](https://github.com/earendil-works/pi) or [`ante`](https://github.com/AntigmaLabs/ante), only to run prompt automations

## Install

With Homebrew (prebuilt binary, no Go toolchain):

```bash
brew tap joyearnaud/tap
brew install joyearnaud/tap/automation
```

Homebrew 6 and later require tap trust; installing the fully qualified name trusts only that formula. Or with Go:

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

`go install` puts the binary in `$(go env GOPATH)/bin` (`~/go/bin` by default), which macOS omits from `PATH` by default — add that `export` line to `~/.zshrc`, then check with `automation help`.

## Update

A Homebrew install updates with the usual `brew upgrade`; the plist points at the Homebrew link, so the next tick runs the new binary. With a `go install` build, run `go install github.com/joyearnaud/automations/cmd/automation@latest` again, then `automation install` to relaunch the clock. `automation version` prints the version that runs.

## Quick start

1. Load the clock: if `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` does not exist yet, `automation install` generates it automatically (capturing the binary path, state log path, and your current shell `PATH`) without overwriting an existing plist.

   ```bash
   automation install
   ```

2. Create the first automation: run `automation` and press `n`, or drop a TOML file in `~/.config/automations/`, starting from one of `examples/status.toml`, `examples/inventory.toml`, and `examples/backup.toml` (copy the file, read its schedule and its folder).

   ```bash
   automation
   ```

   A key the registry does not know — a misspelt one — makes the file invalid; `automation list` names the file and the key.

3. Watch it: list the registry or trigger a run on demand.

   ```bash
   automation list
   automation run <slug>
   ```

   Every claimed run leaves its report in `report.md` under `~/.local/state/automations/<slug>/runs/` (a run recorded before the rename keeps its `rapport.md` readable for one minor version); `automation report <slug>` prints the latest one. Scheduled runs post a macOS notification when they start and end; clicking a banner opens the default terminal on `automation` — a new Ghostty window without its confirmation prompt when Ghostty handles `.command` files — and `automation notify` sends a test banner and says what to check if none appears.

## Language

The binary speaks French or English, chosen once per process. First supported value wins:

1. `lang = "fr"` (or `"en"`) in `~/.config/automations/preferences.toml`. The file is optional: a missing file, a missing key, an unknown value or an unreadable or unparsable file falls through with no error. It lives in the registry folder (`AUTOMATIONS_CONFIG_DIR` moves it too) and is never read as an automation.
2. `AUTOMATION_LANG=fr` or `AUTOMATION_LANG=en` — for a `launchd` plist or a wrapper script; an unsupported value is ignored.
3. The system language: the first of `LANG`, `LC_ALL` or `LC_MESSAGES` that names a supported language, then the macOS `AppleLanguages` preference. The same order for every command, `tick` and `execute` included.
4. English.

To force French, create the file with one line:

```toml
# ~/.config/automations/preferences.toml
lang = "fr"
```

Every message follows it — TUI labels, inline help, CLI usage and table headers, errors, `launchd.log` lines and macOS notification banners. Machine-facing interfaces (subcommands, TOML keys, environment variables, status and trigger codes) stay English.

## Documentation

Full documentation lives at <https://joyearnaud.github.io/automations/>: getting started, concepts, guides, reference (commands and exit codes), troubleshooting, and changelog. The site is English at the root and French under [/automations/fr/](https://joyearnaud.github.io/automations/fr/); a page not translated yet falls back to English with a notice. `automation help` prints the commands.

## Development

Run `scripts/verify` before pushing: it runs the Go and docs gates and stops at the first failure. `git config core.hooksPath .githooks` (once per clone) makes the `pre-push` hook run it on every push.

## Repository layout

```text
cmd/automation/                        CLI and terminal interface entry point
cmd/tui-snapshot/                      renders the interface for the documentation's captures
internal/                              registry, schedule, runner, state, power, notifications, CLI, and TUI
examples/
  status.toml                          weekday shell command example
  inventory.toml                       weekly prompt example (pi)
  backup.toml                          nightly shell command with a precheck
  launchd/
    io.github.joyearnaud.automations.plist  launchd agent reference template
docs/                                  Astro Starlight documentation site
scripts/verify                        Go and docs gates, stops at the first failure
.githooks/pre-push                    runs scripts/verify before a push (see Development)
```

## License

Apache-2.0 — see [LICENSE](LICENSE).
