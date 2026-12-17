---
title: Distributing through Homebrew
description: Why releases publish prebuilt darwin binaries and a Homebrew formula in joyearnaud/homebrew-tap, and why the upgrade subcommand was removed in v0.2.0.
sidebar:
  order: 9
---

## Decision

Each annotated `vX.Y.Z` tag triggers a release workflow that runs GoReleaser:

- It cross-compiles `./cmd/automation` for `darwin/amd64` and `darwin/arm64` with `CGO_ENABLED=0`, archives each as `automation_<version>_<os>_<arch>.tar.gz`, and writes `checksums.txt`.
- It creates the GitHub release with those assets and pushes `Formula/automation.rb` to the [`joyearnaud/homebrew-tap`](https://github.com/joyearnaud/homebrew-tap) repository through the `TAP_GITHUB_TOKEN` secret.
- The tag is injected with `-ldflags -X github.com/joyearnaud/automations/internal/cli.injectedVersion=<tag>`: a `go build` from a checkout carries no module version, so without injection a release binary would report `développement`. `automation version` prints the injected value first; `go install` builds keep reading `debug.ReadBuildInfo`.

Users install with `brew tap joyearnaud/tap` then `brew install joyearnaud/tap/automation`. Homebrew 6 and later require tap trust: installing the fully qualified name trusts only that formula; installing by short name requires `brew trust --formula joyearnaud/tap/automation` first.

`automation upgrade` was removed in v0.2.0: from that release on, the command prints the usage like any unknown command. Updating is `brew upgrade automation` for a Homebrew install, and `go install github.com/joyearnaud/automations/cmd/automation@latest` followed by `automation install` for a `go install` build.

## Why prebuilt binaries in a tap

The `go install` path documented in [Updating through go install at the latest tag](/automations/decisions/go-install-upgrade/) requires a Go toolchain at or above `go.mod`'s version. A tap formula that built from source would keep that requirement while adding a second repository; prebuilt binaries let Homebrew users install without Go, and `brew upgrade automation` handles updates.

The alternative, `homebrew_casks` (the section GoReleaser recommends over `brews` since v2.16), was not used: casks install applications and trigger macOS quarantine on unsigned binaries, while a formula installs unsigned CLI binaries directly. `brews` still validates with a soft-deprecation warning; if a future major GoReleaser removes it, the formula moves to a cask with a quarantine-removal hook.

## Why upgrade was removed

`brew upgrade` owns the Cellar file and the formula pin, so a self-update command could only refuse on the install path Homebrew serves; its one remaining target was the `go install` route, which `go install …@latest` updates in one line. Until v0.1.9 the command refused Homebrew binaries after resolving the running path; a command that refuses where the tool is installed and duplicates a one-liner elsewhere cost more code, tests and documentation than it returned.

## Limits

- The tap is a third-party tap; Homebrew trusts it only after `brew trust` or a fully qualified install. A release on `homebrew-core` is not planned.
- Binaries are unsigned and not notarised; Gatekeeper does not block binaries installed by a formula, but copying them elsewhere may need `xattr -cr`.
- `brew upgrade automation` does not relaunch the clock; the plist points at the Homebrew-linked path, so the next tick runs the new binary.

---

*Source of truth: `.goreleaser.yaml`, `.github/workflows/release.yml`, `internal/cli/version.go`, `joyearnaud/homebrew-tap`.*
