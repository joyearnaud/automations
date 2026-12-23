---
title: Notifications
description: The three scheduled-run macOS notifications, exact English and French messages, delivery through the Automation helper app (with osascript as fallback), click-to-open-terminal, truncation, the Focus and notification permissions that silence banners, and automation notify.
sidebar:
  order: 6
---

Scheduled runs post macOS desktop notifications through the **Automation** helper app that `automation install` builds, so you know when an unattended run starts, how it ended, or when a slot was missed while the Mac was away — and clicking a banner opens the default terminal on `automation`.

## What notifies — and what stays silent

Notifications are posted **only for scheduled runs** (`trigger = "schedule"`). The following never post a banner:

- **Manual runs** — `automation run <slug>`, `automation execute <slug>` (without `--trigger schedule`), and pressing `r` in the TUI (the TUI constructs a bare `Runner` with `notifier = nil`).
- **Precheck skips (`skipped_precheck`)** — when a precheck returns non-zero or times out, nothing started, so neither a Start nor an End banner is sent.
- **Dead-PID reconciliations** — when `Reconcile` rewrites an orphaned `running` entry to `interrupted (dead pid)` (French `interrompue (pid mort)`), it only updates `meta.json` and sends no notification.

## The three notification events

Every banner carries three fields: **Title** (always the automation's `name`), **Subtitle** (the event), and **Message** (the detail). The strings follow the active language — English or French — the same one the rest of the tool speaks (`preferences.toml`'s `lang`, `AUTOMATION_LANG`, the Mac's language).

### 1. Start (`startedNotification`)

Posted immediately before the agent timeout starts (so notification latency never counts against `timeout_minutes`):

- **Title**: `<name>`
- **Subtitle**: `run started at HH:MM` (French: `exécution lancée à HH:MM`, in the automation's timezone)
- **Message**: `<agent label> · at most <timeout_minutes> min` (French: `<agent label> · au plus <timeout_minutes> min`)
  - `<agent label>` is `shell command` (`commande shell`) for `command`, `pi agent` (`agent pi`) for `pi`, or `ante agent` (`agent ante`) for `ante` (with ` (<model>)` appended when `model` is set).

### 2. End (`finishedNotification`)

Posted after `FinishRun` for any launched run that reached `completed`, `failed`, `timeout`, or `interrupted` (even if cancelled with `ctrl+c`, because it posts on `context.WithoutCancel(ctx)`):

- **Title**: `<name>`
- **Subtitle**: `<glyph> <status label>`, followed by ` · <duration>` when `duration_seconds > 0`
  - Examples: `✓ completed · 4 min` (French `✓ réussie · 4 min`), `✗ failed · 12 s` (French `✗ échec · 12 s`), `⏱ timed out · 1 h` (French `⏱ délai dépassé · 1 h`), `⚠ interrupted · 2 min` (French `⚠ interrompue · 2 min`).
- **Message**:
  - The first non-empty trimmed line of `report.md` (the verdict line), if present.
  - Otherwise `m.Error` (such as `empty report` or `exit code 1`; French `rapport vide`, `code de sortie 1`).
  - If both exist (a partial report and an error), `<first line> — <m.Error>`.

### 3. Missed (`missedNotification`)

Posted by `tickAutomation` when a due slot is past `grace_minutes + 1 minute` and recorded as `missed`:

- **Title**: `<name>`
- **Subtitle**: `⊘ missed slot` (French: `⊘ créneau manqué`)
- **Message**: `scheduled on 12/03 at 09:00 · <late> late` — month/day in English (`MM/DD`), the date of the missed slot — plus `, catch-up window <grace>` when `grace_minutes > 0` (omitted when `grace_minutes = 0`). In French: `prévue le 03/12 à 09:00 · <late> de retard` (day/month, `DD/MM`), plus `, délai de rattrapage <grace>`.

## Delivery through the notifier app

`automation install` builds two files under the state root (`~/.local/state/automations/`, or `AUTOMATIONS_STATE_DIR`):

- `AutomationNotifier.app` — a small Swift app compiled with `swiftc`, ad-hoc signed with `codesign`, registered with LaunchServices (`lsregister -f`), bundle name **Automation**, identifier `io.github.joyearnaud.automations.notifier`, executable `Contents/MacOS/AutomationNotifier`.
- `open-automation.command` — a tiny executable shell script that runs the installed `automation` binary.

`notify.Helper` launches the app through LaunchServices (`open -W -a <app> --args <status-file> <message> <title> <subtitle>`). The app asks macOS for notification permission, schedules the banner with `UNUserNotificationCenter`, writes `ok` or the refusal to the status file, and quits; Notify reads that file and reports a refusal as an error. macOS attributes the banner to **Automation** instead of Script Editor. Clicking the banner — or its **Show** *(Afficher)* button — launches the app with no argument; its notification delegate opens `open-automation.command`; macOS runs `.command` files with the application associated with them, which is the default terminal (`Terminal.app` unless you changed the association, for example to Ghostty or iTerm in Finder's **Get Info → Open with → Change All**). When that handler is **Ghostty**, the helper asks Ghostty's scripting dictionary for a new window running the `automation` binary directly, so Ghostty's confirmation before executing a `.command` script never appears. The terminal opens on `automation`, the interface where the run's detail is read.

When `AutomationNotifier.app` is absent — an install that predates it, one without `swiftc`, or one whose build step failed — `notify.OsaScript` is used instead and runs:

```text
/usr/bin/osascript -e 'display notification "<message>" with title "<title>" subtitle "<subtitle>" sound name "default"'
```

(omitting the `subtitle` clause if empty). macOS then attributes the banner to **Script Editor**, and a click opens that app on its file-opening panel. `automation install` prints `notifier installed: <path>` (French `notificateur installé : <path>`) when the helper was built, or a `notifier unavailable (...)` warning on stderr (French `notificateur indisponible (...)`) when it was not; the clock still installs in that case.

Guardrails built into `internal/notify`:
- **10-second guard delay (`DefaultTimeout = 10s`)**: `open` or `osascript` runs in its own process group (`SysProcAttr{Setpgid: true}`). If it hangs past 10 seconds, `SIGKILL` is sent to `-pid` (with `WaitDelay = 1s`), so a stuck Notification Center never stalls a run or a minute tick.
- **Rune truncation and sanitization**: line breaks (`\n`, `\r`) and tabs (`\t`) are replaced with spaces. **Title and subtitle are cut at 80 runes** (`maxTitle = 80`) and **message at 200 runes** (`maxMessage = 200`), appending `…` to a cut text.
- **Non-fatal failures**: a failed notification never changes a run's outcome or makes `tick` exit non-zero. The runner logs one line to `launchd.log`:

  ```text
  <slug>: notification failed (<detail>)
  ```

  *(French: "`<slug>`: notification impossible (`<detail>`)".)* Depending on the failure, `<detail>` is `notifier: guard delay of 10 s exceeded` (French `notificateur: délai de garde de 10 s dépassé`), `notifier: call cancelled (...)` (`notificateur: appel annulé (...)`), or `notifier failed (...)` (`notificateur a échoué (...)`) — with `osascript: …` and `osascript failed (...)` (French `osascript a échoué (...)`) when the fallback notifier runs.

## When no banner ever appears

`osascript` and the helper exit `0` whether macOS shows the banner or silences it, so neither `launchd.log` nor the run's outcome records a muted notification. Two macOS settings silence every banner this way:

1. **A Focus mode is on** *(Concentration)*. The active mode delivers a notification from an app it does not allow **without banner or sound**: it only sits in Notification Center's history. A mode left on for months gives no sign of it — the apps it allows keep notifying. Fix: in **System Settings → Focus → `<mode>`**, add **Automation** (or **Script Editor** *(Éditeur de script)* when the osascript fallback runs) to the allowed apps, or turn the mode off.
2. **The sending app was never allowed to notify.** **Automation** must be allowed under **System Settings → Notifications** (macOS may ask the first time the helper asks). For the osascript fallback, since macOS 15 Sequoia a notification sent by `osascript` is dropped — it never reaches Notification Center — until **Script Editor** is allowed, and macOS never prompts for it: open **Script Editor**, run `display notification "Bonjour"` once, accept the prompt.

Run `automation notify` right after `automation install`: it posts a test banner the way a scheduled run does, then prints these checks. The two cases are told apart in Notification Center (click the clock in the menu bar): the notification muted by a Focus mode is listed there, the one from an unauthorized Script Editor is not.

## Letting banners through on macOS

With the helper installed, banners are attributed to **Automation** (`AutomationNotifier.app`); with the osascript fallback they are attributed to **Script Editor** (`« Éditeur de script »` on French macOS).

1. Check the two silencings above with `automation notify`.
2. Open **System Settings → Notifications → Automation** *(Réglages Système → Notifications → Automation)* and make sure notifications are allowed (or **Script Editor** in the fallback case).
3. Choose **Alerts** *(Alertes)* instead of **Banners** if you want notifications to stay on screen until dismissed.
4. Open **System Settings → Focus** *(Concentration)*: every mode you keep on must list **Automation** (or **Script Editor**) among its allowed apps.

Clicking a banner — or its **Show** *(Afficher)* button — opens the default terminal, the application macOS associates with `.command` files, running `automation`. Under the osascript fallback it brings **Script Editor** to the front on its file-opening panel instead: nothing is to be picked there, close the panel and open `automation` or run `automation report <slug>`.

---

*Source of truth: `internal/notify/notify.go`, `internal/runner/notify.go`, `internal/runner/runner.go`, `internal/runner/tick.go`, `internal/cli/notify.go`.*
