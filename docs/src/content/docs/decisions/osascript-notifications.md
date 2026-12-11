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
- Clicking a banner does not open `rapport.md` in a terminal; open `automation` or run `automation report <slug>` instead.
- Notifications are intentionally restricted to scheduled runs (start, end, missed slot); manual runs and `skipped_precheck` runs stay silent.

---

*Source of truth: `internal/notify/notify.go`, `internal/runner/notify.go`, `internal/runner/runner.go`, `internal/runner/tick.go`.*
