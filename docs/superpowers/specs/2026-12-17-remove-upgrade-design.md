# Removing `automation upgrade`

## Intent

`automation upgrade` only served `go install` builds and refused Homebrew binaries. With Homebrew
as the served install path (and `go install …@latest` a one-liner for the other route), the
command has no target left: remove it from the binary and from every documentation surface, and
ship the removal as v0.2.0 (breaking command-line change). Decided on 2026-12-17.

## Goals

- `automation upgrade` is no longer a subcommand: the help does not list it and the dispatcher
  treats it as an unknown command (exit `2`, usage on stderr).
- `automation version` keeps its behaviour, including the tag injected at build time.
- The one update path is Homebrew (`brew upgrade automation`); a `go install` build updates with
  `go install github.com/joyearnaud/automations/cmd/automation@latest`, then `automation install`
  to kickstart the loaded clock.

## Non-goals

- Changing `install`, `uninstall`, `version` or the notifier.
- A migration command for existing `go install` users: the changelog's *Removed* entry and the
  install guide carry the replacement.

## Approaches considered

1. **Keep the command for `go install` builds** (status quo): one more code path to test and
   document for a route that is no longer the recommended one.
2. **Remove it everywhere** (chosen): less code, one documented update path, a clear breaking
   change recorded in the changelog and the ADR.

## Design

- Delete `internal/cli/upgrade.go` (no other file uses its helpers) and its tests; move the
  version tests it hosted to `internal/cli/version_test.go`. Drop the `upgrade` case and help
  line from `internal/cli/cli.go`. `go mod tidy` removes `golang.org/x/mod` if nothing else
  imports it.
- `README.md`, `docs/` (install guide, requirements, CLI reference, troubleshooting, both ADRs,
  changelog *Removed*) and `AGENTS.md` stop describing the command and give the replacement
  for `go install` builds. ADR `go-install-upgrade` is marked superseded.
- Release v0.2.0 per `AGENTS.md`: changelog section, annotated tag, GoReleaser publishes binaries,
  GitHub release and the Homebrew formula.
