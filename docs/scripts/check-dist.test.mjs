import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { checkDist } from './check-dist.mjs';

function writeFile(root, relPath, content) {
  const fullPath = path.join(root, relPath);
  fs.mkdirSync(path.dirname(fullPath), { recursive: true });
  fs.writeFileSync(fullPath, content);
}

function withTempDist(files, fn) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'check-dist-test-'));
  try {
    for (const [relPath, content] of Object.entries(files)) {
      if (content !== null) {
        writeFile(dir, relPath, content);
      }
    }
    return fn(dir);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

const CLEAN_HTML = `<!DOCTYPE html>
<html lang="en" data-theme="dark">
<head>
  <meta charset="utf-8" />
  <link rel="canonical" href="https://joyearnaud.github.io/automations/" />
  <link rel="alternate" href="https://joyearnaud.github.io/automations/rss.xml" />
  <link rel="stylesheet" href="/automations/_astro/theme.css" />
  <script type="module" src="/automations/_astro/app.js"></script>
</head>
<body>
  <a href="/automations/">Home</a>
  <a href="/automations/get-started/install/#prereqs">Install</a>
  <a href="https://github.com/joyearnaud/automations">GitHub</a>
</body>
</html>`;

const CLEAN_CSS = `@font-face{font-family:'Karla Variable';src:url(./font.woff2) format('woff2-variations')}
:root{--auto-paper:#15130f;--auto-surface:#1b1813}
:root[data-theme=light]{--auto-paper:#f4efe4;--auto-surface:#faf7ef}
.icon{background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg'%3E%3C/svg%3E")}`;

function baseCleanFiles(overrides = {}) {
  return {
    'index.html': CLEAN_HTML,
    'get-started/install/index.html': '<!DOCTYPE html><html><body><a href="/automations/">Back</a></body></html>',
    '_astro/app.js': 'console.log("ok");',
    '_astro/font.woff2': 'woff2-stub',
    '_astro/theme.css': CLEAN_CSS,
    'pagefind/pagefind.js': 'export const search = () => {};',
    ...overrides,
  };
}

test('passes a clean dist fixture', () => {
  withTempDist(baseCleanFiles(), (dir) => {
    const result = checkDist(dir, { base: '/automations' });
    assert.deepEqual(result.errors, []);
    assert.equal(result.stats.htmlFiles, 2);
    assert.equal(result.stats.cssFiles, 1);
    assert.equal(result.stats.internalLinks, 3);
  });
});

test('rejects third-party asset loads in src, asset link rels, and CSS url()', () => {
  const html = `<!DOCTYPE html>
<html lang="en">
<head>
  <link rel="canonical" href="https://joyearnaud.github.io/automations/" />
  <link rel="alternate" href="https://joyearnaud.github.io/automations/rss.xml" />
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Karla" />
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link rel="icon" href="https://cdn.example.com/icon.png" />
  <link rel="shortcut icon" href="https://cdn.example.com/favicon.ico" />
  <link rel="preload" href="https://cdn.example.com/font.woff2" as="font" />
  <link rel="prefetch" href="https://cdn.example.com/next.js" />
  <link rel="modulepreload" href="https://cdn.example.com/mod.js" />
  <link rel="apple-touch-icon" href="https://cdn.example.com/touch.png" />
  <link rel="manifest" href="https://cdn.example.com/site.webmanifest" />
  <link rel="dns-prefetch" href="//fonts.googleapis.com" />
  <script src="https://cdn.example.com/a.js"></script>
</head>
<body>
  <img src="//cdn.example.com/pic.png" />
  <a href="https://github.com/joyearnaud/automations">GitHub</a>
</body>
</html>`;

  const css = `${CLEAN_CSS}
@font-face { src: url(https://fonts.gstatic.com/a.woff2); }
@font-face { src: url('http://fonts.gstatic.com/b.woff2'); }
@font-face { src: url("//cdn.example.com/c.woff2"); }`;

  withTempDist(baseCleanFiles({ 'index.html': html, '_astro/theme.css': css }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });

    const expectedFlagged = [
      'https://cdn.example.com/a.js',
      '//cdn.example.com/pic.png',
      'https://fonts.googleapis.com/css2?family=Karla',
      'https://fonts.googleapis.com',
      'https://cdn.example.com/icon.png',
      'https://cdn.example.com/favicon.ico',
      'https://cdn.example.com/font.woff2',
      'https://cdn.example.com/next.js',
      'https://cdn.example.com/mod.js',
      'https://cdn.example.com/touch.png',
      'https://cdn.example.com/site.webmanifest',
      '//fonts.googleapis.com',
      'https://fonts.gstatic.com/a.woff2',
      'http://fonts.gstatic.com/b.woff2',
      '//cdn.example.com/c.woff2',
    ];

    for (const url of expectedFlagged) {
      assert.ok(
        errors.some((e) => e.includes(url)),
        `expected error mentioning ${url}, got:\n${errors.join('\n')}`
      );
    }

    const allowedUrls = [
      'https://joyearnaud.github.io/automations/',
      'https://joyearnaud.github.io/automations/rss.xml',
      'https://github.com/joyearnaud/automations',
      './font.woff2',
      'data:image/svg+xml',
    ];

    for (const url of allowedUrls) {
      assert.ok(
        !errors.some((e) => e.includes(url)),
        `did not expect error mentioning allowed URL ${url}, got:\n${errors.join('\n')}`
      );
    }
  });
});

test('rejects root-relative link missing /automations base', () => {
  const badHtml = CLEAN_HTML.replace(
    '/automations/get-started/install/#prereqs',
    '/get-started/install/'
  );

  withTempDist(baseCleanFiles({ 'index.html': badHtml }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.ok(
      errors.some((e) => e.includes('index.html') && e.includes('/get-started/install/')),
      `expected error naming index.html and /get-started/install/, got:\n${errors.join('\n')}`
    );
  });

  const goodHtml = CLEAN_HTML.replace(
    '/automations/get-started/install/#prereqs',
    '/automations/get-started/install/'
  );

  withTempDist(baseCleanFiles({ 'index.html': goodHtml }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.deepEqual(errors, []);
  });
});

test('rejects broken internal link and missing pagefind index', () => {
  const brokenHtml = CLEAN_HTML.replace(
    '/automations/get-started/install/#prereqs',
    '/automations/does-not-exist/'
  );

  withTempDist(
    baseCleanFiles({
      'index.html': brokenHtml,
      'pagefind/pagefind.js': null,
    }),
    (dir) => {
      const { errors } = checkDist(dir, { base: '/automations' });
      assert.ok(
        errors.some(
          (e) => e.includes('index.html') && e.includes('/automations/does-not-exist/')
        ),
        `expected broken link error for /automations/does-not-exist/, got:\n${errors.join('\n')}`
      );
      assert.ok(
        errors.some((e) => e.includes('pagefind/pagefind.js')),
        `expected missing pagefind/pagefind.js error, got:\n${errors.join('\n')}`
      );
    }
  );
});

test('rejects dark-mode surface washout', () => {
  // Missing dark paper token #15130f
  const missingDarkCss = `:root{--auto-paper:#000000;--auto-surface:#1b1813}
:root[data-theme='light']{--auto-paper:#f4efe4;--auto-surface:#faf7ef}`;

  withTempDist(baseCleanFiles({ '_astro/theme.css': missingDarkCss }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.ok(
      errors.some((e) => e.includes('#15130f')),
      `expected missing #15130f error, got:\n${errors.join('\n')}`
    );
  });

  // Missing light paper token #f4efe4
  const missingLightCss = `:root{--auto-paper:#15130f;--auto-surface:#1b1813}
:root[data-theme='light']{--auto-paper:#ffffff;--auto-surface:#faf7ef}`;

  withTempDist(baseCleanFiles({ '_astro/theme.css': missingLightCss }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.ok(
      errors.some((e) => e.includes('#f4efe4')),
      `expected missing #f4efe4 error, got:\n${errors.join('\n')}`
    );
  });

  // Raw #faf7ef inside dark :root
  const washedDarkCss = `:root{--auto-paper:#15130f;--auto-surface:#faf7ef}
:root[data-theme='light']{--auto-paper:#f4efe4;--auto-surface:#faf7ef}`;

  withTempDist(baseCleanFiles({ '_astro/theme.css': washedDarkCss }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.ok(
      errors.some((e) => e.includes('#faf7ef')),
      `expected raw #faf7ef washout error, got:\n${errors.join('\n')}`
    );
  });

  // Raw #faf7ef inside an unscoped component class
  const unscopedClassCss = `:root{--auto-paper:#15130f;--auto-surface:#1b1813}
:root[data-theme="light"]{--auto-paper:#f4efe4;--auto-surface:#faf7ef}
.card{background:#faf7ef}`;

  withTempDist(baseCleanFiles({ '_astro/theme.css': unscopedClassCss }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.ok(
      errors.some((e) => e.includes('#faf7ef')),
      `expected raw #faf7ef washout error for .card, got:\n${errors.join('\n')}`
    );
  });

  // Both quoted [data-theme="light"] and unquoted [data-theme=light] pass
  const quotedLightCss = `:root { --auto-paper: #15130f; --auto-surface: #1b1813; }
:root[data-theme="light"] { --auto-paper: #f4efe4; --auto-surface: #faf7ef; }`;

  withTempDist(baseCleanFiles({ '_astro/theme.css': quotedLightCss }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.deepEqual(errors, []);
  });

  const unquotedLightCss = `:root{--auto-paper:#15130f;--auto-surface:#1b1813}
:root[data-theme=light]{--auto-paper:#f4efe4;--auto-surface:#faf7ef}`;

  withTempDist(baseCleanFiles({ '_astro/theme.css': unquotedLightCss }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.deepEqual(errors, []);
  });
});

test('rejects missing or unbased internal <link> asset hrefs', () => {
  const withFavicon = CLEAN_HTML.replace(
    '  <link rel="stylesheet" href="/automations/_astro/theme.css" />',
    '  <link rel="shortcut icon" href="/automations/favicon.svg" type="image/svg+xml" />\n  <link rel="stylesheet" href="/automations/_astro/theme.css" />'
  );

  // Missing favicon.svg inside dist/ must fail
  withTempDist(baseCleanFiles({ 'index.html': withFavicon }), (dir) => {
    const { errors } = checkDist(dir, { base: '/automations' });
    assert.ok(
      errors.some((e) => e.includes('index.html') && e.includes('/automations/favicon.svg')),
      `expected missing link asset error for /automations/favicon.svg, got:\n${errors.join('\n')}`
    );
  });

  // Missing base prefix on internal <link> asset must fail
  const unbasedFavicon = CLEAN_HTML.replace(
    '  <link rel="stylesheet" href="/automations/_astro/theme.css" />',
    '  <link rel="shortcut icon" href="/favicon.svg" type="image/svg+xml" />\n  <link rel="stylesheet" href="/automations/_astro/theme.css" />'
  );

  withTempDist(
    baseCleanFiles({
      'index.html': unbasedFavicon,
      'favicon.svg': '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"></svg>',
    }),
    (dir) => {
      const { errors } = checkDist(dir, { base: '/automations' });
      assert.ok(
        errors.some((e) => e.includes('index.html') && e.includes('/favicon.svg')),
        `expected missing-base error for /favicon.svg, got:\n${errors.join('\n')}`
      );
    }
  );

  // Present favicon.svg inside dist/ passes
  withTempDist(
    baseCleanFiles({
      'index.html': withFavicon,
      'favicon.svg': '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"></svg>',
    }),
    (dir) => {
      const { errors } = checkDist(dir, { base: '/automations' });
      assert.deepEqual(errors, []);
    }
  );
});
