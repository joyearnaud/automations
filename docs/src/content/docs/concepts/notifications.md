---
title: Notifications
description: The three scheduled-run macOS notifications, exact French messages and English translations, /usr/bin/osascript delivery, truncation, and System Settings notes.
sidebar:
  order: 6
---

Scheduled runs post macOS desktop notifications through `/usr/bin/osascript` so you know when an unattended run starts, how it ended, or when a slot was missed while the Mac was away.

## What notifies — and what stays silent

Notifications are posted **only for scheduled runs** (`trigger = "schedule"`). The following never post a banner:

- **Manual runs** — `automation run <slug>`, `automation execute <slug>` (without `--trigger schedule`), and pressing `r` in the TUI (the TUI constructs a bare `Runner` with `notifier = nil`).
- **Precheck skips (`skipped_precheck`)** — when a precheck returns non-zero or times out, nothing started, so neither a Start nor an End banner is sent.
- **Dead-PID reconciliations** — when `Reconcile` rewrites an orphaned `running` entry to `interrupted (pid mort)`, it only updates `meta.json` and sends no notification.

## The three notification events

Every banner carries three fields: **Title** (always the automation's `name`), **Subtitle** (the event), and **Message** (the detail). All strings printed by the tool are in French.

### 1. Start (`startedNotification`)

Posted immediately before the agent timeout starts (so notification latency never counts against `timeout_minutes`):

- **Title**: `<name>`
- **Subtitle**: `exécution lancée à HH:MM` *(English: "run started at HH:MM", in the automation's timezone)*
- **Message**: `<agent label> · au plus <timeout_minutes> min` *(English: "`<agent label>` · at most `<timeout_minutes>` min")*
  - `<agent label>` is `commande shell` for `command`, `agent pi` for `pi`, or `agent ante` for `ante` (with ` (<model>)` appended when `model` is set).

### 2. End (`finishedNotification`)

Posted after `FinishRun` for any launched run that reached `completed`, `failed`, `timeout`, or `interrupted` (even if cancelled with `ctrl+c`, because it posts on `context.WithoutCancel(ctx)`):

- **Title**: `<name>`
- **Subtitle**: `<glyph> <status label>`, followed by ` · <duration>` when `duration_seconds > 0`
  - Examples: `✓ réussie · 4 min` *(completed · 4 min)*, `✗ échec · 12 s` *(failed · 12 s)*, `⏱ délai dépassé · 1 h` *(timed out · 1 h)*, `⚠ interrompue · 2 min` *(interrupted · 2 min)*.
- **Message**:
  - The first non-empty trimmed line of `rapport.md` (the verdict line), if present.
  - Otherwise `m.Error` (such as `rapport vide` or `code de sortie 1`).
  - If both exist (a partial report and an error), `<first line> — <m.Error>`.

### 3. Missed (`missedNotification`)

Posted by `tickAutomation` when a due slot is past `grace_minutes + 1 minute` and recorded as `missed`:

- **Title**: `<name>`
- **Subtitle**: `⊘ créneau manqué` *(English: "missed slot")*
- **Message**: `prévue le DD/MM à HH:MM · <late> de retard` *(English: "scheduled on DD/MM at HH:MM · `<late>` late")*, plus `, délai de rattrapage <grace>` *(English: ", catch-up window `<grace>`")* when `grace_minutes > 0` (omitted when `grace_minutes = 0`).

## Delivery via `/usr/bin/osascript`

`notify.OsaScript` runs:

```text
/usr/bin/osascript -e 'display notification "<message>" with title "<title>" subtitle "<subtitle>" sound name "default"'
```

(omitting the `subtitle` clause if empty).

Guardrails built into `internal/notify/notify.go`:

- **10-second guard delay (`DefaultTimeout = 10s`)**: `osascript` runs in its own process group (`SysProcAttr{Setpgid: true}`). If it hangs past 10 seconds, `SIGKILL` is sent to `-pid` (with `WaitDelay = 1s`), so a stuck Notification Center never stalls a run or a minute tick.
- **Rune truncation and sanitization**: line breaks (`\n`, `\r`) and tabs (`\t`) are replaced with spaces. **Title and subtitle are cut at 80 runes** (`maxTitle = 80`) and **message at 200 runes** (`maxMessage = 200`), appending `…` **before** escaping `\` and `"` so truncation never splits an escape sequence.
- **Non-fatal failures**: a failed notification never changes a run's outcome or makes `tick` exit non-zero. The runner logs one line to `launchd.log`:

  ```text
  <slug>: notification impossible (<detail>)
  ```

  *(English: "`<slug>`: notification failed (`<detail>`)".)* Depending on the failure, `<detail>` is `osascript: délai de garde de 10 s dépassé` *(guard delay of 10 s exceeded)*, `osascript: appel annulé (...)`, or `osascript a échoué (...)`.

## macOS System Settings (`« Éditeur de script »` / Script Editor)

Because banners are posted by `/usr/bin/osascript`, macOS attributes them to **Script Editor** (`« Éditeur de script »` on French macOS).

If notifications do not appear or dismiss too quickly:

1. Open **System Settings → Notifications → Script Editor** *(Réglages Système → Notifications → Éditeur de script)*.
2. Make sure notifications are allowed.
3. Choose **Alerts** *(Alertes)* instead of **Banners** if you want notifications to stay on screen until dismissed.
4. Check whether an active **Focus** *(Concentration)* mode is suppressing Script Editor notifications.

---

*Source of truth: `internal/notify/notify.go`, `internal/runner/notify.go`, `internal/runner/runner.go`, `internal/runner/tick.go`.*
