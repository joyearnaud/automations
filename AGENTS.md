# AGENTS.md — automations

Repo-specific guardrails for `github.com/joyearnaud/automations`.

## Runtime safety

- Never run `automation install`, `automation uninstall`, or `automation tick` against the host's
  live `launchd` clock or `~/.config/automations/`. Tests and development runs must isolate state
  in temporary directories and stub external binaries (`pi`, `ante`, `osascript`, `caffeinate`,
  `pmset`, `ioreg`) so tests never hold live host sleep assertions or probe host power hardware.

## Language split

- CLI/TUI messages, help output, and user-facing errors are in French.
- Code, comments, commits, `README.md`, and the `docs/` Astro Starlight site are in English
  (translate French UI labels wherever cited).

## Verification

- Go: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./... && go build ./...`
  Tests must pass with no host `pi`, `ante`, `caffeinate`, `pmset`, or `ioreg` binary on `PATH`.
- Docs (`docs/`, Node `>=22.23.4`, `pnpm@12.29.0`; wrap with `mise exec node@22 --` if host Node
  differs): `pnpm test && pnpm verify:reference && pnpm snapshots:check && pnpm build && pnpm check:dist`.
- Documentation obligations: any new TOML option, CLI/TUI field, or macOS runtime requirement must
  update the corresponding `docs/` reference and guide pages (plus an ADR in
  `docs/src/content/docs/decisions/` when architectural), regenerate TUI captures when views change,
  and pass every verification command above.
