---
title: Install
description: Install the automation binary, adapt the launchd plist template, and load or unload the minute clock.
sidebar:
  order: 2
---

Installing `automation` takes three steps: installing the Go binary, adding Go's `bin` directory to your `PATH`, and copying and loading the `launchd` agent that ticks once a minute.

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

## 3. Copy and adapt the `launchd` plist

`automation install` does not generate a plist for you. Copy the template from `examples/launchd/fr.arnaudjoye.automations.plist` into `~/Library/LaunchAgents/`:

```bash
mkdir -p ~/Library/LaunchAgents
curl -fsSL -o ~/Library/LaunchAgents/fr.arnaudjoye.automations.plist \
  https://raw.githubusercontent.com/joyearnaud/automations/main/examples/launchd/fr.arnaudjoye.automations.plist
```

Open `~/Library/LaunchAgents/fr.arnaudjoye.automations.plist` and **replace every `/Users/your-name`** with your actual home directory. `launchd` expands neither `~` nor `$HOME`, so every path in the file must be absolute:

```xml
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
```

Check three things before loading:

- `ProgramArguments[0]` matches where `go install` placed `automation` (`$(go env GOPATH)/bin/automation`).
- `EnvironmentVariables.PATH` includes the directories holding your agents (`pi`, `ante`, or any command-line tools).
- `StandardOutPath` and `StandardErrorPath` point to your home directory under `.local/state/automations/launchd.log`.

## 4. Load the clock

```bash
automation install
```

What `automation install` does:

1. Verifies that `~/Library/LaunchAgents/fr.arnaudjoye.automations.plist` exists. If it is missing, the command exits `1` and refuses with:

   ```text
   plist « /Users/your-name/Library/LaunchAgents/fr.arnaudjoye.automations.plist » introuvable: recopier le modèle `examples/launchd/fr.arnaudjoye.automations.plist` dans `~/Library/LaunchAgents` en adaptant les chemins (launchd ne développe ni `~` ni `$HOME`), puis relancer `automation install`
   ```

   *(English: "plist `<path>` not found: copy the template `examples/launchd/fr.arnaudjoye.automations.plist` into `~/Library/LaunchAgents`, adapting the paths (launchd expands neither `~` nor `$HOME`), then run `automation install` again".)*
2. Creates the state root directory (`~/.local/state/automations`, or `AUTOMATIONS_STATE_DIR`) if it does not exist yet so `tick.state` and `launchd.log` can be written.
3. Loads the agent with `launchctl bootstrap gui/<uid> ~/Library/LaunchAgents/fr.arnaudjoye.automations.plist`.
4. If the agent is already loaded (`launchctl` reports `already` or `: 5: `), restarts it with `launchctl kickstart -k gui/<uid>/fr.arnaudjoye.automations` so the current binary runs right away.

On success it prints `horloge installée` *(clock installed)* and exits `0`. If `launchctl` refuses `bootstrap` (or refuses the fallback `kickstart`), it prints the `launchctl` error prefixed with `chargement de l'horloge refusé par launchctl (...)` and exits `1`.

## 5. Unload the clock

To stop the minute clock:

```bash
automation uninstall
```

This runs `launchctl bootout gui/<uid>/fr.arnaudjoye.automations`:

- Prints `horloge désinstallée` *(clock uninstalled)* and exits `0` when the agent was loaded.
- Prints `horloge déjà absente` *(clock already absent)* and exits `0` when the service was not loaded (`could not find service`), so the command is safe to repeat.
- Exits `1` with `déchargement de l'horloge refusé par launchctl (...)` if `launchctl` refuses for another reason.

`automation uninstall` only unloads the `launchd` job. It keeps the plist file, your TOML registry (`~/.config/automations/`), and all run state and reports (`~/.local/state/automations/`) intact.

Next: [Create your first automation](/automations/get-started/first-automation/).

---

*Source of truth: `internal/cli/install.go`, `examples/launchd/fr.arnaudjoye.automations.plist`, `README.md`.*
