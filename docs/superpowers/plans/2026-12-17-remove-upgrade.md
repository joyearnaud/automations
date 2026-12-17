# Removing `automation upgrade` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Remove the `upgrade` subcommand from the binary and from every documentation surface, then release v0.2.0.

**Architecture:** Deletion only: `internal/cli/upgrade.go` and its tests go, the version tests move to `version_test.go`, the dispatcher and help drop the command. Docs name `brew upgrade automation` as the update path and `go install …@latest` for Go builds.

**Tech Stack:** Go, Astro Starlight docs (`docs/`), GoReleaser release workflow.

**Spec:** `docs/superpowers/specs/2026-12-17-remove-upgrade-design.md`

## Global Constraints

- Language split: CLI messages in French; code, comments, commits, `README.md`, `docs/`, `AGENTS.md` in English.
- Go gate: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
- Docs gate (from `docs/`, with `mise exec node@22 --`): `pnpm install --frozen-lockfile && pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`
- `automation version` output is unchanged (`automation <version>`), injected tag first.

## Review Focus

1. Unknown-command path: `automation upgrade` exits `2` with the usage on stderr, like any unknown command (pinned in Task 1).
2. No orphan reference: `rg -n 'upgrade'` in `internal/`, `cmd/`, `README.md`, `docs/src/content/docs`, `AGENTS.md` only hits `brew upgrade` or the historical ADR/changelog text (checked in Task 2).
3. Dependency hygiene: `go.mod` no longer requires `golang.org/x/mod` when unused (Task 1).
4. `verify-reference` stays green: the CLI reference lists exactly the remaining subcommands (Task 2).

---

### Task 1: Remove the subcommand

**Files:**
- Delete: `internal/cli/upgrade.go`, `internal/cli/upgrade_test.go`
- Modify: `internal/cli/cli.go`, `internal/cli/version.go`, `internal/cli/cli_test.go`, `go.mod`, `go.sum`
- Create: `internal/cli/version_test.go` (hosts `TestVersionString`, `TestVersion`, `TestBuildVersion_injected`, `stubBuildInfo`)

- [ ] **Step 1: Write the failing test** in `internal/cli/cli_test.go`: drop `"upgrade"` from the two lists and add

```go
// TestRun_upgradeIsUnknown: the subcommand was removed in v0.2.0; the
// dispatcher treats it like any unknown command.
func TestRun_upgradeIsUnknown(t *testing.T) {
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"upgrade"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "Usage") {
		t.Errorf("upgrade: exit = %d, stderr = %q", code, errb.String())
	}
}
```

- [ ] **Step 2: Run it and confirm it fails** (`go test ./internal/cli -run TestRun_upgradeIsUnknown`).
- [ ] **Step 3: Implement**: delete the two files, create `version_test.go` with the four version tests and `stubBuildInfo`, remove the `case "upgrade"` block and help line from `cli.go`, fix the `Run` doc comment and the `version.go` comment, run `go mod tidy`.
- [ ] **Step 4: Run the Go gate**; commit: `git add -A internal/cli go.mod go.sum && git commit -m "feat(cli)!: remove the upgrade subcommand"`.

### Task 2: Documentation

**Files:** `README.md`, `docs/src/content/docs/get-started/install.md`, `get-started/requirements.md`, `reference/cli.md`, `guides/troubleshooting.md`, `decisions/go-install-upgrade.md`, `decisions/homebrew-distribution.md`, `changelog.md`, `AGENTS.md`

- [ ] **Step 1:** Update each surface: update path = `brew upgrade automation`; Go builds = `go install …@latest` then `automation install`; changelog gets a `### Removed` bullet under *Unreleased*; ADR `go-install-upgrade` opens with a superseding note; ADR `homebrew-distribution` replaces "Why upgrade refuses" with "Why upgrade was removed".
- [ ] **Step 2:** Run the orphan check: `rg -n -i 'automation upgrade|`upgrade`' README.md docs/src/content/docs AGENTS.md` leaves only `brew upgrade` and the ADR/changelog history lines.
- [ ] **Step 3:** Run the docs gate; commit: `git add -A README.md docs/src/content/docs AGENTS.md && git commit -m "docs: remove automation upgrade, Homebrew is the update path"`.

### Task 3: Release v0.2.0

- [ ] **Step 1:** Rename `## Unreleased` to `## v0.2.0` in the changelog; commit `docs: add v0.2.0 changelog`.
- [ ] **Step 2:** Merge into `main` locally, `git tag -a v0.2.0 -m "v0.2.0 — automation upgrade removed, Homebrew is the update path"`, `git push origin main v0.2.0`.
- [ ] **Step 3:** Watch `Release`, `CI`, `Deploy docs`; verify three assets, the tap formula at 0.2.0, the arm64 binary prints `automation v0.2.0` and `automation upgrade` prints the usage; `brew upgrade automation` on this Mac, then a tick runs.
- [ ] **Step 4:** Notes vault: bullet under *Présentation* and today's journal block.
