---
title: Notifications through osascript
description: Why scheduled-run macOS notifications use /usr/bin/osascript with a 10-second guard delay instead of an ad-hoc-signed notification app bundle.
sidebar:
  order: 5
---

## Decision

Post macOS desktop notifications for scheduled runs through **`/usr/bin/osascript`** (`display notification ... with title ... subtitle ... sound name "default"`), wrapped in `internal/notify` with a **10-second guard delay** (`DefaultTimeout = 10s`), process-group cleanup, and rune-safe truncation and escaping.

## Alternative considered: an ad-hoc-signed `.app` bundle

A common alternative on macOS is shipping a small helper `.app` bundle calling `UNUserNotificationCenter` to display a custom app name and icon (or to support click-to-open actions).

That alternative was rejected for `automation`:

- **No identity advantage without paid Developer ID signing:** on modern macOS, a notification helper signed only with an ad-hoc signature is still attributed to **Script Editor** (`« Éditeur de script »`) by Notification Center — the exact same identity `/usr/bin/osascript` already gets for free.
- **Extra build, distribution, and signing overhead:** bundling an `.app` helper adds a second artifact alongside the Go binary, complicates `go install github.com/joyearnaud/automations/cmd/automation@latest`, and requires Apple signing/notarization infrastructure just to customize a banner icon.

`/usr/bin/osascript` ships with every macOS installation, requires zero extra binaries or signing certificates, and works cleanly from both `launchd` jobs and foreground commands.

## Guardrails built around `osascript`

Calling a system UI service from a background scheduler must never stall or fail a scheduled job. `internal/notify/notify.go` and `internal/runner/notify.go` enforce four safeguards:

1. **10-second guard delay with process-group kill:** `OsaScript.Notify` bounds each call to `DefaultTimeout = 10s`, starts `osascript` in its own process group (`SysProcAttr{Setpgid: true}`), sends `SIGKILL` to `-pid` on timeout, and sets `cmd.WaitDelay = time.Second` so a stuck child holding output pipes cannot hang a run or a minute tick.
2. **Non-fatal errors:** a failed or timed-out notification writes one line (`<slug>: notification impossible (<detail>)`) to `launchd.log` and never changes a run's outcome or makes `automation tick` exit non-zero.
3. **Detached contexts:** Start and End notifications run on `context.WithoutCancel(ctx)` — Start before `timeout_minutes` begins (so notification latency never consumes the agent's budget), and End after `FinishRun` (so interrupting a run with `ctrl+c` still delivers the interruption banner).
4. **Rune-safe sanitization and escaping:** `\n`, `\r`, and `\t` are replaced with spaces; titles and subtitles are cut at 80 runes and messages at 200 runes with `…` **before** escaping `\` and `"` for AppleScript, so truncation can never split an escape sequence.

## Accepted trade-offs

- Banners appear under **Script Editor** (`« Éditeur de script »`) in **System Settings → Notifications**; users who want notifications to stay on screen until dismissed switch Script Editor's style to **Alerts** *(Alertes)*.
- Clicking a banner — or its **Show** *(Afficher)* button — activates **Script Editor**, the app the banner is attributed to. Launched without a document, Script Editor opens its file-opening panel: nothing is to be picked there, the panel is simply closed. A click never opens `rapport.md`; open `automation` or run `automation report <slug>` instead. `automation notify` says so after its checks.
- Notifications are intentionally restricted to scheduled runs (start, end, missed slot); manual runs and `skipped_precheck` runs stay silent.
- **A permission macOS never asks for:** since macOS 15 Sequoia, macOS does not prompt for the notifications `osascript` sends as Script Editor. While Script Editor is not allowed to notify, the banner never appears and `osascript` still exits `0`. The user allows it once, from Script Editor itself or from System Settings → Notifications.
- **Focus modes apply to them:** a Focus *(Concentration)* mode that does not list Script Editor delivers the banners without banner or sound, to Notification Center's history only — a mode kept on permanently gives no sign of it. The user adds Script Editor to the allowed apps of every mode kept on.

Both silencings leave no trace in `launchd.log`, so `automation notify` posts one test banner and prints the two checks. A helper `.app` bundle would not remove them, only move them to its own name: it would need the same allowances, under another identity.

---

*Source of truth: `internal/notify/notify.go`, `internal/runner/notify.go`, `internal/runner/runner.go`, `internal/runner/tick.go`.*
