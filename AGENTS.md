# AGENTS.md — automations

Repo-specific guardrails for `github.com/joyearnaud/automations`.

## Runtime safety

- Never run `automation install`, `automation uninstall`, or `automation tick` against the host's
  live `launchd` clock or `~/.config/automations/`. Tests and development runs must isolate state
  in temporary directories and stub external binaries (`pi`, `ante`, `osascript`, `caffeinate`,
  `pmset`, `ioreg`) so tests never hold live host sleep assertions or probe host power hardware.

## Language split

- CLI/TUI messages are in the user's language through `internal/i18n`: a new message goes in
  `internal/i18n/messages/en.go` and `fr.go` first (never a literal in code — `message_test.go`
  fails on a French literal outside `messages/`), tests assert English and one test per package
  asserts French; French pages mirror English pages under `docs/src/content/docs/fr/` (same path,
  `check-translations.mjs` fails on an orphan); code, comments, commits, `README.md` and the
  English `docs/` stay in English.

## Verification

- `scripts/verify` runs the Go gate (gofmt, vet, test, build; tests must pass with no host `pi`,
  `ante`, `caffeinate`, `pmset`, or `ioreg` binary on `PATH`) and the docs gate (`docs/`: test,
  translations check, reference check, snapshots check, build, dist check, mobile check),
  stopping at the first failure. Run it before every push; the `pre-push` hook in `.githooks/` runs it on every push once
  `git config core.hooksPath .githooks` is set (one time per clone; `git push --no-verify`
  bypasses it). Docs need Node `>=22.23.4` and `pnpm@12.29.0`; when the host Node is older, the
  script runs pnpm with Node 22 from mise and stops when mise cannot provide it.

## Documentation — five surfaces, every time

A change to what the tool does, how it is installed, or how this repo runs is finished when all
five surfaces below say what the code now does, in the same push:

1. **`README.md`**: requirements, install, update, and the summary of the changed behaviour.
2. **`docs/`**: the reference and guide pages concerned (every new TOML option, CLI/TUI field, or
   macOS runtime requirement gets its lines), an ADR in `docs/src/content/docs/decisions/` when a
   decision is architectural, regenerated TUI captures when views change, and a bullet under
   *Unreleased* in `docs/src/content/docs/changelog.md`.
3. **The site**: `docs/` deployed to GitHub Pages — the `Deploy docs` run watched and one changed
   page fetched, as step 1 of the next section says.
4. **The wiki**: the notes vault `~/Project/notes` — one bullet and one journal block, as step 2
   of the next section says.
5. **`AGENTS.md`**: this file, whenever a rule, workflow, secret, or convention of the repo
   changes.

Every documentation change passes the verification commands above.

## Releases

Cut a release as soon as a major end-user feature is on `main` — a new view, command, install
path, or notification behaviour — so that Homebrew serves it; documentation-only and internal
changes ride along with the next one.

1. Rename `## Unreleased` to `## vX.Y.Z` in `docs/src/content/docs/changelog.md` and commit
   `docs: add vX.Y.Z changelog`.
2. `git tag -a vX.Y.Z -m "vX.Y.Z — <summary>"`, then `git push origin main vX.Y.Z`.
3. The `Release` workflow runs GoReleaser: darwin `amd64` and `arm64` archives, `checksums.txt`,
   a GitHub release whose notes are that changelog section, and `Formula/automation.rb` pushed to
   `joyearnaud/homebrew-tap` with the `TAP_GITHUB_TOKEN` secret.
4. Done when the `Release`, `CI`, and `Deploy docs` runs of the tagged commit are green,
   `gh release view vX.Y.Z` lists three assets, the tap's formula names the version, and the
   extracted arm64 archive prints the tag with `automation version`.

Users install with `brew tap joyearnaud/tap` then `brew install joyearnaud/tap/automation`, and
update with their usual `brew upgrade` (the next tick runs the new binary). An expired `TAP_GITHUB_TOKEN` fails step 3 after the GitHub
release exists: renew it (`gh secret set TAP_GITHUB_TOKEN --repo joyearnaud/automations`) and
re-run the workflow.

## After a push or a finished branch

A push to `main`, a merge, or the end of a worktree or branch is complete when both wikis say
what the code now does:

1. **Documentation site** (the wiki: `docs/`, deployed to GitHub Pages on every push to `main`):
   the push meets the five-surfaces rule above, then the `Deploy docs` run of the pushed
   commit is watched to its end (`gh run list --workflow deploy-docs.yml --commit <sha>`, then
   `gh run watch <id>`). A red run is fixed before anything else; a green one is confirmed by
   fetching one changed page under `https://joyearnaud.github.io/automations/` and finding the
   new text in it.
2. **Notes vault** (`~/Project/notes`, the Logseq graph): one bullet per pushed batch under
   *Présentation* in `pages/Automations.md` ("Lot du <date> : … — poussé sur `main`", the site
   and the installed binary when they change) and one top-level block in today's
   `journals/YYYY_MM_DD.md` linked to `[[Automations]]`; that repo's `AGENTS.md` and the
   `logseq-daily` skill govern the format.
