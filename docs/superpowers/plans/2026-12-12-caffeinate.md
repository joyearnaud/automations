# Sleep Prevention (`caffeinate`), Closed-Lid Battery Deferral & Doc Obligations — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a per-automation `caffeinate` boolean TOML option (default `true`) that holds `/usr/bin/caffeinate -i -s -w <pid>` during runs, defers due scheduled launches in `tick` while a MacBook's lid is closed on battery, surfaces the setting in the TUI, and fulfills all documentation and repo verification obligations.

**Architecture:** Mirror `internal/notify` with a new pure-Go `internal/power` package defining `Inhibitor` (`Caffeinate`) and `Checker` (`MacOSChecker`), injected onto `runner.Runner` via `SetInhibitor` / `SetPowerChecker` (both `nil` by default in tests). Wire production instances in `internal/cli` (with test hooks) and `internal/tui` (inhibitor only), expose `caffeinate` in the TUI form/help/detail pane, and update examples, snapshots, Starlight docs, ADR, `README.md`, and `AGENTS.md`.

**Tech Stack:** Go 1.27.1 (pure Go, no `cgo`, Bubble Tea / Lip Gloss TUI, `BurntSushi/toml`), macOS `/usr/bin/caffeinate`, `/usr/bin/pmset`, `/usr/sbin/ioreg`, Astro Starlight docs (`docs/`, Node `>=22.23.4`, `pnpm@12.29.0`).

**Spec:** `docs/superpowers/specs/2026-12-12-caffeinate-design.md`

> **Host toolchain note:** On machines where Homebrew Go and `mise` `GOROOT` differ, prefix Go commands with `mise exec go --` (and prefix `pnpm` commands in `docs/` with `mise exec node@22 go --` when running `pnpm snapshots` / `pnpm snapshots:check` because `generate-snapshots.mjs` invokes `go run`).

## Global Constraints

- Pure Go (`go.mod` adds no new dependencies; no `cgo`).
- Language split (`AGENTS.md`): CLI/TUI labels, form help, warnings, and log lines are in French; code, comments, commits, `README.md`, and `docs/` Starlight content are in English (translating quoted French labels).
- Runtime safety: never run `automation install`, `automation uninstall`, or `automation tick` against the host's live `launchd` or `~/.config/automations/`; tests must never execute host `/usr/bin/caffeinate`, `/usr/bin/pmset`, `/usr/sbin/ioreg`, `pi`, `ante`, or `osascript`.
- Backwards compatibility: TOML files omitting `caffeinate` decode with `Caffeinate: true`; explicit `caffeinate = false` is preserved; unknown TOML keys remain rejected.
- Final verification gates: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...` and in `docs/`: `pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`.

## Review Focus

1. **Idempotent release and SIGKILL escalation in `Caffeinate`**: calling `release()` twice or calling it when the child ignores `SIGTERM` must not panic, leak a zombie, or block past the 1 s escalation cap (pinned in Task 2).
2. **Guaranteed assertion release across every `Execute` exit path**: `precheck` skip (`skipped_precheck`), agent `timeout_minutes`, and `ctx` cancellation (`interrupted`) must all invoke `release()` before `Execute` returns (pinned in Task 3).
3. **Deferred slot past `grace_minutes` on closed-lid battery**: once `late > grace + 1 min`, `tick` must stop deferring, consume `next_at`, and record `missed` rather than deferring forever (pinned in Task 3).
4. **Desktop Macs and non-matching `ioreg` output fail open**: missing `AppleClamshellState`, `"AppleClamshellState" = No`, unrelated substrings, or probe errors/timeouts must return `false` so desktop Macs and broken probes never stall scheduled runs (pinned in Task 2).
5. **TUI edit round-trip of `caffeinate = false` and layout bounds**: editing an automation with `caffeinate = false` must open as `[non]` and preserve `false` on save, and the extra field in form and detail pane must stay within terminal bounds at `62x20`, `100x24`, and `120x40` (pinned in Task 5).

---

## File Structure

- `internal/registry/registry.go`, `internal/registry/toml.go` — add `Caffeinate bool` (`toml:"caffeinate"`), default `true` in `Decode`, field #13 in `Encode`.
- `examples/{status,inventory,backup}.toml`, `internal/registry/{registry_test,examples_test}.go` — keep examples and codec tests aligned.
- `internal/power/power.go`, `internal/power/power_test.go` — new pure-Go package implementing `Inhibitor` (`Caffeinate`) and `Checker` (`MacOSChecker`) with script-stubbed unit tests.
- `internal/runner/runner.go`, `internal/runner/tick.go`, `internal/runner/{runner_test,tick_test}.go` — inject `power.Inhibitor` and `power.Checker` on `Runner`, hold/release inhibitor in `run()`, lazily defer closed-lid battery due slots in `Tick`/`tickAutomation`.
- `internal/cli/cli.go`, `internal/cli/cli_test.go`, `internal/tui/tui.go` — wire production `power.Caffeinate{}` and `power.MacOSChecker{}` with test hooks in `cli` so `cli_test` stays isolated.
- `internal/tui/{form,form_help,views,demo}.go`, `internal/tui/{form_test,form_help_test,model_test,snapshot_test}.go` — expose `caffeinate` (`oui`/`non`) in form, `ctrl+h` help, detail pane, and demo fixtures.
- `docs/src/content/docs/{reference/toml-fields,get-started/requirements,concepts/run-lifecycle,guides/launchd,guides/troubleshooting,decisions/sleep-and-caffeinate}.md`, `docs/src/content/docs/concepts/terminal-ui.mdx`, `docs/src/assets/captures/{list,history,form}.html`, `README.md`, `AGENTS.md` — full documentation, ADR, regenerated snapshots, and repo guardrails.

---

### Task 1: Add `caffeinate` to `internal/registry`, `examples/*.toml`, and `demo.go`

**Files:**
- Modify: `internal/registry/registry.go`
- Modify: `internal/registry/toml.go`
- Modify: `examples/status.toml`, `examples/inventory.toml`, `examples/backup.toml`
- Modify: `internal/tui/demo.go` (keeps `TestDemoRegistry_matchesTheExamples` green at every commit)
- Test: `internal/registry/registry_test.go`, `internal/registry/examples_test.go`

**Interfaces:**
- Consumes: existing `registry.Automation`, `registry.Decode`, `registry.Encode`, `registry.Validate`.
- Produces: `Automation.Caffeinate bool` with tag `` `toml:"caffeinate"` ``, `Decode` defaulting omitted `caffeinate` to `true` while preserving explicit `false`, and `Encode` emitting `caffeinate = true|false` as field #13 immediately after `precheck_timeout_seconds` and before `prompt`.

- [ ] **Step 1: Write failing tests for `caffeinate` decode default, explicit `false`, encode position, and examples**

Add tests in `internal/registry/registry_test.go` and extend `TestExamples_validate` in `internal/registry/examples_test.go`:

```go
func TestDecode_caffeinateDefaultsTrueAndPreservesFalse(t *testing.T) {
	base := `
name = "Test"
agent = "pi"
cwd = "/tmp"
schedule = "daily 09:00"
prompt = "hello"
`
	a, err := registry.Decode("t", []byte(base))
	if err != nil {
		t.Fatalf("Decode omitted: %v", err)
	}
	if !a.Caffeinate {
		t.Errorf("Caffeinate = false when omitted, want true")
	}

	b, err := registry.Decode("t", []byte(base+"caffeinate = false\n"))
	if err != nil {
		t.Fatalf("Decode false: %v", err)
	}
	if b.Caffeinate {
		t.Errorf("Caffeinate = true when explicitly false, want false")
	}
}

func TestEncode_writesCaffeinateAfterPrecheckTimeoutAndBeforePrompt(t *testing.T) {
	a := registry.Automation{
		Slug: "t", Name: "Test", Enabled: true, Agent: registry.AgentPi,
		Cwd: "/tmp", Schedule: "daily 09:00", Timezone: "Europe/Paris",
		GraceMinutes: 720, TimeoutMinutes: 60, PrecheckTimeoutSeconds: 60,
		Caffeinate: false, Prompt: "hello\n",
	}
	raw, err := registry.Encode(a)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	s := string(raw)
	iPre := strings.Index(s, "precheck_timeout_seconds = 60\n")
	iCaf := strings.Index(s, "caffeinate = false\n")
	iPrm := strings.Index(s, "\nprompt = '''")
	if iPre < 0 || iCaf < 0 || iPrm < 0 || !(iPre < iCaf && iCaf < iPrm) {
		t.Errorf("unexpected Encode order:\n%s", s)
	}
}
```

In `internal/registry/examples_test.go` (`TestExamples_validate`), add `!a.Caffeinate` to the failure condition verifying documented defaults.

- [ ] **Step 2: Run registry tests to verify they fail**

Run: `go test -count=1 ./internal/registry/...`
Expected: FAIL (`a.Caffeinate undefined`).

- [ ] **Step 3: Implement `Automation.Caffeinate` in `internal/registry/registry.go`, `toml.go`, and update `examples/*.toml`**

- In `internal/registry/registry.go`: add `Caffeinate bool` with tag `` `toml:"caffeinate"` `` to `Automation` right after `PrecheckTimeoutSeconds`.
- In `internal/registry/toml.go`:
  - In `Encode`: emit `fmt.Fprintf(&b, "caffeinate = %t\n", a.Caffeinate)` right after `precheck_timeout_seconds` and before `\nprompt = '''`.
  - In `Decode`: add `if !present["caffeinate"] { a.Caffeinate = true }` alongside the other five defaulted fields.
- In `examples/status.toml`, `examples/inventory.toml`, `examples/backup.toml`: add `caffeinate = true` immediately after `precheck_timeout_seconds = 60`.
- In `internal/tui/demo.go`: set `Caffeinate: true` in all three `demoAutomations()` entries so `TestDemoRegistry_matchesTheExamples` stays green at this commit.
- Update any existing `registry_test.go` round-trip / golden `Encode` assertions that compare full encoded bytes or struct literals so they include `Caffeinate: true` (or `caffeinate = true`).

- [ ] **Step 4: Run registry and full tests to verify they pass**

Run: `go test -count=1 ./internal/registry/... ./internal/tui/...`
Expected: PASS on both packages (`ok github.com/joyearnaud/automations/internal/registry` and `ok github.com/joyearnaud/automations/internal/tui`).

- [ ] **Step 5: Commit**

```bash
git add internal/registry/registry.go internal/registry/toml.go internal/registry/registry_test.go internal/registry/examples_test.go examples/status.toml examples/inventory.toml examples/backup.toml internal/tui/demo.go
git commit -m "feat(registry): add caffeinate boolean field defaulting to true"
```

---

### Task 2: Create `internal/power` Package (`Caffeinate` Inhibitor and `MacOSChecker`)

**Files:**
- Create: `internal/power/power.go`
- Test: `internal/power/power_test.go`

**Interfaces:**
- Consumes: Go standard library only (`context`, `fmt`, `os/exec`, `strconv`, `strings`, `sync`, `syscall`, `time`).
- Produces:
  - Constants `CaffeinatePath = "/usr/bin/caffeinate"`, `PMSetPath = "/usr/bin/pmset"`, `IORegPath = "/usr/sbin/ioreg"`, `DefaultTimeout = 5 * time.Second`.
  - `type Inhibitor interface { Acquire(ctx context.Context, pid int) (release func(), err error) }`
  - `type Caffeinate struct { Path string; ReleaseGrace time.Duration }` (zero value uses `CaffeinatePath` and `1 * time.Second` SIGTERM-to-SIGKILL grace).
  - `type Checker interface { LidClosedOnBattery(ctx context.Context) (bool, error) }`
  - `type MacOSChecker struct { PMSetPath, IORegPath string; Timeout time.Duration }` (zero value uses `PMSetPath`, `IORegPath`, `DefaultTimeout`).

- [ ] **Step 1: Write failing unit tests in `internal/power/power_test.go`**

Using temporary stub shell scripts written to `t.TempDir()` (never invoking host `/usr/bin/caffeinate`, `/usr/bin/pmset`, or `/usr/sbin/ioreg`), write tests pinning:

1. `TestCaffeinate_acquirePassesFlagsAndReleaseStopsChild`: stub script records `$*` to a file, writes its own PID, and sleeps; assert argv is `-i -s -w <pid>`, child is alive before `release()`, and dead (`syscall.Kill(childPID, 0)` returns `ESRCH`) after `release()`.
2. `TestCaffeinate_releaseIdempotentAndEscalatesToSIGKILL` *(Review Focus #1)*: stub script traps `TERM` (`trap '' TERM; sleep 30`); with `ReleaseGrace: 100 * time.Millisecond`, calling `release()` returns within `< 1s`, kills the child via `SIGKILL`, and a second `release()` call does not panic or block.
3. `TestCaffeinate_rejectsInvalidPIDCancelledCtxAndMissingBinary`: `pid <= 0` returns error without spawning; cancelled `ctx` returns error without spawning; missing binary path returns French error containing `"caffeinate impossible"`.
4. `TestMacOSChecker_acShortCircuitsWithoutRunningIOReg`: `pmset` stub prints `"Now drawing from 'AC Power'"`; `ioreg` stub creates a sentinel file if invoked; assert `LidClosedOnBattery` returns `(false, nil)` and sentinel file does not exist.
5. `TestMacOSChecker_batteryLidClosedAndLidOpen`:
   - `pmset` prints `'Battery Power'` + `ioreg` prints `      "AppleClamshellState" = Yes` → `(true, nil)`.
   - `pmset` prints `'Battery Power'` + `ioreg` prints `      "AppleClamshellState" = No` → `(false, nil)`.
6. `TestMacOSChecker_desktopAndMalformedOutputFailOpen` *(Review Focus #4)*:
   - Desktop Mac (`ioreg` output without `AppleClamshellState`) → `(false, nil)`.
   - Unrelated substring (`"OtherAppleClamshellState" = Yes`, `"Note" = "AppleClamshellState = Yes"`) → `(false, nil)`.
   - `pmset` exits 1 → `(false, err)` containing `"pmset"`.
   - `ioreg` exits 1 → `(false, err)` containing `"ioreg"`.
   - Probe hangs past `Timeout: 100 * time.Millisecond` → returns `(false, err)` within `< 1s`.

- [ ] **Step 2: Run power tests to verify they fail**

Run: `go test -count=1 ./internal/power/...`
Expected: FAIL (package does not exist / symbols undefined).

- [ ] **Step 3: Implement `internal/power/power.go`**

Implement the exact exported types and methods:
- `Caffeinate.Acquire(ctx context.Context, pid int) (func(), error)`:
  - Validate `pid > 0` (`"caffeinate impossible (pid invalide)"`) and `ctx.Err() == nil` (`fmt.Errorf("caffeinate impossible (%w)", ctx.Err())`).
  - Start `exec.Command(path, "-i", "-s", "-w", strconv.Itoa(pid))` with `Stdin = nil`, `Stdout = nil`, `Stderr = nil`, `SysProcAttr: &syscall.SysProcAttr{Setpgid: true}`.
  - Start a single waiter goroutine `done := make(chan struct{})` calling `cmd.Wait()` and closing `done` so the child is always reaped even if it exits on its own before `release()`.
  - Return a `sync.Once`-guarded `release` function that:
    - If `done` is already closed, returns immediately.
    - Sends `syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)`.
    - Waits on `done` up to `releaseGrace` (default `1 * time.Second`); if the timer expires, sends `syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)` and waits on `done`.
- `MacOSChecker.LidClosedOnBattery(ctx context.Context) (bool, error)`:
  - Helper `runProbe(ctx, name, bin, args...) ([]byte, error)` running `exec.CommandContext(probeCtx, bin, args...)` with `Setpgid: true`, `Cancel = SIGKILL -pid`, `WaitDelay = time.Second` (mirroring `internal/notify/notify.go`).
  - Step 1: `pmset -g ps`; if error, return `false, err`; if `!strings.Contains(string(out), "'Battery Power'")`, return `false, nil`.
  - Step 2: `ioreg -r -c IOPMrootDomain -d 1`; if error, return `false, err`; scan lines with a dedicated helper `clamshellClosed(out []byte) bool` that trims leading tree prefixes (`|`, spaces) and checks whether the trimmed line equals `"AppleClamshellState" = Yes` (after collapsing spaces around `=`).

- [ ] **Step 4: Run power tests to verify they pass**

Run: `go test -count=1 -race ./internal/power/...`
Expected: PASS (`ok github.com/joyearnaud/automations/internal/power`).

- [ ] **Step 5: Commit**

```bash
git add internal/power/power.go internal/power/power_test.go
git commit -m "feat(power): add caffeinate inhibitor and macOS closed-lid battery checker"
```

---

### Task 3: Integrate Sleep Inhibition and Battery Deferral into `internal/runner`

**Files:**
- Modify: `internal/runner/runner.go`
- Modify: `internal/runner/tick.go`
- Test: `internal/runner/runner_test.go`, `internal/runner/tick_test.go`

**Interfaces:**
- Consumes: `registry.Automation.Caffeinate`, `power.Inhibitor`, `power.Checker`.
- Produces:
  - `(*Runner).SetInhibitor(i power.Inhibitor)` and `(*Runner).Inhibitor() power.Inhibitor`
  - `(*Runner).SetPowerChecker(c power.Checker)` and `(*Runner).PowerChecker() power.Checker`
  - `Execute` acquires/releases inhibitor around `precheck` + agent when `a.Caffeinate && r.inhibitor != nil`, degrading gracefully with warning in `journal.log` and `r.Log` on acquire failure.
  - `Tick` lazily probes `r.powerChecker.LidClosedOnBattery(ctx)` at most once per tick and defers eligible due slots for `a.Caffeinate == true` without updating `next_at`, logging `"<slug>: reportée (capot fermé sur batterie, planifiée HH:MM)"`.

- [ ] **Step 1: Write failing runner tests for `Execute` sleep inhibition and `Tick` battery deferral**

In `internal/runner/runner_test.go`, add a `fakeInhibitor` recording `calls`, `pids`, `released`, and injectable `err`, and tests:
1. `TestExecute_caffeinateAcquiresBeforePrecheckAndReleasesAfterAgent`: verify `Acquire` is called with `os.Getpid()` before `precheck` runs, stays held while `precheck` and agent run, and is released before `Execute` returns.
2. `TestExecute_caffeinateFalseSkipsInhibitor`: with `Caffeinate: false`, `Acquire` is not called.
3. `TestExecute_caffeinateAcquireFailureDegradesGracefully`: `fakeInhibitor` returns `errors.New("caffeinate impossible (absent)")`; assert `Execute` still completes (`StatusCompleted`), `journal.log` contains `"avertissement : caffeinate impossible (absent)"`, and `r.Log` contains `"<slug>: caffeinate impossible (absent)"`.
4. `TestExecute_caffeinateReleasedOnPrecheckSkipTimeoutAndCancel` *(Review Focus #2)*: run three subtests (precheck exit 1 → `StatusSkippedPrecheck`, agent exceeds `timeout_minutes` → `StatusTimeout`, parent `ctx` cancelled → `StatusInterrupted`) and assert `released == calls` in every case.

In `internal/runner/tick_test.go`, add a `fakePowerChecker` counting `calls` and returning `(closed, err)`, and tests:
5. `TestTick_defersClosedLidBatteryWithoutConsumingNextAtAndCatchesUp`: due `caffeinate = true` automation within `grace_minutes`; tick 1 with `closed=true` spawns nothing, leaves `state.json` `next_at` equal to `slot`, writes no run directory, logs `"a: reportée (capot fermé sur batterie, planifiée 09:00)\n"`; tick 2 later (still within grace) with `closed=false` spawns `"a"` and advances `next_at`.
6. `TestTick_deferredSlotBecomesMissedOnceGraceExpires` *(Review Focus #3)*: due `caffeinate = true` automation, `closed=true`, tick with `late > grace + 1 min` records `StatusMissed`, advances `next_at`, and does not call `LidClosedOnBattery`.
7. `TestTick_caffeinateFalseRunsEvenWhenLidClosedOnBattery`: `Caffeinate: false` spawns immediately and does not call `LidClosedOnBattery`.
8. `TestTick_cachesPowerCheckAcrossMultipleDueAutomations`: two due `caffeinate = true` automations in one `Tick` invoke `LidClosedOnBattery` exactly once (and 0 times when no automation is due).
9. `TestTick_powerCheckErrorFailsOpenAndLogsOnce`: two due `caffeinate = true` automations with checker returning `(false, errors.New("pmset a échoué"))` both spawn, probe runs once, and log contains `"vérification alimentation impossible (pmset a échoué)"` once.
10. `TestAfterSave_changingCaffeinateKeepsNextAt`: verify `AfterSave` does not reset `next_at` when only `Caffeinate` changes.

- [ ] **Step 2: Run runner tests to verify they fail**

Run: `go test -count=1 ./internal/runner/...`
Expected: FAIL (`r.SetInhibitor` / `r.SetPowerChecker` undefined).

- [ ] **Step 3: Implement `SetInhibitor` / `SetPowerChecker`, `run()` inhibition, and `Tick` deferral**

- In `internal/runner/runner.go`:
  - Add `inhibitor power.Inhibitor` and `powerChecker power.Checker` fields on `Runner`, plus `SetInhibitor`, `Inhibitor`, `SetPowerChecker`, `PowerChecker`.
  - In `Runner.run`: immediately after `defer journal.Close()` and before `precheck`, when `a.Caffeinate && r.inhibitor != nil`:
    - Call `release, err := r.inhibitor.Acquire(ctx, os.Getpid())`.
    - If `err != nil`, write `fmt.Fprintf(journal, "avertissement : %v\n", err)` and `r.logf("%s: %v", a.Slug, err)`.
    - Else `defer release()`.
- In `internal/runner/tick.go`:
  - Add a per-tick `powerCache` struct (`checked bool`, `lidClosed bool`) passed into `tickAutomation`.
  - Add helper `(r *Runner) isLidClosedOnBattery(ctx context.Context, cache *powerCache) bool` that returns `false` if `r.powerChecker == nil`, caches the first call's result for the tick, and on error logs `r.logf("vérification alimentation impossible (%v)", err)` and caches `false`.
  - In `tickAutomation`, once `a.Enabled && !now.Before(st.NextAt)`:
    - Evaluate `slot := st.NextAt`, `grace`, `late := now.Sub(slot)`.
    - Branch 1 (`late > grace + time.Minute`): consume `st.NextAt = next`, save state, `recordMissed`, post missed notification, log, return.
    - Branch 2 (`r.sd.HasRunningRun(slug)`): consume `st.NextAt = next`, save state, log `"%s: exécution déjà en cours"`, return.
    - Branch 3 (`a.Caffeinate && r.isLidClosedOnBattery(ctx, cache)`): leave `st.NextAt` untouched, log `"%s: reportée (capot fermé sur batterie, planifiée %s)"` with `slot.In(sched.Loc).Format("15:04")`, return.
    - Branch 4: consume `st.NextAt = next`, save state, spawn, log `"%s: lancée (planifiée %s, %s de retard)"`.
  - Keep `AfterSave` unchanged (it checks `Schedule`, `Timezone`, and re-enabling only).

- [ ] **Step 4: Run runner tests to verify they pass**

Run: `go test -count=1 -race ./internal/runner/...`
Expected: PASS (`ok github.com/joyearnaud/automations/internal/runner`).

- [ ] **Step 5: Commit**

```bash
git add internal/runner/runner.go internal/runner/tick.go internal/runner/runner_test.go internal/runner/tick_test.go
git commit -m "feat(runner): hold caffeinate during runs and defer closed-lid battery ticks"
```

---

### Task 4: Wire Production Power Dependencies in `internal/cli` and `internal/tui`

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/tui/tui.go`

**Interfaces:**
- Consumes: `power.Inhibitor`, `power.Caffeinate`, `power.Checker`, `power.MacOSChecker`, `(*runner.Runner).SetInhibitor`, `(*runner.Runner).SetPowerChecker`.
- Produces:
  - Package-level hooks in `internal/cli`: `var NewInhibitor = func() power.Inhibitor { return power.Caffeinate{} }` and `var NewPowerChecker = func() power.Checker { return power.MacOSChecker{} }` (matching `var OpenTUI = tui.Run`).
  - `tui.Run` wires `r.SetInhibitor(power.Caffeinate{})` on its foreground manual runner.

- [ ] **Step 1: Write failing wiring tests in `internal/cli/cli_test.go`**

1. In `freshDirs(t)` in `internal/cli/cli_test.go`, save and replace `cli.NewInhibitor` and `cli.NewPowerChecker` with nil-returning stubs (restored in `t.Cleanup`) so no existing CLI test executes host macOS power binaries. Also set `Caffeinate: true` in `okAutomation`.
2. Add `TestRun_wiresPowerInhibitorAndChecker`:
   - Replace `cli.NewInhibitor` with a spy returning a recording `power.Inhibitor`; run `cli.Run([]string{"execute", "ok", "--trigger", "manual"}, ...)` on an automation with `Caffeinate: true` and assert `Acquire` was called once and released once.
   - Replace `cli.NewPowerChecker` with a spy returning `lidClosed = true`; save a due `Caffeinate: true` automation within `grace_minutes`, run `cli.Run([]string{"tick"}, ...)`, assert exit 0, `LidClosedOnBattery` was called once, stderr contains `"reportée (capot fermé sur batterie"`, and `state.json` `next_at` was not consumed.

- [ ] **Step 2: Run CLI tests to verify they fail**

Run: `go test -count=1 ./internal/cli/...`
Expected: FAIL (`cli.NewInhibitor` / `cli.NewPowerChecker` undefined).

- [ ] **Step 3: Wire hooks in `internal/cli/cli.go` and inhibitor in `internal/tui/tui.go`**

- In `internal/cli/cli.go`:
  - Define `NewInhibitor` and `NewPowerChecker` package vars defaulting to `power.Caffeinate{}` and `power.MacOSChecker{}`.
  - In `(e env) runner() *runner.Runner`: call `if NewInhibitor != nil { r.SetInhibitor(NewInhibitor()) }` and `if NewPowerChecker != nil { r.SetPowerChecker(NewPowerChecker()) }`.
- In `internal/tui/tui.go`:
  - In `Run`: construct `r := runner.New(st, sd, runner.SystemClock())`, call `r.SetInhibitor(power.Caffeinate{})`, and pass `r` to `newActions(st, sd, r)`.

- [ ] **Step 4: Run CLI and TUI package tests to verify they pass**

Run: `go test -count=1 ./internal/cli/... ./internal/tui/...`
Expected: PASS on both packages with zero host power-binary calls.

- [ ] **Step 5: Commit**

```bash
git add internal/cli/cli.go internal/cli/cli_test.go internal/tui/tui.go
git commit -m "feat(cli,tui): wire macOS caffeinate inhibitor and battery checker"
```

---

### Task 5: Expose `caffeinate` in the TUI Form, Help, and Detail Pane

**Files:**
- Modify: `internal/tui/form.go`
- Modify: `internal/tui/form_help.go`
- Modify: `internal/tui/views.go`
- Test: `internal/tui/form_test.go`, `internal/tui/form_help_test.go`, `internal/tui/model_test.go`, `internal/tui/snapshot_test.go`

**Interfaces:**
- Consumes: `registry.Automation.Caffeinate` (and `demoAutomations()` already carrying `Caffeinate: true` from Task 1).
- Produces:
  - Form field `labelCaffeinate = "caffeinate"` (`fieldChoice` with options `{"true", "oui"}`, `{"false", "non"}`) after `labelPrecheck` and before `labelPrompt`, creation default `true` (`oui`).
  - `helpTexts()[labelCaffeinate]` with French explanation including `"Exemple :"`.
  - Detail pane line `caffeinate : oui` / `caffeinate : non` in `detailLines` right after `pré-vérification : ...`.

- [ ] **Step 1: Write failing TUI tests**

1. In `internal/tui/form_test.go`, add `TestForm_caffeinateDefaultAndEditRoundTrip` *(Review Focus #5)*:
   - Creation form (`newForm(registry.Automation{}, true, nil)`): assert `f.field(labelCaffeinate).value == "true"`, rendered view shows `[oui] non`, submitting with valid name/cwd/prompt yields `a.Caffeinate == true`.
   - Creation form toggled to `non` (right arrow or `'n'`): submitting yields `a.Caffeinate == false`.
   - Edit form (`newForm(existingWithCaffeinateFalse, false, nil)`): assert `f.field(labelCaffeinate).value == "false"`, rendered view shows `oui [non]`, submitting untouched preserves `a.Caffeinate == false`.
2. In `internal/tui/snapshot_test.go`:
   - In `TestSnapshot_listShowsTheDemonstration`: add `"caffeinate : oui"` to the `want` list.
   - In `TestSnapshot_formIsTheCreationForm`: add `"caffeinate"` and `"[oui] non"` to the `want` list.
3. In `internal/tui/model_test.go`: assert detail view renders `"caffeinate : non"` when selected automation has `Caffeinate: false` and `"caffeinate : oui"` when `true`.

- [ ] **Step 2: Run TUI tests to verify they fail**

Run: `go test -count=1 ./internal/tui/...`
Expected: FAIL (`labelCaffeinate` undefined, `TestDemoRegistry_matchesTheExamples` mismatch, missing `"caffeinate : oui"`).

- [ ] **Step 3: Implement TUI form field, help paragraph, and detail line**

- In `internal/tui/form.go`:
  - Add `labelCaffeinate = "caffeinate"` after `labelPrecheck`.
  - Add `boolOptions = []formOption{{"true", "oui"}, {"false", "non"}}`.
  - In `newForm`: set `Caffeinate: true` in the `creating` defaults struct; append `{label: labelCaffeinate, kind: fieldChoice, value: strconv.FormatBool(a.Caffeinate), options: boolOptions}` right after `labelPrecheck` and before `labelPrompt`.
  - In `form.value()`: set `a.Caffeinate = f.text(labelCaffeinate) == "true"`.
  - Verify form height at `62x20` (`TestForm_footerKeepsEveryKeyAt62Columns`) and `100x24` (`TestSnapshot_fitsTheSizeAndKeepsTheProfile`); if the 1-line addition makes the creation form exceed 20 lines at `62x20`, adjust form rendering/clipping cleanly without losing keys or breaking existing layout tests.
- In `internal/tui/form_help.go`:
  - Add `labelCaffeinate` entry in `helpTexts()` in French (matching existing tone and including `"Exemple : oui, la valeur proposée."`): explains `oui` holds `caffeinate -i -s` during execution (idle sleep + AC maintenance wake) and defers scheduled runs while the MacBook lid is closed on battery within `rattrapage (min)`; `non` disables both; notes macOS cannot keep a closed-lid battery Mac awake without admin privileges.
- In `internal/tui/views.go`:
  - Add helper `boolLabel(v bool) string` returning `"oui"` / `"non"` (or inline), and write `b.WriteString("caffeinate : " + boolLabel(a.Caffeinate) + "\n")` in `detailLines` immediately after `pré-vérification : ...`.

- [ ] **Step 4: Run full Go verification suite**

Run: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: All commands exit 0, every Go package passes with zero failures (including `TestHelpTexts_coverEveryField`, `TestForm_footerKeepsEveryKeyAt62Columns`, `TestSnapshot_fitsTheSizeAndKeepsTheProfile`, and `TestDemoRegistry_matchesTheExamples`).

- [ ] **Step 5: Commit**

```bash
git add internal/tui/form.go internal/tui/form_help.go internal/tui/views.go internal/tui/form_test.go internal/tui/form_help_test.go internal/tui/model_test.go internal/tui/snapshot_test.go
git commit -m "feat(tui): expose caffeinate option in form, help, and detail pane"
```

---

### Task 6: Documentation Obligations, ADR, TUI Snapshots, `README.md`, and `AGENTS.md`

**Files:**
- Create: `docs/src/content/docs/decisions/sleep-and-caffeinate.md`
- Modify: `docs/src/content/docs/reference/toml-fields.md`
- Modify: `docs/src/content/docs/get-started/requirements.md`
- Modify: `docs/src/content/docs/concepts/run-lifecycle.md`
- Modify: `docs/src/content/docs/concepts/terminal-ui.mdx`
- Modify: `docs/src/content/docs/guides/launchd.md`
- Modify: `docs/src/content/docs/guides/troubleshooting.md`
- Modify: `docs/src/assets/captures/list.html`, `docs/src/assets/captures/form.html` (and `history.html` if regenerated)
- Modify: `README.md`
- Modify: `AGENTS.md`

**Interfaces:**
- Consumes: all finalized symbols, French log/UI strings, TOML key `caffeinate`, and TUI snapshot output from Tasks 1–5.
- Produces: complete English documentation matching the codebase, passing `pnpm test`, `pnpm verify:reference`, `pnpm snapshots:check`, `pnpm build`, and `pnpm check:dist`, plus updated `AGENTS.md` guardrails.

- [ ] **Step 1: Run `verify:reference` and `snapshots:check` before doc edits to observe the expected drift**

Run (from `docs/`): `pnpm verify:reference; pnpm snapshots:check`
Expected: `verify:reference` fails reporting `missing TOML field "caffeinate"` and `snapshots:check` fails reporting drifted `list` and `form` views.

- [ ] **Step 2: Update reference, guides, concepts, ADR, `README.md`, and `AGENTS.md`**

1. **`docs/src/content/docs/reference/toml-fields.md`**:
   - Update field count (`13` → `14`) and defaulted-key count (`five` → `six`).
   - Insert row `#13` `caffeinate` (`bool`, default `true`) after `precheck_timeout_seconds` and renumber `prompt` to `#14`: document explicit `false` preservation, TUI form/detail exposure (`oui`/`non`), `caffeinate -i -s -w <pid>` inhibition during runs, and closed-lid battery deferral in `tick`.
2. **`docs/src/content/docs/get-started/requirements.md`**:
   - Mention built-in macOS power tools (`/usr/bin/caffeinate`, `/usr/bin/pmset`, `/usr/sbin/ioreg`) under Platform and toolchain.
   - Add a **Power and sleep obligations on macOS** section covering: AC power (awake or `DarkWake` kept awake by `caffeinate -i -s`), battery lid-open awake (`caffeinate -i`), battery lid-closed (macOS blocks non-root sleep prevention → `tick` defers `caffeinate = true` launches until wake/AC within `grace_minutes`, so unattended laptop schedules require AC power or an adequate `grace_minutes` catch-up window), and the documented known limit (lid-open battery idle-sleep `DarkWake` is not detected by clamshell state).
3. **`docs/src/content/docs/concepts/run-lifecycle.md`**:
   - Add sleep inhibition acquisition (`caffeinate -i -s -w <pid>`) after opening `journal.log` and before `precheck`, released via `defer`, with graceful warning (`avertissement : caffeinate impossible (...)`) on start failure.
   - Add a concise note/section on `tick` closed-lid battery deferral (checked lazily once per tick for `caffeinate = true` due slots within `grace_minutes` and not already running, leaving `next_at` unconsumed until real wake or `grace_minutes` expiry).
4. **`docs/src/content/docs/concepts/terminal-ui.mdx`**:
   - Include `caffeinate` in the detail pane metadata list and form field summary (translating `oui` / `non` to *yes / no*).
5. **`docs/src/content/docs/guides/launchd.md`**:
   - Add a **Sleep, `DarkWake`, and battery deferral** section explaining why `launchd` wakes in `DarkWake`, how `caffeinate -i -s` behaves on AC vs battery, and the `launchd.log` entry `<slug>: reportée (capot fermé sur batterie, planifiée HH:MM)` *(deferred: lid closed on battery, scheduled `HH:MM`)*.
6. **`docs/src/content/docs/guides/troubleshooting.md`**:
   - Add troubleshooting entries for: runs interrupted by sleep (`ECONNRESET` / `Request timed out` with empty `rapport.md` after 1+ h), `avertissement : caffeinate impossible (...)`, and `reportée (capot fermé sur batterie, planifiée HH:MM)` in `launchd.log`.
7. **`docs/src/content/docs/decisions/sleep-and-caffeinate.md`** (new file):
   - Frontmatter: `title: Sleep prevention with caffeinate and battery deferral`, `description: ...`, `sidebar: { order: 6 }`.
   - Cover: the decision, macOS power mechanics (`PrevIdle` vs `PreventSystemSleep` vs `Maintenance Sleep`), why an injected `-w <pid>` guardian beat argv-wrapping and `cgo`, why `pmset -g ps` + `ioreg` beat `pmset -g log`, graceful degradation / fail-open policy, and `Source of truth` footer citing `internal/power/power.go`, `internal/runner/runner.go`, `internal/runner/tick.go`, `internal/cli/cli.go`, `internal/tui/tui.go`.
8. **`README.md`**:
   - Update Requirements (`launchd`, `osascript`, `caffeinate` / `pmset` / `ioreg`) and add one concise sentence explaining built-in sleep prevention (`caffeinate`) and closed-lid battery catch-up.
   - Update Repository layout comment on `internal/` to mention `power`.
9. **`AGENTS.md`**:
   - Under **Runtime safety**: add `caffeinate`, `pmset`, and `ioreg` to the list of external binaries that tests must stub (never hold live host sleep assertions or probe host power state in tests).
   - Under **Verification**: add `pnpm snapshots:check` to the Docs verification command and add a **Documentation obligations** bullet stating that any new TOML option, CLI/TUI field, or macOS runtime requirement must update the corresponding `docs/` pages (reference, guides, and `decisions/` when architectural) and pass all docs checks.

- [ ] **Step 3: Regenerate TUI captures**

Run (from `docs/`): `pnpm snapshots`
Expected: `snapshots: wrote docs/src/assets/captures/{list,history,form}.html`.

- [ ] **Step 4: Run full docs and Go verification gates**

Run (from `docs/`): `pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`
Run (from repo root): `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
Expected: Every check passes with exit code 0.

- [ ] **Step 5: Commit**

```bash
git add docs/src/content/docs/reference/toml-fields.md docs/src/content/docs/get-started/requirements.md docs/src/content/docs/concepts/run-lifecycle.md docs/src/content/docs/concepts/terminal-ui.mdx docs/src/content/docs/guides/launchd.md docs/src/content/docs/guides/troubleshooting.md docs/src/content/docs/decisions/sleep-and-caffeinate.md docs/src/assets/captures/ README.md AGENTS.md
git commit -m "docs: document caffeinate option, macOS sleep obligations, and ADR"
```
