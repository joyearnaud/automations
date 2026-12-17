# Homebrew Distribution Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make `automation` installable and upgradable through Homebrew from `joyearnaud/homebrew-tap` with prebuilt darwin binaries, while keeping `go install` as the other supported path.

**Architecture:** A tag-triggered GoReleaser workflow builds `darwin/amd64` and `darwin/arm64` binaries with the version injected by ldflags and pushes `Formula/automation.rb` to the tap repository. `automation upgrade` learns to recognise a binary inside a Homebrew Cellar and refuses to overwrite it. Docs, ADR and changelog follow.

**Tech Stack:** Go, GoReleaser v2, GitHub Actions, Homebrew 7 tap trust, Astro Starlight docs (`pnpm@12.29.0`).

**Spec:** `docs/superpowers/specs/2026-12-17-homebrew-distribution-design.md`

## Global Constraints

- Language split: CLI/TUI messages in French; code, comments, commits, `README.md`, `docs/` in English.
- Go gate: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
- Docs gate (from `docs/`, wrap with `mise exec node@22 --` if host Node differs): `pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`
- Tests must never touch host `launchd`, `~/.config/automations/`, or shell out to `go`, `launchctl`.
- Exact French message for the refusal: `automation est installé par Homebrew : lancez « brew upgrade automation »`
- Injected version variable: `internal/cli.injectedVersion`; ldflag: `-X github.com/joyearnaud/automations/internal/cli.injectedVersion={{ .Version }}`
- Release asset archives: tar.gz named `automation_{{ .Version }}_{{ .Os }}_{{ .Arch }}`, containing `automation`.

## Review Focus

1. **Symlinked Homebrew binary**: `/opt/homebrew/bin/automation` is a symlink into `/opt/homebrew/Cellar/automation/<ver>/bin/automation`; `os.Executable` may return the link, so the check must resolve symlinks before matching (pinned in Task 2).
2. **Other Cellar paths**: `/usr/local/Cellar/automation/...` (Intel prefix) and custom prefixes must be recognised; a `Cellar/othertool/...` path must not (pinned in Task 2).
3. **Injected version wins**: a release binary reports `automation v0.1.9`, not `développement`, and `versionString` behaviour for `go install` builds is untouched (pinned in Task 1).
4. **Upgrade refusal is silent about go**: no `go` call, no `launchctl` call, no binary touch when the binary is Homebrew-managed (pinned in Task 2).
5. **Unresolvable executable path**: `automation upgrade` proceeds normally when `executablePath` fails (pinned in Task 2).

---

## File Structure

- `internal/cli/version.go` — add `injectedVersion` and make `buildVersion` prefer it.
- `internal/cli/upgrade.go` — add `homebrewManaged(path string) bool` and the early refusal in `upgrade`.
- `internal/cli/upgrade_test.go` — tests for injected version, `homebrewManaged`, and refusal cases.
- `.goreleaser.yaml` (new) — builds, archives, checksums, release, brews publishing.
- `.github/workflows/release.yml` (new) — run GoReleaser on `v*` tags.
- Tap repository `joyearnaud/homebrew-tap` (new, outside this repo) — README with Homebrew 7 install steps.
- `README.md`, `docs/src/content/docs/get-started/install.md`, `docs/src/content/docs/reference/cli.md`, `docs/src/content/docs/decisions/go-install-upgrade.md`, `docs/src/content/docs/decisions/homebrew-distribution.md` (new), `docs/src/content/docs/changelog.md`.

### Task 1: Version injected by ldflags

**Files:**
- Modify: `internal/cli/version.go`
- Test: `internal/cli/upgrade_test.go`

**Interfaces:**
- Produces: package variable `var injectedVersion string` in `internal/cli`; `buildVersion() string` returns it when non-empty.

- [ ] **Step 1: Write the failing test** in `internal/cli/upgrade_test.go`:

```go
func TestBuildVersion_injected(t *testing.T) {
	orig := injectedVersion
	t.Cleanup(func() { injectedVersion = orig })
	injectedVersion = "v0.1.9"
	stubBuildInfo(t, &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}})
	if got := buildVersion(); got != "v0.1.9" {
		t.Errorf("buildVersion = %q, want %q", got, "v0.1.9")
	}
}
```

- [ ] **Step 2: Run it and confirm it fails** (`go test ./internal/cli -run TestBuildVersion_injected` — undefined `injectedVersion`).

- [ ] **Step 3: Implement** in `internal/cli/version.go`: add `var injectedVersion string` with a comment saying GoReleaser sets it with `-ldflags -X`; at the top of `buildVersion()` return `injectedVersion` when it is not empty.

- [ ] **Step 4: Run the Go gate**; then commit: `git add internal/cli/version.go internal/cli/upgrade_test.go && git commit -m "feat(version): accept a version injected at build time"`.

### Task 2: Upgrade refuses a Homebrew-managed binary

**Files:**
- Modify: `internal/cli/upgrade.go`
- Test: `internal/cli/upgrade_test.go`

**Interfaces:**
- Produces: `func homebrewManaged(exe string) bool`.
- `upgrade(stdout, stderr io.Writer) int` calls `executablePath()` first; when it succeeds and `homebrewManaged(exe)` is true, writes the exact refusal line to `stderr` and returns `1` with no other call.

- [ ] **Step 1: Write the failing tests** in `internal/cli/upgrade_test.go`:

```go
func TestHomebrewManaged(t *testing.T) {
	for _, c := range []struct {
		path string
		want bool
	}{
		{"/opt/homebrew/Cellar/automation/0.1.9/bin/automation", true},
		{"/usr/local/Cellar/automation/0.1.9/bin/automation", true},
		{"/opt/homebrew/Cellar/othertool/0.1.9/bin/othertool", false},
		{"/Users/x/go/bin/automation", false},
	} {
		if got := homebrewManaged(c.path); got != c.want {
			t.Errorf("homebrewManaged(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}
```

Add `TestUpgrade_refusesHomebrewBinary`: create `tmp/Cellar/automation/0.1.9/bin/automation` as a real file, set `executablePath` to it, stub build info and `goRun` (recording calls), run `upgrade`; expect code `1`, stdout empty, stderr `"automation est installé par Homebrew : lancez « brew upgrade automation »\n"`, zero go calls. Add a second subtest where `executablePath` returns a symlink to that file in another directory and expects the same refusal.

- [ ] **Step 2: Run them and confirm they fail.**

- [ ] **Step 3: Implement** in `internal/cli/upgrade.go`:
  - `homebrewManaged`: resolve symlinks with `filepath.EvalSymlinks` (on error keep the original path), split `filepath.Clean` on `filepath.Separator`, return true when a component equals `"Cellar"` and the next component equals `"automation"`.
  - In `upgrade`, before `buildVersion()` / `goLatest`: resolve `executablePath()`; ignore an error; if `homebrewManaged(exe)` print the refusal on `stderr` and `return 1`.

- [ ] **Step 4: Run the Go gate**; commit: `git add internal/cli/upgrade.go internal/cli/upgrade_test.go && git commit -m "feat(upgrade): refuse to overwrite a Homebrew-managed binary"`.

### Task 3: Release pipeline and tap repository

**Files:**
- Create: `.goreleaser.yaml`
- Create: `.github/workflows/release.yml`
- Outside repo: create `joyearnaud/homebrew-tap` public with a `README.md` (tap steps) and empty `Formula/` (or README only; GoReleaser creates the file).

- [ ] **Step 1: Write `.goreleaser.yaml`** (GoReleaser v2, `version: 2`): single build of `./cmd/automation` with `CGO_ENABLED=0`, `goos: [darwin]`, `goarch: [amd64, arm64]`, `ldflags: -s -w -X github.com/joyearnaud/automations/internal/cli.injectedVersion={{ .Version }}`; archives tar.gz named `automation_{{ .Version }}_{{ .Os }}_{{ .Arch }}` wrapping the `automation` binary; checksum file; GitHub release; `brews` publishing to `joyearnaud/homebrew-tap` (`directory: Formula`, token from `TAP_GITHUB_TOKEN`, `homepage`, `description`, `license: MIT`, `install: bin.install "automation"`, `test: system "#{bin}/automation", "version"`).
- [ ] **Step 2: Write `.github/workflows/release.yml`**: `on: push: tags: ["v*"]`, `permissions: contents: write`, `actions/checkout@v7` with `fetch-depth: 0`, `actions/setup-go@v7` with `go-version-file: go.mod`, run GoReleaser (`goreleaser/goreleaser-action@v6` or current) with `args: release --clean`, env `GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}` and `TAP_GITHUB_TOKEN: ${{ secrets.TAP_GITHUB_TOKEN }}`.
- [ ] **Step 3: Validate the config** with `go run github.com/goreleaser/goreleaser/v2@latest check` (network, bounded timeout); if the tool cannot run here, verify keys against GoReleaser v2 docs and record that check was skipped.
- [ ] **Step 4: Create the tap repository** with `gh repo create joyearnaud/homebrew-tap --public --description "Homebrew formulae for joyearnaud tools"`, add its `README.md` giving `brew tap joyearnaud/tap` then `brew install joyearnaud/tap/automation` and the trust note (`brew trust --formula joyearnaud/tap/automation` for short-name installs), commit and push. Do not create the `TAP_GITHUB_TOKEN` secret: report that the user must supply it (`gh secret set TAP_GITHUB_TOKEN`).
- [ ] **Step 5: Commit** the workflow files in the repo: `git add .goreleaser.yaml .github/workflows/release.yml && git commit -m "build(release): publish prebuilt binaries and the Homebrew formula on tags"`.

### Task 4: Documentation and ADR

**Files:**
- Modify: `README.md`
- Modify: `docs/src/content/docs/get-started/install.md`
- Modify: `docs/src/content/docs/reference/cli.md`
- Modify: `docs/src/content/docs/decisions/go-install-upgrade.md`
- Create: `docs/src/content/docs/decisions/homebrew-distribution.md`
- Modify: `docs/src/content/docs/changelog.md`

- [ ] **Step 1:** README Install: add Homebrew alternative (`brew tap joyearnaud/tap`, `brew install joyearnaud/tap/automation`) then `automation install`; note `go install` remains and which update command each install follows.
- [ ] **Step 2:** `install.md`: add the Homebrew steps as an alternative path for step 1/2 (`PATH` already handled by Homebrew), and in step 5 document `brew upgrade automation` plus the refusal of `automation upgrade`.
- [ ] **Step 3:** `reference/cli.md`: add the Homebrew refusal sentence and exit `1` case to the `upgrade` row and exit-code table.
- [ ] **Step 4:** new ADR `homebrew-distribution.md` (sidebar order after `go-install-upgrade`, description of the release pipeline, tap, trust, refusal); amend `go-install-upgrade.md` "Why not prebuilt binaries or a Homebrew tap" to say prebuilt binaries and a tap now exist for Homebrew while `go install` remains the update path for Go-installed binaries.
- [ ] **Step 5:** changelog Unreleased: Homebrew install/update entry and the `automation upgrade` refusal.
- [ ] **Step 6:** run the docs gate and the Go gate; commit: `git add README.md docs/src/content/docs && git commit -m "docs: document Homebrew installation and update"`.

### Task 5: Whole-branch verification

- [ ] **Step 1:** Go gate green.
- [ ] **Step 2:** Docs gate green (`snapshots:check` included, no snapshots expected to change).
- [ ] **Step 3:** Confirm tap repo exists and the release workflow YAML parses (`ruby -ryaml -e 'YAML.load_file(".github/workflows/release.yml")'`).
- [ ] **Step 4:** Report the two remaining manual items: `TAP_GITHUB_TOKEN` secret, and pushing a tag to publish the first formula.
