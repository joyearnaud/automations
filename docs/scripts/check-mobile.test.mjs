import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { findChrome, parseResults, renderWrapper, resolveDistFile } from './check-mobile.mjs';

function withTempDir(fn) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'check-mobile-test-'));
  try {
    return fn(dir);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

test('findChrome prefers $CHROME, then the installed candidates, then gives up', () => {
  withTempDir((dir) => {
    const first = path.join(dir, 'first');
    const second = path.join(dir, 'second');
    fs.writeFileSync(first, '');
    fs.writeFileSync(second, '');
    const missing = path.join(dir, 'missing');

    assert.equal(findChrome(first, [second]), first);
    assert.equal(findChrome(missing, [second]), second);
    assert.equal(findChrome(undefined, [missing, second]), second);
    assert.equal(findChrome('', [second]), second);
    assert.equal(findChrome(missing, []), null);
    assert.equal(findChrome(undefined, []), null);
  });
});

test('renderWrapper puts every page in its own phone-width iframe', () => {
  const html = renderWrapper([
    '/automations/index.html',
    '/automations/get-started/install/index.html',
  ]);

  assert.match(
    html,
    /<iframe data-index="0" style="width:390px;height:4000px;border:0" src="\/automations\/index\.html"><\/iframe>/
  );
  assert.match(
    html,
    /<iframe data-index="1" style="width:390px;height:4000px;border:0" src="\/automations\/get-started\/install\/index\.html"><\/iframe>/
  );
  assert.equal((html.match(/<iframe /g) ?? []).length, 2);
  assert.ok(html.includes('<pre id="check-mobile-results"></pre>'));

  // The inline script must not be cut short by the page markup it embeds.
  const noisy = renderWrapper(['/automations/index.html?a=1&b="2"']);
  assert.ok(noisy.includes('src="/automations/index.html?a=1&amp;b=&quot;2&quot;"'));
});

test('parseResults maps the lines back to the page order, null where a page was not measured', () => {
  const dom =
    '<html><body><pre id="check-mobile-results">0 390 390\n2 753 390\n</pre></body></html>';

  assert.deepEqual(parseResults(dom, 3), [
    { scrollWidth: 390, clientWidth: 390 },
    null,
    { scrollWidth: 753, clientWidth: 390 },
  ]);
  assert.deepEqual(parseResults('<html><body></body></html>', 2), [null, null]);

  // A line whose index is outside the page list is not a measurement.
  assert.deepEqual(parseResults(dom, 1), [{ scrollWidth: 390, clientWidth: 390 }]);
});

test('resolveDistFile serves only built files under the site base', () => {
  withTempDir((dir) => {
    const install = path.join(dir, 'get-started', 'install', 'index.html');
    fs.mkdirSync(path.dirname(install), { recursive: true });
    fs.writeFileSync(path.join(dir, 'index.html'), '');
    fs.writeFileSync(install, '');

    assert.equal(resolveDistFile(dir, '/automations/index.html'), path.join(dir, 'index.html'));
    assert.equal(resolveDistFile(dir, '/automations/get-started/install/index.html'), install);
    assert.equal(resolveDistFile(dir, '/automations/missing.html'), null);
    assert.equal(resolveDistFile(dir, '/automations/get-started'), null);
    assert.equal(resolveDistFile(dir, '/index.html'), null);
    assert.equal(resolveDistFile(dir, '/automations/../index.html'), null);
    assert.equal(resolveDistFile(dir, '/automations/%2e%2e/index.html'), null);
    assert.equal(resolveDistFile(dir, '/automations/%zz.html'), null);
  });
});
