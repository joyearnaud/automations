---
title: Updating through go install at the latest tag
description: Why automation upgrade delegated to go install on the published module instead of replacing its own binary from GitHub releases or a Homebrew tap, until its removal in v0.2.0.
sidebar:
  order: 7
---

> **Superseded in v0.2.0:** `automation upgrade` was removed — see [Distributing through Homebrew](/automations/decisions/homebrew-distribution/). A `go install` build updates with `go install github.com/joyearnaud/automations/cmd/automation@latest` followed by `automation install`. The rest of this page records the decision as it stood from v0.1.3 to v0.1.9.

## Decision

A release is an annotated `vX.Y.Z` tag pushed to GitHub, with a GitHub release for its notes and nothing else to publish: the Go module proxy serves the tagged module within minutes. Updating stays on that path:

- `automation version` prints the version the Go toolchain stamped into the binary (`runtime/debug.ReadBuildInfo`): `v0.1.3` for a release, the pseudo-version of a build from a checkout.
- `automation upgrade` asks `go list -m -json github.com/joyearnaud/automations@latest` which version `@latest` is, runs `go install` on the command at that version unless the running build is it or newer, warns when the binary it replaced is not the one that runs, and kickstarts the loaded `launchd` agent. It never writes the plist.

## Why not prebuilt binaries or a Homebrew tap

*Update: prebuilt binaries and a Homebrew tap now exist for Homebrew installs — see [Distributing through Homebrew](/automations/decisions/homebrew-distribution/). The reasoning below governed the `go install` path until the subcommand was removed in v0.2.0.*

- **Prebuilt binaries attached to GitHub releases (goreleaser) plus an install script:** it removes the Go toolchain requirement, but adds a release workflow, checksums, a download-and-replace path to make safe, and a second install layout to document. [Go as the implementation language](/automations/decisions/go-language/) chose `go install` for its one-command distribution.
- **A Homebrew tap:** `brew upgrade` is familiar, but it needs a second repository and a formula per release, and builds from source anyway without bottling infrastructure.
- **Downloading a release asset and replacing its own binary:** the shortest path on paper, but it reimplements what `go install` already does right — replacing a running executable atomically, caching through the proxy, verifying the module — and ties the tool to one download layout.

## Why the version is compared before installing

Without the comparison, `upgrade` on a build made from a checkout after the last tag would "upgrade" it to an older release and silently drop unreleased changes. The comparison uses `golang.org/x/mod/semver`, so a pseudo-version ranks above the release it follows (`v0.1.3-0.2026…` is newer than `v0.1.2`) and below the release it precedes (`v0.1.3`); build metadata such as `+dirty` is ignored. A build Go stamped no version into (`développement`) is always replaced.

## Why the replaced file is checked

`go install` writes to `GOBIN`, or to the first `GOPATH` entry's `bin` folder. When the running binary is another file — a copy, a symlink to elsewhere, the output of a second Go toolchain — the command would announce an update that neither `automation` on `PATH` nor a plist pointing at that file ever runs. `upgrade` compares the two through `os.Stat` and `os.SameFile` (symlinks followed) and warns on stderr; an unverifiable comparison stays silent, since a warning must rest on a verified mismatch.

## Limits

- `upgrade` needs the `go` tool and access to the Go module proxy. It is a user command: `tick` never runs it.
- It relaunches the clock only when the agent is loaded (`launchctl kickstart -k`); an unloaded agent is left that way, since loading it is `automation install`'s job.

---

*Source of truth when the command existed (v0.1.3 to v0.1.9): `internal/cli/upgrade.go`, `internal/cli/version.go`, `internal/cli/install.go`.*
