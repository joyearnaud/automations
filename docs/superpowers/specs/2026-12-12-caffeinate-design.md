# Design: Sleep Prevention (`caffeinate`), Closed-Lid Battery Deferral, and Documentation Obligations

Date: 2026-12-12
Branch: `feat/caffeinate`
Worktree: `.worktrees/feat-caffeinate`

## 1. Intent and Why

Scheduled runs on macOS laptops fail intermittently with empty reports (`rapport.md` 0 bytes, `exit_code = 1`) and apparent durations exceeding 1 hour (sometimes 2–5 hours) even though normal runs take 30–60 seconds.

Forensic analysis of `~/.local/state/automations/` logs paired with `pmset -g log` revealed the exact mechanism:

1. `launchd` triggers `automation tick` during short macOS maintenance wakes (`DarkWake` on battery, lasting 6–45 seconds).
2. `tick` spawns `automation execute <slug> --trigger schedule` detached (`Setsid: true`), consuming the slot immediately.
3. Seconds later, macOS returns to `Maintenance Sleep` mid-run, freezing the agent (`pi`) in memory for 1+ hours until a later wake, when the open LLM HTTP connection fails with `terminated: read ECONNRESET` or `Request timed out.: This operation was aborted (20)` before anything is written to `rapport.md`.
4. Crucially, `pmset -g log` proved that `PreventUserIdleSystemSleep` (`caffeinate -i`, shown as `PrevIdle`) was **already active** when macOS entered `Maintenance Sleep` on battery. On macOS without `root`:
   - `caffeinate -i` (`PreventUserIdleSystemSleep`) prevents **idle sleep** only while the Mac is awake.
   - `caffeinate -s` (`PreventSystemSleep`) prevents **system sleep** (including `DarkWake` maintenance sleep), **only on AC power**.
   - On **battery with the lid closed**, no non-root `caffeinate` assertion can stop `Maintenance Sleep`.

Solving the real failure mode therefore requires two complementary mechanisms controlled by one per-automation setting (`caffeinate`, default `true`), plus explicit documentation of macOS power obligations and repository documentation guardrails.

## 2. Goals, Non-Goals, and Anti-Goals

### Goals

- Add a per-automation boolean TOML field `caffeinate` (default `true` when omitted; explicit `false` preserved).
- While executing any automation with `caffeinate = true` (scheduled or manual, via CLI or TUI), hold `/usr/bin/caffeinate -i -s -w <pid>` across `precheck`, agent execution, and report extraction, releasing it automatically on return and kernel-side if the runner dies abruptly (`-w <pid>`).
- In `automation tick`, defer spawning a due scheduled automation when `caffeinate = true` **and** the MacBook lid is closed on battery (`pmset -g ps` reports `'Battery Power'` and `ioreg` reports `"AppleClamshellState" = Yes`), leaving `next_at` unconsumed so the existing `grace_minutes` window catches up once the lid opens or AC power is connected.
- Expose `caffeinate` in the TUI create/edit form (`oui` / `non`, with `ctrl+h` help text) and in the TUI detail pane, keeping demo fixtures and TUI snapshots in sync.
- Fulfill all documentation obligations:
  - User-facing macOS power requirements and operational obligations (`requirements.md`, `launchd.md`, `troubleshooting.md`, `README.md`).
  - Complete reference updates (`toml-fields.md`, `run-lifecycle.md`, `terminal-ui.mdx`) passing `verify-reference`, `snapshots:check`, `build`, and `check:dist`.
  - New architecture decision record in `docs/src/content/docs/decisions/`.
  - Updated repository guardrails in `AGENTS.md` (stubbing host power binaries in tests and documenting option/doc verification obligations).

### Non-Goals

- Bypassing macOS clamshell sleep via `sudo pmset disablesleep 1` or turning on the screen via `caffeinate -u`.
- Detecting lid-open battery `DarkWake` via `pmset -g log` text parsing (explicitly accepted and documented as a known limitation).
- Adding a new run status or modifying `meta.json` / `state.json` JSON schemas (a deferred tick leaves `next_at` untouched and writes no run directory; once `grace_minutes` expires, existing `missed` behavior applies unchanged).
- Fixing third-party `pi` extensions (`zai-quota`) or changing how the TUI renders empty reports (`journal.log` preview is out of scope for this change).

### Anti-Goals

- Never leave an orphan `caffeinate` process running after normal exit, timeout, `ctrl+c`, `SIGTERM`, or `SIGKILL`.
- Never execute host `/usr/bin/caffeinate`, `/usr/bin/pmset`, or `/usr/sbin/ioreg` during automated tests (`go test ./...` must pass without host macOS power binaries).
- Never abort an automation or silently swallow a due slot because `/usr/bin/caffeinate`, `pmset`, or `ioreg` failed or is missing (degrade gracefully with a French warning log).
- Never defer runs on desktop Macs (Mac mini, Mac Studio, iMac) or MacBooks plugged into AC power (including clamshell mode with an external monitor on AC).

## 3. Constraints

- **Pure Go:** no `cgo`; keep `go.mod` free of new dependencies.
- **Language split (`AGENTS.md`):** all CLI/TUI labels, form help, warnings, and log lines are in French; code, comments, commits, `README.md`, and the `docs/` Astro Starlight site are in English (translating quoted French labels).
- **Backwards compatibility:** existing `~/.config/automations/*.toml` files without `caffeinate` must decode cleanly with `Caffeinate = true`. Unknown keys continue to be rejected.
- **Automated doc verification:**
  - `docs/scripts/verify-reference.mjs` enforces that every `toml` tag on `registry.Automation` appears in `docs/src/content/docs/reference/toml-fields.md`.
  - `docs/scripts/generate-snapshots.mjs --check` enforces that TUI snapshots match rendered `cmd/tui-snapshot` output.
  - `internal/registry/examples_test.go` and `TestDemoRegistry_matchesTheExamples` keep `examples/*.toml` and `internal/tui/demo.go` aligned.

## 4. Approaches Considered

### 4.1 Sleep Inhibition Mechanism

1. **Injected sibling guardian (`internal/power`, `/usr/bin/caffeinate -i -s -w <pid>`) — CHOSEN**
   - Mirrors `internal/notify` + `Runner.SetNotifier`: a small `internal/power` package provides `Inhibitor` (zero-value `Caffeinate` struct for production) injected via `Runner.SetInhibitor`.
   - `Runner.run` acquires the assertion before `precheck` and releases it via `defer` when `run` returns. Passing `-w <os.Getpid()>` guarantees macOS releases the assertion automatically even if `automation execute` receives `SIGKILL`.
   - Leaves `agent.Build`, `systemExecutor.Run`, `Setpgid`, exit codes, `rapport.md`, and `journal.log` completely decoupled from macOS sleep tools, and keeps unit tests isolated via fakes.
2. **Wrapping the child argv (`/usr/bin/caffeinate -i -s <agent...>`) — REJECTED**
   - Leaves `precheck` and post-run extraction uncovered, couples `agent` / `systemExecutor` to a macOS binary, mixes `caffeinate` stderr/startup errors into the agent's `journal.log` and exit code, and complicates `agent.Resolve` testing.
3. **Native IOKit via `cgo` (`IOPMAssertionCreateWithName`) — REJECTED**
   - Breaks pure-Go builds and cross-environment testability in a codebase that deliberately uses `os/exec` for macOS tools (`osascript`, `launchctl`).

### 4.2 Closed-Lid Battery Detection in `tick`

1. **Injected `power.Checker` probing `pmset -g ps` + `ioreg` (`AppleClamshellState`) — CHOSEN**
   - Two fast (~5 ms), rootless macOS probes with a short guard timeout (`5 s`, `Setpgid` + `WaitDelay`, same pattern as `notify.OsaScript`).
   - Short-circuits immediately on AC power or desktops (`pmset -g ps` does not contain `'Battery Power'`), avoiding `ioreg` completely in the common case.
   - Deterministic, fails open `(false, err)` so probe failures never stall scheduled runs.
   - Trade-off: does not catch a lid-open MacBook waking into battery `DarkWake` from idle sleep; this limitation is documented explicitly.
2. **Hybrid check falling back to `pmset -g log` (`DarkWake` vs `Wake`) — REJECTED**
   - Covers lid-open battery `DarkWake`, but costs ~0.7 s per check and depends on undocumented `pmset` log text formatting that can change across macOS releases.

### 4.3 Scope & Failure Policies (Decided)

- **Scope of battery deferral:** bound to `a.Caffeinate == true`. Setting `caffeinate = false` opts out of both sleep inhibition and battery closed-lid deferral (for short commands that should run even during a brief maintenance wake).
- **Inhibitor start failure:** degrade gracefully — log a French warning and continue running the automation (matching `notify`, where a notification failure never aborts a run).

## 5. Detailed Design

### 5.1 Registry Schema & Codec (`internal/registry/`)

- **`internal/registry/registry.go`:** add `Caffeinate bool` (`toml:"caffeinate"`) to `Automation`, positioned after `PrecheckTimeoutSeconds` and before `Prompt`. No additional `Validate` constraint is needed.
- **`internal/registry/toml.go`:**
  - `Encode`: write `caffeinate = %t\n` as field #13 (right after `precheck_timeout_seconds`, before the blank line and `prompt = '''...'''`; 14 keys total).
  - `Decode`: apply default when absent:
    ```go
    if !present["caffeinate"] {
        a.Caffeinate = true
    }
    ```
    Explicit `caffeinate = false` is preserved. Unknown keys remain rejected.
- **`examples/*.toml` & `internal/registry/examples_test.go`:**
  - Add `caffeinate = true` to `examples/status.toml`, `examples/inventory.toml`, and `examples/backup.toml` (matching how existing examples explicitly list defaulted fields).
  - Assert `a.Caffeinate` in `TestExamples_validate`.

### 5.2 New `internal/power` Package

A focused pure-Go package mirroring `internal/notify` (French error strings for logs):

- **Constants:**
  - `CaffeinatePath = "/usr/bin/caffeinate"`
  - `PMSetPath = "/usr/bin/pmset"`
  - `IORegPath = "/usr/sbin/ioreg"`
  - `DefaultTimeout = 5 * time.Second`
- **`Inhibitor` interface:**
  ```go
  type Inhibitor interface {
      Acquire(ctx context.Context, pid int) (release func(), err error)
  }
  ```
- **`Caffeinate` struct (`Path string`):**
  - Zero value uses `CaffeinatePath`.
  - `Acquire(ctx, pid)`:
    - Rejects non-positive `pid` (`pid <= 0`) with an error so `caffeinate -w 0` is never spawned.
    - If `ctx.Err() != nil`, returns immediately without starting a process.
    - Starts `exec.Command(path, "-i", "-s", "-w", strconv.Itoa(pid))` with `Stdin = nil`, `Stdout = nil`, `Stderr = nil`, and `SysProcAttr{Setpgid: true}`.
    - On start error, returns `nil, fmt.Errorf("caffeinate impossible (%w)", err)`.
    - Returns an idempotent `release func()` (guarded by `sync.Once`) that sends `SIGTERM` to `-cmd.Process.Pid`, waits for `cmd.Wait()` with a short bounded fallback (`1 s`) that escalates to `SIGKILL` on `-cmd.Process.Pid` if still alive, ensuring the child is always reaped with zero zombies and `release()` never blocks indefinitely.
- **`Checker` interface:**
  ```go
  type Checker interface {
      LidClosedOnBattery(ctx context.Context) (bool, error)
  }
  ```
- **`MacOSChecker` struct (`PMSetPath, IORegPath string; Timeout time.Duration`):**
  - Zero value uses `PMSetPath`, `IORegPath`, `DefaultTimeout`.
  - Runs probes with `context.WithTimeout(ctx, timeout)`, `Setpgid: true`, `Cancel = SIGKILL -pid`, `WaitDelay = time.Second` (same hardening as `notify.OsaScript`).
  - Step 1: run `<PMSetPath> -g ps`. On error, return `false, fmt.Errorf("pmset a échoué (%w)", err)`. If output does not contain `'Battery Power'`, return `false, nil` (does not invoke `ioreg`).
  - Step 2: run `<IORegPath> -r -c IOPMrootDomain -d 1`. On error, return `false, fmt.Errorf("ioreg a échoué (%w)", err)`. Parse lines for the `AppleClamshellState` property equal to `Yes` (e.g. matching `"AppleClamshellState" = Yes` ignoring whitespace around `=`). Return `(matched, nil)`.

### 5.3 Runner Execution & Tick Deferral (`internal/runner/`)

- **Dependency injection on `Runner`:**
  - Fields `inhibitor power.Inhibitor` and `powerChecker power.Checker` (both `nil` by default in `runner.New`, so unit tests never invoke host binaries).
  - Setters/getters: `SetInhibitor`, `Inhibitor`, `SetPowerChecker`, `PowerChecker` (matching `SetNotifier` / `Notifier`).
- **`Runner.run` (`internal/runner/runner.go`):**
  - Immediately after opening `journal.log` (and **before** `precheck`), when `a.Caffeinate && r.inhibitor != nil`:
    - Call `release, err := r.inhibitor.Acquire(ctx, os.Getpid())`.
    - If `err != nil`:
      - Write `fmt.Fprintf(journal, "avertissement : %v\n", err)` to `journal.log`.
      - Call `r.logf("%s: %v", a.Slug, err)`.
      - Continue executing `precheck` and the agent normally.
    - If `err == nil`:
      - `defer release()` so the assertion stays held for the entire run (`precheck`, agent, `ante` report extraction) and is released as soon as `run` exits (whether completed, failed, skipped precheck, timed out, or interrupted).
- **`Runner.Tick` & `tickAutomation` (`internal/runner/tick.go`):**
  - Lazily cache the power probe result per `Tick` call (`checked bool`, `lidClosedOnBattery bool`) so multiple due automations in the same minute invoke `powerChecker.LidClosedOnBattery(ctx)` at most once, and ticks with no due eligible automation invoke it zero times.
  - Exact evaluation order inside `tickAutomation` once `a.Enabled && !now.Before(st.NextAt)`:
    1. Compute `slot := st.NextAt`, `grace := time.Duration(a.GraceMinutes) * time.Minute`, `late := now.Sub(slot)`.
    2. **Grace exceeded (`late > grace + time.Minute`):** consume `st.NextAt = next`, save state, `recordMissed`, post missed notification, log, return (unchanged).
    3. **Already running (`r.sd.HasRunningRun(slug)`):** consume `st.NextAt = next`, save state, log `"%s: exécution déjà en cours"`, return (preserves existing `tick_test.go` behavior).
    4. **Closed lid on battery (`a.Caffeinate && r.isLidClosedOnBattery(ctx, &powerCache)`):**
       - If the probe returned an error, `r.logf("vérification alimentation impossible (%v)", err)` once per tick and treat as `false` (do not defer).
       - If `true`: do **not** update `st.NextAt`, do **not** spawn, do **not** write any run record or post a notification; log:
         `r.logf("%s: reportée (capot fermé sur batterie, planifiée %s)", slug, slot.In(sched.Loc).Format("15:04"))`
         and return.
    5. **Due and eligible:** save `st.NextAt = next`, call `r.spawner().Spawn(slug)`, log `"%s: lancée (planifiée %s, %s de retard)"`.
  - **`AfterSave`:** changing `Caffeinate` does **not** reset `next_at`.

### 5.4 Production Wiring & Test Isolation (`internal/cli/`, `internal/tui/`)

- **`internal/cli/cli.go`:**
  - Wire `power.Caffeinate{}` and `power.MacOSChecker{}` in `env.runner()`, exposed through package-level builder hooks (or vars matching `var OpenTUI = tui.Run`, e.g. `NewInhibitor` / `NewPowerChecker`, or unexported seams if tested internally) so `internal/cli/cli_test.go` stubs both in `freshDirs` and never invokes host `/usr/bin/caffeinate`, `/usr/bin/pmset`, or `/usr/sbin/ioreg`.
  - Wait — note for builder: `cli_test.go` is in package `cli_test` (external test package), just like `OpenTUI` in `cli.go`. Exporting or exposing minimal test seams (or using `cli_internal_test.go` / exported default vars matching `OpenTUI`) keeps `cli_test.go` isolated without leaking implementation details into CLI flags or env vars.
- **`internal/tui/tui.go`:**
  - In `tui.Run`, wire `r.SetInhibitor(power.Caffeinate{})` on the runner used for manual `r` runs (no notifier and no powerChecker needed in TUI, since TUI only launches manual foreground runs).

### 5.5 TUI Form, Detail Pane, Help, Demo, and Snapshots (`internal/tui/`)

- **Form field (`internal/tui/form.go`):**
  - Add `labelCaffeinate = "caffeinate"` (10 chars, matches the TOML key like `cron` and `prompt`, aligns cleanly with existing labels up to 16 chars) as a `fieldChoice` with options `oui` (`"true"`) / `non` (`"false"`), placed right after `labelPrecheck` and before `labelPrompt`.
  - Creation default (`newForm` with `creating == true`): `Caffeinate: true` (`oui`).
  - Editing an existing automation reads `a.Caffeinate` into `oui` / `non` and writes the chosen boolean back into `Automation.Caffeinate` on submit.
- **Form help (`internal/tui/form_help.go`):**
  - Add `helpTexts()[labelCaffeinate]` in French explaining:
    - `oui` (défaut) : maintient le Mac éveillé pendant l'exécution via `caffeinate -i -s` (veille d'inactivité et réveil de maintenance sur secteur) et reporte les lancements planifiés tant que le capot est fermé sur batterie, dans la limite de `rattrapage (min)`.
    - `non` : n'empêche pas la veille et laisse la tâche se lancer même capot fermé sur batterie.
    - Précise la limite macOS : sans droits administrateur, un réveil de maintenance capot fermé sur batterie ne peut pas être maintenu éveillé.
- **Detail pane (`internal/tui/views.go`):**
  - Add one line in `detailLines` right after `pré-vérification : ...`:
    `caffeinate : oui` / `caffeinate : non` (consistent with the form choices; builder may verify exact rendering against snapshot layout).
- **Demo fixtures & snapshots (`internal/tui/demo.go`, `cmd/tui-snapshot`):**
  - Set `Caffeinate: true` on all three entries in `demoAutomations()` so `TestDemoRegistry_matchesTheExamples` stays green.
  - Regenerate TUI snapshots via `pnpm snapshots` (inside `docs/`) and verify `pnpm snapshots:check`.

### 5.6 Documentation & Repository Obligations

All documentation edits follow `AGENTS.md`'s English/French split (English prose, translating quoted French UI/log strings):

1. **`docs/src/content/docs/reference/toml-fields.md`:**
   - Update field count from 13 to 14 and defaulted-key count from 5 to 6.
   - Document field #13 `caffeinate` (`bool`, default `true`, explicit `false` preserved, exposed in TUI form and detail pane, controls both `caffeinate -i -s -w <pid>` inhibition and closed-lid battery deferral in `tick`).
   - Verify with `pnpm verify:reference`.
2. **`docs/src/content/docs/get-started/requirements.md`:**
   - Document macOS built-in power utilities (`/usr/bin/caffeinate`, `/usr/bin/pmset`, `/usr/sbin/ioreg`).
   - Add a dedicated **Power and sleep obligations on macOS** section explaining clearly what users must know/ensure:
     - **AC power (desktop Mac, or MacBook plugged in, lid open or closed):** `caffeinate -i -s` keeps the machine awake until the run finishes.
     - **Battery, lid open and awake:** `caffeinate -i` prevents idle sleep for the duration of the run.
     - **Battery, lid closed:** macOS forbids non-root processes from preventing `Maintenance Sleep` after a `DarkWake`. With `caffeinate = true`, `tick` defers the launch instead of burning the slot in a 6-second wake; users who need scheduled runs to succeed on a battery laptop must keep `grace_minutes` large enough to cover the closed-lid period (or plug into AC).
     - **Known limit:** lid-open idle-sleep `DarkWake` on battery is not detected by clamshell state.
3. **`docs/src/content/docs/concepts/run-lifecycle.md`:**
   - Update the `Execute` pipeline steps to include acquiring `caffeinate -i -s -w <pid>` before `precheck`, releasing it in `defer`, and graceful degradation on startup failure.
   - Document the `tick` closed-lid battery deferral step before `next_at` consumption and its interaction with `grace_minutes` and `HasRunningRun`.
4. **`docs/src/content/docs/guides/launchd.md`:**
   - Add a section on macOS sleep / `DarkWake` / battery deferral and the `launchd.log` line `<slug>: reportée (capot fermé sur batterie, planifiée HH:MM)`.
5. **`docs/src/content/docs/guides/troubleshooting.md`:**
   - Add entries covering:
     - Scheduled runs failing after >1 h with `ECONNRESET` / `Request timed out` and an empty report (sleep interruption when `caffeinate = false` or lid-open battery `DarkWake`).
     - `caffeinate impossible (...)` warning in `journal.log` / `launchd.log`.
     - `reportée (capot fermé sur batterie, planifiée HH:MM)` entries in `launchd.log` and how `grace_minutes` interacts with them.
6. **`docs/src/content/docs/decisions/sleep-and-caffeinate.md` (new ADR):**
   - Pick the next `sidebar.order` after existing decisions (`decisions/` uses autogenerate).
   - Document the decision, the macOS power mechanics (`PrevIdle` vs `PreventSystemSleep` vs `Maintenance Sleep`), why sibling `-w <pid>` beat child-wrapping and `cgo`, why `pmset`+`ioreg` beat `pmset -g log`, and the safety nets (`defer release()`, `SIGTERM` + `SIGKILL` fallback, `-w <pid>`).
7. **`docs/src/content/docs/concepts/terminal-ui.mdx` + snapshots:**
   - Update form/detail field mentions and regenerate TUI snapshots (`pnpm snapshots && pnpm snapshots:check`).
8. **`README.md`:**
   - Concisely note built-in `caffeinate` sleep protection and laptop AC vs closed-lid battery behavior.
9. **`AGENTS.md`:**
   - Under **Runtime safety**, expand the stubbing obligation to include `caffeinate`, `pmset`, and `ioreg` alongside `pi`, `ante`, and `osascript` (never hold live host sleep assertions or probe host power hardware in tests).
   - Under **Verification**, add an explicit **Documentation obligations** bullet requiring that any new TOML option, CLI/TUI field, or macOS runtime requirement updates the corresponding `docs/` pages (reference, guides, decisions when architectural) and passes `pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`.

## 6. Left to the Builder

- Exact file split inside `internal/power/` (single `power.go` vs `caffeinate.go` + `checker.go`) and unit test helper scripts (stub shell scripts for `caffeinate`, `pmset`, `ioreg`, matching `internal/notify/notify_test.go`).
- Exact helper design for test-stubbing `cli`'s power dependencies (matching `OpenTUI` style in `internal/cli/cli.go`).
- Exact `sidebar.order` value for `docs/src/content/docs/decisions/sleep-and-caffeinate.md` (inspect existing `decisions/*.md` frontmatter and place it next in order).
- Updating existing test literals in `internal/registry/*_test.go`, `internal/tui/*_test.go`, and `internal/cli/*_test.go` where `Automation` struct comparisons expect `Caffeinate: true`.
- Full test matrix covering: TOML decode default / explicit `false` / encode order; `Caffeinate` acquire/release/idempotence/missing binary/invalid pid; `MacOSChecker` AC short-circuit / battery lid open / battery lid closed / probe errors / timeout; `Runner.Execute` with `caffeinate=true` / `false` / acquire failure / timeout / cancel / precheck skip; `Runner.Tick` deferral without consuming `next_at` / catch-up on wake / missed past grace / `caffeinate=false` not deferred / probe caching across multiple due automations / probe error fail-open; TUI form create/edit/help/detail rendering.
