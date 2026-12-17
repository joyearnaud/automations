# Homebrew distribution

## Intent

Make `automation` installable and upgradable through Homebrew from a personal tap, without
dropping the existing `go install` path (`automation upgrade` keeps working for Go-installed
binaries). Chosen on 2026-12-17 to widen the install options beyond the Go toolchain.

## Goals

- `brew install joyearnaud/tap/automation` installs a prebuilt darwin binary (arm64 and amd64)
  for the latest tagged release, without a Go toolchain on the user's Mac.
- Each `vX.Y.Z` tag publishes the release binaries and updates the formula in the tap repo
  automatically.
- `automation upgrade` refuses to overwrite a Homebrew-managed binary and points to
  `brew upgrade automation` instead.

## Non-goals

- Submitting to homebrew-core (`joyearnaud/homebrew-tap` stays a third-party tap requiring
  Homebrew 6+/7 tap trust).
- Linux builds, code signing or notarisation of the binaries.
- Prebuilt binaries self-updating (`automation upgrade` still shells out to `go install` for
  Go-installed binaries only).

## Approaches considered

1. **Source formula in a tap** (`depends_on "go" => :build`): no release pipeline, but still
   requires the Go toolchain and a formula bump per release. Rejected: the reason to offer
   Homebrew is install without Go.
2. **Prebuilt binaries via GoReleaser, formula pushed to `joyearnaud/homebrew-tap`** (chosen):
   installs in seconds with no toolchain; cost is one release workflow and one repository
   secret (`TAP_GITHUB_TOKEN`, write access on the tap repo).
3. **homebrew-core submission**: no tap or trust step, but long review and notability bar
   unrelated to this change.

## Design

### Release pipeline

- `.goreleaser.yaml`: build `./cmd/automation` for `darwin/amd64` and `darwin/arm64`,
  `CGO_ENABLED=0`, strip symbols, inject the tag into the binary, tar.gz archives named with
  the OS/arch, checksum file, GitHub release, and `brews` publishing `Formula/automation.rb` to
  `joyearnaud/homebrew-tap` with token from `TAP_GITHUB_TOKEN`.
- `.github/workflows/release.yml`: on tags `v*`, run GoReleaser with `fetch-depth: 0`.
- The formula's `test do` runs `automation version`.
- The tap repo `joyearnaud/homebrew-tap` is created public with a README giving the Homebrew 7
  install steps (`brew tap joyearnaud/tap`, then `brew install joyearnaud/tap/automation` —
  installing the fully qualified name trusts only that formula). Existing `v0.1.8` has no
  binary assets, so the first formula is published by the next tag; backfilling `v0.1.8` is not
  part of this change.

### Version stamping

`go build` from a checkout stamps no module version (`développement`), so GoReleaser injects
the tag with `-ldflags -X`. `internal/cli/buildVersion` prefers that injected value when set;
`versionString` and the tests of `go install` builds stay unchanged.

### Homebrew-managed upgrade

`internal/cli/upgrade.go` checks the resolved executable path before querying `go`: when it
sits under a Homebrew Cellar for `automation` (any prefix, e.g.
`/opt/homebrew/Cellar/automation/<version>/bin/automation`), the command prints
`automation est installé par Homebrew : lancez « brew upgrade automation »` on stderr and exits
`1` without running `go`, touching the binary or relaunching the clock.

### Documentation

- README Install section: Homebrew as an alternative to `go install` (tap, trust, first
  `automation install`).
- `docs/src/content/docs/get-started/install.md`: Homebrew path with its update flow.
- `docs/src/content/docs/reference/cli.md`: `upgrade` refusal case and exit code.
- New ADR `docs/src/content/docs/decisions/homebrew-distribution.md`; `go-install-upgrade.md`
  amended to point at it.
- `docs/src/content/docs/changelog.md` under Unreleased.
- Regenerate TUI snapshots only if a view changes (none planned).

## Open items for the implementation

- Exact injected variable name and GoReleaser config keys against the installed GoReleaser
  version.
- Whether `brew trust --formula` is needed in addition to the fully qualified install in the
  Tap Trust docs; verify against Homebrew 7 locally.
