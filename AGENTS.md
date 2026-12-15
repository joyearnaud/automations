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

## After a push or a finished branch

A push to `main`, a merge, or the end of a worktree or branch is complete when both wikis say
what the code now does:

1. **Documentation site** (the wiki: `docs/`, deployed to GitHub Pages on every push to `main`):
   the push meets the documentation obligations above, then the `Deploy docs` run of the pushed
   commit is watched to its end (`gh run list --workflow deploy-docs.yml --commit <sha>`, then
   `gh run watch <id>`). A red run is fixed before anything else; a green one is confirmed by
   fetching one changed page under `https://joyearnaud.github.io/automations/` and finding the
   new text in it.
2. **Notes vault** (`~/Project/notes`, the Logseq graph): one bullet per pushed batch under
   *Présentation* in `pages/Automations.md` ("Lot du <date> : … — poussé sur `main`", the site
   and the installed binary when they change) and one top-level block in today's
   `journals/YYYY_MM_DD.md` linked to `[[Automations]]`; that repo's `AGENTS.md` and the
   `logseq-daily` skill govern the format.
