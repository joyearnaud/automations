import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { ansiToHtml } from './ansi-to-html.mjs';

const VIEWS = ['list', 'history', 'form', 'agenda', 'graph'];
const LANGS = ['en', 'fr'];
const WIDTH = '100';
const HEIGHT = '24';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const docsDir = path.resolve(scriptDir, '..');
const repoRoot = path.resolve(docsDir, '..');
const capturesDir = path.join(docsDir, 'src', 'assets', 'captures');

export function renderViewHtml(view, lang) {
  const raw = execFileSync(
    'go',
    [
      'run',
      './cmd/tui-snapshot',
      '-view',
      view,
      '-lang',
      lang,
      '-width',
      WIDTH,
      '-height',
      HEIGHT,
    ],
    { cwd: repoRoot, encoding: 'utf8' }
  );
  return ansiToHtml(raw, { strict: true });
}

// English is the root locale: its captures sit directly in capturesDir, every
// other language in capturesDir/<lang>.
function capturePath(view, lang) {
  return lang === 'en'
    ? path.join(capturesDir, `${view}.html`)
    : path.join(capturesDir, lang, `${view}.html`);
}

function main() {
  const args = process.argv.slice(2);
  let checkOnly = false;

  for (const arg of args) {
    if (arg === '--check') {
      checkOnly = true;
    } else {
      console.error(`generate-snapshots: unknown argument "${arg}" (expected --check)`);
      process.exit(2);
    }
  }

  if (checkOnly) {
    const drifted = [];
    for (const lang of LANGS) {
      for (const view of VIEWS) {
        const targetPath = capturePath(view, lang);
        const expected = renderViewHtml(view, lang);
        if (!fs.existsSync(targetPath)) {
          drifted.push(`${lang}/${view} (missing ${path.relative(repoRoot, targetPath)})`);
          continue;
        }
        const actual = fs.readFileSync(targetPath, 'utf8');
        if (actual !== expected) {
          drifted.push(`${lang}/${view}`);
        }
      }
    }

    if (drifted.length > 0) {
      console.error(`snapshots:check: drifted views: ${drifted.join(', ')}`);
      console.error('Run "pnpm snapshots" from docs/ to regenerate committed captures.');
      process.exit(1);
    }

    const summary = LANGS.map((lang) => `${lang}: ${VIEWS.join(', ')}`).join('; ');
    console.log(`snapshots:check: ok (${summary})`);
    return;
  }

  for (const lang of LANGS) {
    for (const view of VIEWS) {
      const targetPath = capturePath(view, lang);
      fs.mkdirSync(path.dirname(targetPath), { recursive: true });
      const html = renderViewHtml(view, lang);
      fs.writeFileSync(targetPath, html, 'utf8');
      console.log(`snapshots: wrote ${path.relative(repoRoot, targetPath)}`);
    }
  }
}

const isMain =
  Boolean(process.argv[1]) &&
  path.resolve(process.argv[1]) === path.resolve(fileURLToPath(import.meta.url));

if (isMain) {
  main();
}
