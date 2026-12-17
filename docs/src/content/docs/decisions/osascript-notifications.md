---
title: Notifications through a compiled helper app
description: Why scheduled-run macOS notifications go through a small Swift helper app built by install (with /usr/bin/osascript as fallback), a 10-second guard delay, and how clicking a banner opens the default terminal.
sidebar:
  order: 5
---

## Decision

Post macOS desktop notifications for scheduled runs through a small **Swift helper app** (`AutomationNotifier.app`, bundle name **Automation**, identifier `io.github.joyearnaud.automations.notifier`) that `automation install` compiles under the state root with `swiftc`, ad-hoc signs with `codesign`, and registers with LaunchServices (`lsregister -f`).

The helper is launched through LaunchServices (`open -W -a <app> --args <status-file> <message> <title> <subtitle>`), asks macOS for notification permission, schedules the banner through `UNUserNotificationCenter`, writes `ok` or the refusal to the status file, and quits. macOS attributes the banner to the app under its own name, and clicking it — or its **Show** *(Afficher)* button — launches the helper with no argument; its `UNUserNotificationCenterDelegate` then opens `open-automation.command` next to the app, which the application associated with `.command` files — the default terminal, `Terminal.app` unless changed to Ghostty or iTerm — runs to open `automation`. `internal/notify/helper.go` keeps a **10-second guard delay** (`DefaultTimeout = 10s`), process-group cleanup, and rune-safe truncation.

`/usr/bin/osascript` remains the fallback notifier whenever the helper is absent or could not be built (no `swiftc`, failed compilation): it posts the same banner with `display notification ... with title ... subtitle ... sound name "default"`, and `automation install` warns rather than failing. Clicking its banner opens **Script Editor** on its file-opening panel.

## Alternative considered: an AppleScript applet compiled by osacompile

An AppleScript applet compiled by `automation install` with `osacompile` was the first design: no compiler toolchain needed, and `osacompile` ships with macOS. It was rejected after testing on macOS 26.3.1:

- `display notification` inside an applet is silently dropped. `usernoted` logs `Denying message 3/7 from connection <LegacyConnection identifier: ...>` and no notification is ever delivered, whether the applet is launched directly, through `open`, ad-hoc signed, or given a bundle identifier.
- Running the applet through `osascript <app> args` does deliver a banner, but macOS attributes it to **Script Editor**, so a click opens Script Editor, not the applet.
- The applet binary run directly does not execute its `on run` handler with arguments, so a helper invocation through `--args` cannot work either.

A compiled Mach-O app launched through LaunchServices, by contrast, is validated by `usernoted` (it needs its bundle in place, its `Info.plist`, an ad-hoc signature, and `lsregister -f`), gets its own notification identity, and receives notification clicks in its delegate.

## Alternative considered: an ad-hoc-signed `.app` bundle compiled into the Go build

Bundling a prebuilt `.app` helper in the Go module was rejected: it adds a second artifact alongside the Go binary, complicates `go install github.com/joyearnaud/automations/cmd/automation@latest`, and requires Apple signing/notarization infrastructure to keep a stable identity. Compiling the helper on the user's machine avoids the artifact and the Go-build dependency; the ad-hoc signature is enough for macOS to validate the client and prompt for permission.

## Guardrails built around the notifier

Calling a system UI service from a background scheduler must never stall or fail a scheduled job. `internal/notify` and `internal/runner/notify.go` enforce four safeguards:

1. **10-second guard delay with process-group kill:** `OsaScript.Notify` and `Helper.Notify` bound each call to `DefaultTimeout = 10s`, start the notifier in its own process group (`SysProcAttr{Setpgid: true}`), send `SIGKILL` to `-pid` on timeout, and set `cmd.WaitDelay = time.Second` so a stuck child holding output pipes cannot hang a run or a minute tick.
2. **Non-fatal errors:** a failed or timed-out notification writes one line (`<slug>: notification impossible (<detail>)`) to `launchd.log` and never changes a run's outcome or makes `automation tick` exit non-zero. With the helper, a missing permission or a scheduling error is written by the helper to its status file and surfaces as `notificateur a échoué (...)`.
3. **Detached contexts:** Start and End notifications run on `context.WithoutCancel(ctx)` — Start before `timeout_minutes` begins (so notification latency never consumes the agent's budget), and End after `FinishRun` (so interrupting a run with `ctrl+c` still delivers the interruption banner).
4. **Rune-safe sanitization and escaping:** `\n`, `\r`, and `\t` are replaced with spaces; titles and subtitles are cut at 80 runes and messages at 200 runes with `…`. The helper receives the three texts as arguments (no escaping needed); the osascript fallback escapes `\` and `"` for AppleScript after clipping, so truncation can never split an escape sequence.

## Accepted trade-offs

- Banners appear under **Automation** in **System Settings → Notifications** (under **Script Editor** (`« Éditeur de script »`) with the osascript fallback); users who want notifications to stay on screen until dismissed switch the app's style to **Alerts** *(Alertes)*. The helper's notification permission is granted once, separately from Script Editor's.
- Clicking a banner — or its **Show** *(Afficher)* button — launches the helper, which opens `open-automation.command` in the application macOS associates with `.command` files (the default terminal, `Terminal.app` unless changed, for example to Ghostty via Finder's **Get Info → Open with → Change All**). With Ghostty as handler, the helper creates a new window through Ghostty's scripting dictionary running the `automation` binary directly, avoiding Ghostty's per-execution confirmation for `.command` scripts. The terminal runs `automation`, the interface where the detail is read. Under the osascript fallback, a click activates **Script Editor** on its file-opening panel: nothing is to be picked there; `automation notify` says so after its checks.
- The helper embeds the absolute path of the `automation` binary in `open-automation.command`; reinstalling after moving the binary rebuilds it.
- Notifications are intentionally restricted to scheduled runs (start, end, missed slot); manual runs and `skipped_precheck` runs stay silent.
- **Building the helper needs `swiftc`** (Xcode Command Line Tools). Without it, or when the build fails, `automation install` warns (`notificateur indisponible (...)`) and notifications keep going through `osascript`. `codesign` and `lsregister` ship with macOS.
- **Notification permission:** **Automation** must be allowed under System Settings → Notifications (macOS may prompt the first time the helper asks). With the osascript fallback, macOS never asks for Script Editor since macOS 15 Sequoia: while Script Editor is not allowed, the banner never appears and `osascript` still exits `0`; the user allows it once from Script Editor itself or from System Settings → Notifications.
- **Focus modes apply to them:** a Focus *(Concentration)* mode that does not list **Automation** (or Script Editor with the fallback) delivers the banners without banner or sound, to Notification Center's history only — a mode kept on permanently gives no sign of it. The user adds the app to the allowed apps of every mode kept on.

Both silencings leave no trace in `launchd.log`, so `automation notify` posts one test banner and prints the checks for the notifier that runs.

---

*Source of truth: `internal/notify/notify.go`, `internal/notify/helper.go`, `internal/cli/install.go`, `internal/runner/notify.go`, `internal/runner/runner.go`, `internal/runner/tick.go`.*
