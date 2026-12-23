# Documentation Site

Astro + Starlight documentation site for `automation`, deployed to GitHub Pages under `/automations`.

## Prerequisites

- Node.js `>=22.23.4` and `pnpm` (with an older host Node, `scripts/verify --docs-only` runs pnpm with Node 22 from mise)
- Go toolchain on macOS (only required when regenerating or verifying TUI captures; CI builds pure Node from the committed HTML fragments)

## Commands

Run from `docs/`:

- `pnpm dev` — start the local Astro development server
- `pnpm test` — run Node unit tests (`scripts/*.test.mjs`)
- `pnpm check:translations` — fail when a French page has no English page at the same path; English-only pages are only counted
- `pnpm build` — build the production static site into `dist/`
- `pnpm check:dist` — verify the built `dist/` output (internal links, base path, self-hosted assets, theme tokens, Pagefind index)
- `pnpm test:mobile` — run after `pnpm build`; needs Chrome (`$CHROME`, else the macOS path, else a Linux binary); checks that no page scrolls sideways at 390 px; skipped with a message when Chrome is missing, exit `1` under CI
- `pnpm snapshots` — regenerate the committed TUI capture fragments in `src/assets/captures/{list,history,form,agenda,graph}.html` and `src/assets/captures/fr/` — it writes both languages — via `go run ./cmd/tui-snapshot` and `scripts/ansi-to-html.mjs`
- `pnpm snapshots:check` — verify that the committed TUI captures match a fresh `cmd/tui-snapshot` render byte-for-byte

## Updating TUI Captures

Committed HTML fragments in `src/assets/captures/` keep the docs build pure Node with no Go dependency in CI. Whenever `internal/tui` or `cmd/tui-snapshot` changes, regenerate and check the captures on macOS with Go installed:

```bash
cd docs
pnpm snapshots
pnpm snapshots:check
```

`scripts/ansi-to-html.mjs` enforces a strict SGR contract (`0`, `1`, `7`, bright `90`–`94`, and `38;5;N` for `N ∈ {59, 78, 203, 212, 214, 238, 241}`). If a TUI change introduces an unmapped ANSI sequence, `pnpm snapshots` fails loudly until the converter and `src/components/TuiFrame.astro` are updated together.

## Languages

The site has two locales, declared in `astro.config.mjs` (`defaultLocale: 'root'`): English at the root (`/automations/`) and French under `/automations/fr/`. English pages stay where they are; a French page goes at `src/content/docs/fr/<same path>` (for example `src/content/docs/fr/get-started/install.md` for `src/content/docs/get-started/install.md`). A page with no French twin serves the English content under `/fr/` with Starlight's untranslated notice.

Per-locale strings live in three places: the sidebar groups carry their French `translations` in `astro.config.mjs`, the footer reads `footer.*` keys from `src/content/i18n/{en,fr}.json`, and the landing page takes its text from the `landing` dictionary in `src/i18n/landing.ts`. Starlight ships its own French UI strings.
