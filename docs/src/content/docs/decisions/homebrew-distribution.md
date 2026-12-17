---
title: Distributing through Homebrew
description: Why releases publish prebuilt darwin binaries and a Homebrew formula in joyearnaud/homebrew-tap, and why automation upgrade refuses a Homebrew-managed binary.
sidebar:
  order: 9
---

## Decision

Each annotated `vX.Y.Z` tag triggers a release workflow that runs GoReleaser:

- It cross-compiles `./cmd/automation` for `darwin/amd64` and `darwin/arm64` with `CGO_ENABLED=0`, archives each as `automation_<version>_<os>_<arch>.tar.gz`, and writes `checksums.txt`.
- It creates the GitHub release with those assets and pushes `Formula/automation.rb` to the [`joyearnaud/homebrew-tap`](https://github.com/joyearnaud/homebrew-tap) repository through the `TAP_GITHUB_TOKEN` secret.
- The tag is injected with `-ldflags -X github.com/joyearnaud/automations/internal/cli.injectedVersion=<tag>`: a `go build` from a checkout carries no module version, so without injection a release binary would report `développement`. `automation version` prints the injected value first; `go install` builds keep reading `debug.ReadBuildInfo`.

Users install with `brew tap joyearnaud/tap` then `brew install joyearnaud/tap/automation`. Homebrew 6 and later require tap trust: installing the fully qualified name trusts only that formula; installing by short name requires `brew trust --formula joyearnaud/tap/automation` first.

`automation upgrade` refuses a binary Homebrew manages. Before querying `go`, it resolves the running executable's path (`os.Executable`, symlinks followed) and checks for a `Cellar/automation/` component. When found, it prints `automation est installé par Homebrew : lancez « brew upgrade automation »` on stderr and exits `1`, without touching the binary, the clock, or `go`.

## Why prebuilt binaries in a tap

The `go install` path documented in [Updating through go install at the latest tag](/automations/decisions/go-install-upgrade/) requires a Go toolchain at or above `go.mod`'s version. A tap formula that built from source would keep that requirement while adding a second repository; prebuilt binaries let Homebrew users install without Go, and `brew upgrade automation` handles updates.

The alternative, `homebrew_casks` (the section GoReleaser recommends over `brews` since v2.16), was not used: casks install applications and trigger macOS quarantine on unsigned binaries, while a formula installs unsigned CLI binaries directly. `brews` still validates with a soft-deprecation warning; if a future major GoReleaser removes it, the formula moves to a cask with a quarantine-removal hook.

## Why upgrade refuses instead of calling brew

`brew upgrade` owns the Cellar file and the formula pin. Running `go install` over it would leave the installed version out of step with the formula, and a later `brew upgrade` would either skip the upgrade or reinstall over the Go-built binary. Refusing with the exact command costs one manual step and keeps `brew` the single owner of files it installed.

## Limits

- The tap is a third-party tap; Homebrew trusts it only after `brew trust` or a fully qualified install. A release on `homebrew-core` is not planned.
- Binaries are unsigned and not notarised; Gatekeeper does not block binaries installed by a formula, but copying them elsewhere may need `xattr -cr`.
- `brew upgrade automation` does not relaunch the clock; the plist points at the Homebrew-linked path, so the next tick runs the new binary.

---

*Source of truth: `.goreleaser.yaml`, `.github/workflows/release.yml`, `internal/cli/version.go`, `internal/cli/upgrade.go`, `joyearnaud/homebrew-tap`.*
