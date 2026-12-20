import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { checkTranslations } from './check-translations.mjs';

const REAL_DOCS_DIR = path.resolve(import.meta.dirname, '../src/content/docs');

const ASTRO_CONFIG = `import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  integrations: [
    starlight({
      title: 'automation',
      defaultLocale: 'root',
      locales: {
        root: { label: 'English', lang: 'en' },
        fr: { label: 'Français', lang: 'fr' },
      },
    }),
  ],
});
`;

function writeFile(root, relPath, content) {
  const fullPath = path.join(root, relPath);
  fs.mkdirSync(path.dirname(fullPath), { recursive: true });
  fs.writeFileSync(fullPath, content);
}

// Mirrors the real docs/ layout: the Astro config sits two levels above the
// content directory, where checkTranslations looks for the declared locales.
function withTempDocs(files, fn) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'check-translations-'));
  try {
    writeFile(dir, 'astro.config.mjs', ASTRO_CONFIG);
    for (const [relPath, content] of Object.entries(files)) {
      writeFile(dir, relPath, content);
    }
    return fn(dir);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

test('the real docs tree has no orphaned localized page', () => {
  const { errors, missing } = checkTranslations(REAL_DOCS_DIR);
  assert.deepEqual(errors, []);
  console.log(`pages without a localized twin (${missing.length}):`);
  console.log(missing.map((page) => `- docs/src/content/docs/${page}`).join('\n'));
});

test('reports a localized page with no English twin and lists root pages missing a twin', () => {
  withTempDocs(
    {
      'src/content/docs/index.md': '# Home\n',
      'src/content/docs/fr/orphan.md': '# Orpheline\n',
      'src/content/docs/get-started/install.md': '# Install\n',
      'src/content/docs/fr/get-started/install.md': '# Installer\n',
    },
    (dir) => {
      const { errors, missing } = checkTranslations(path.join(dir, 'src', 'content', 'docs'));
      assert.equal(errors.length, 1);
      assert.match(errors[0], /fr\/orphan\.md/);
      assert.deepEqual(missing, ['fr/index.md']);
    }
  );
});

test('reads the declared locales from astro.config.mjs', () => {
  withTempDocs(
    {
      'astro.config.mjs': ASTRO_CONFIG.replace(
        "fr: { label: 'Français', lang: 'fr' },",
        "fr: { label: 'Français', lang: 'fr' },\n        de: { label: 'Deutsch', lang: 'de' },"
      ),
      'src/content/docs/index.md': '# Home\n',
      'src/content/docs/fr/index.md': '# Accueil\n',
      'src/content/docs/de/index.md': '# Start\n',
      'src/content/docs/de/seule.md': '# Nur\n',
    },
    (dir) => {
      const { errors, missing } = checkTranslations(path.join(dir, 'src', 'content', 'docs'));
      assert.equal(errors.length, 1);
      assert.match(errors[0], /de\/seule\.md/);
      assert.deepEqual(missing, []);
    }
  );
});

test('lists a page missing from a second locale even when another locale has it', () => {
  withTempDocs(
    {
      'astro.config.mjs': ASTRO_CONFIG.replace(
        "fr: { label: 'Français', lang: 'fr' },",
        "fr: { label: 'Français', lang: 'fr' },\n        de: { label: 'Deutsch', lang: 'de' },"
      ),
      'src/content/docs/index.md': '# Home\n',
      'src/content/docs/guide.md': '# Guide\n',
      'src/content/docs/fr/index.md': '# Accueil\n',
      'src/content/docs/fr/guide.md': '# Guide fr\n',
      'src/content/docs/de/index.md': '# Start\n',
    },
    (dir) => {
      const { errors, missing } = checkTranslations(path.join(dir, 'src', 'content', 'docs'));
      assert.deepEqual(errors, []);
      assert.deepEqual(missing, ['de/guide.md']);
    }
  );
});
