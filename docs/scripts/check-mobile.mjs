import { spawn } from 'node:child_process';
import fs from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

// Serves dist/ in-process, loads every built page in a 390 px wide iframe and
// fails when a page's document is wider than that iframe: a phone would have
// to scroll it sideways.

const BASE = '/automations';
const PHONE_WIDTH = 390;
const WRAPPER_PATH = '/__check-mobile__/index.html';
const RESULT_ELEMENT_ID = 'check-mobile-results';
const CHROME_TIMEOUT_MS = 120_000;

const DEFAULT_CHROME_CANDIDATES = [
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome-stable',
  '/usr/bin/chromium',
  '/usr/bin/chromium-browser',
];

const CONTENT_TYPES = {
  '.css': 'text/css; charset=utf-8',
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json',
  '.svg': 'image/svg+xml',
  '.woff2': 'font/woff2',
  '.xml': 'application/xml',
};

function isFile(filePath) {
  try {
    return fs.statSync(filePath).isFile();
  } catch {
    return false;
  }
}

function isDirectory(dirPath) {
  try {
    return fs.statSync(dirPath).isDirectory();
  } catch {
    return false;
  }
}

function isWithinDir(rootDir, targetPath) {
  const rel = path.relative(rootDir, targetPath);
  return rel !== '' && rel !== '..' && !rel.startsWith(`..${path.sep}`) && !path.isAbsolute(rel);
}

function walkHtmlFiles(dir, result = []) {
  const entries = fs.readdirSync(dir, { withFileTypes: true });
  entries.sort((a, b) => a.name.localeCompare(b.name));
  for (const entry of entries) {
    const fullPath = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      walkHtmlFiles(fullPath, result);
    } else if (entry.isFile() && entry.name.endsWith('.html')) {
      result.push(fullPath);
    }
  }
  return result;
}

function escapeHtmlAttr(value) {
  return value.replace(/&/g, '&amp;').replace(/"/g, '&quot;');
}

// The first existing candidate wins, so a wrong $CHROME falls back to an
// installed browser instead of silently skipping the check.
export function findChrome(chromeEnv, candidates = DEFAULT_CHROME_CANDIDATES) {
  const existing = [chromeEnv, ...candidates].filter(
    (candidate) => candidate && isFile(candidate)
  );
  return existing.length > 0 ? existing[0] : null;
}

// A wrapper page: one phone-width iframe per page. The top-level load event
// waits for every iframe, then the script waits for the frames' fonts and a
// short delay before it writes "index scrollWidth clientWidth" lines.
export function renderWrapper(pageUrls) {
  const frames = pageUrls
    .map((url, index) => {
      const style = `width:${PHONE_WIDTH}px;height:4000px;border:0`;
      return `  <iframe data-index="${index}" style="${style}" src="${escapeHtmlAttr(url)}"></iframe>`;
    })
    .join('\n');

  return String.raw`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>check-mobile</title>
</head>
<body>
${frames}
<pre id="${RESULT_ELEMENT_ID}"></pre>
<script>
window.addEventListener('load', async () => {
  const frames = Array.from(document.querySelectorAll('iframe[data-index]'));
  await Promise.all(frames.map((frame) => frame.contentDocument.fonts.ready));
  await new Promise((resolve) => setTimeout(resolve, 500));
  document.getElementById('${RESULT_ELEMENT_ID}').textContent = frames
    .map((frame) => {
      const element = frame.contentDocument.documentElement;
      return frame.dataset.index + ' ' + element.scrollWidth + ' ' + element.clientWidth;
    })
    .join('\n');
});
</script>
</body>
</html>
`;
}

// Maps the wrapper's lines back onto the page order: one { scrollWidth,
// clientWidth } per page, null where the wrapper wrote nothing.
export function parseResults(dom, pageCount) {
  const widths = new Array(pageCount).fill(null);
  const block = new RegExp(`<pre id="${RESULT_ELEMENT_ID}">([\\s\\S]*?)</pre>`).exec(dom);
  if (!block) return widths;

  for (const line of block[1].split('\n')) {
    const [index, scrollWidth, clientWidth] = line.trim().split(/\s+/).map(Number);
    if (
      !Number.isInteger(index) ||
      index < 0 ||
      index >= pageCount ||
      !Number.isInteger(scrollWidth) ||
      !Number.isInteger(clientWidth)
    ) {
      continue;
    }
    widths[index] = { scrollWidth, clientWidth };
  }
  return widths;
}

// Resolves a request path to a file under dist/, or null when it leaves the
// site base or is not a built file.
export function resolveDistFile(distDir, pathname) {
  if (!pathname.startsWith(`${BASE}/`)) return null;
  let relative;
  try {
    relative = decodeURIComponent(pathname.slice(BASE.length + 1));
  } catch {
    return null;
  }
  const filePath = path.resolve(distDir, relative);
  return isWithinDir(path.resolve(distDir), filePath) && isFile(filePath) ? filePath : null;
}

function requestPathname(req) {
  try {
    return new URL(req.url, 'http://localhost').pathname;
  } catch {
    return null;
  }
}

function createServer(distDir, wrapperHtml) {
  return http.createServer((req, res) => {
    const pathname = requestPathname(req);
    if (pathname === WRAPPER_PATH) {
      res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' });
      res.end(wrapperHtml);
      return;
    }
    const filePath = pathname && resolveDistFile(distDir, pathname);
    if (!filePath) {
      res.writeHead(404);
      res.end();
      return;
    }
    const type = CONTENT_TYPES[path.extname(filePath).toLowerCase()] ?? 'application/octet-stream';
    res.writeHead(200, { 'content-type': type });
    fs.createReadStream(filePath).on('error', () => res.destroy()).pipe(res);
  });
}

// --dump-dom writes the serialized document once, ending in </html>.
const DUMP_END_RE = /<\/html>\s*$/;

function terminate(child, exited) {
  child.kill('SIGTERM');
  const killer = setTimeout(() => child.kill('SIGKILL'), 5000);
  return exited.finally(() => clearTimeout(killer));
}

async function dumpDom(chrome, url) {
  // A throwaway profile keeps the run independent of a Chrome the developer
  // has open: without it the running instance takes over the launch.
  const profileDir = fs.mkdtempSync(path.join(os.tmpdir(), 'check-mobile-'));
  const args = [
    '--headless=new',
    '--disable-gpu',
    // Linux CI runners abort Chrome without these (SIGABRT: no user namespace, tiny /dev/shm).
    '--no-sandbox',
    '--disable-dev-shm-usage',
    `--user-data-dir=${profileDir}`,
    '--virtual-time-budget=4000',
    '--window-size=600,900',
    '--dump-dom',
    url,
  ];

  try {
    const child = spawn(chrome, args, { stdio: ['ignore', 'pipe', 'pipe'] });
    let stdout = '';
    let stderr = '';
    let markDumped;
    const dumped = new Promise((resolve) => {
      markDumped = resolve;
    });
    child.stdout.setEncoding('utf8');
    child.stderr.setEncoding('utf8');
    child.stdout.on('data', (chunk) => {
      stdout += chunk;
      if (DUMP_END_RE.test(stdout)) markDumped();
    });
    child.stderr.on('data', (chunk) => {
      stderr += chunk;
    });

    const exited = new Promise((resolve) => {
      child.on('close', (code, signal) => resolve({ code, signal, error: null }));
      child.on('error', (error) => resolve({ code: null, signal: null, error }));
    });
    let timer;
    const timedOut = new Promise((resolve) => {
      timer = setTimeout(() => {
        child.kill('SIGKILL');
        resolve('timeout');
      }, CHROME_TIMEOUT_MS);
    });
    // Chrome 150 does not always exit once the dump is written, so the end of
    // the dump, not the exit, is what counts as done.
    const outcome = await Promise.race([
      exited.then(() => 'exited'),
      dumped.then(() => 'dumped'),
      timedOut,
    ]);
    clearTimeout(timer);

    const exit = outcome === 'dumped' ? await terminate(child, exited) : await exited;
    if (exit.error) {
      throw new Error(`Chrome could not start: ${exit.error.message}`);
    }
    if (outcome === 'timeout') {
      throw new Error(`Chrome did not dump ${url} within ${CHROME_TIMEOUT_MS / 1000} s\n${stderr.trim()}`);
    }
    if (!DUMP_END_RE.test(stdout)) {
      throw new Error(
        `Chrome exited with ${exit.code ?? exit.signal} before dumping ${url}\n${stderr.trim()}`
      );
    }
    return stdout;
  } finally {
    fs.rmSync(profileDir, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
  }
}

// Returns one entry per built HTML page, in path order: { page, scrollWidth,
// clientWidth }, with both widths undefined when the page was not measured.
export async function checkMobile({ distDir, chrome }) {
  const rootDir = path.resolve(distDir);
  const pages = walkHtmlFiles(rootDir).map((filePath) => path.relative(rootDir, filePath));
  const pageUrls = pages.map((page) => {
    const segments = page.split(path.sep).map(encodeURIComponent);
    return `${BASE}/${segments.join('/')}`;
  });
  const server = createServer(rootDir, renderWrapper(pageUrls));

  try {
    await new Promise((resolve, reject) => {
      server.once('error', reject);
      server.listen(0, '127.0.0.1', resolve);
    });
    const { port } = server.address();
    const dom = await dumpDom(chrome, `http://127.0.0.1:${port}${WRAPPER_PATH}`);
    const widths = parseResults(dom, pages.length);
    return pages.map((page, index) => ({ page, ...widths[index] }));
  } finally {
    server.closeAllConnections();
    server.close();
  }
}

// A missing prerequisite skips locally but fails under CI: a green run there must mean
// the pages were measured.
async function main() {
  const ci = Boolean(process.env.CI);
  const distDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'dist');

  if (!isDirectory(distDir)) {
    console.log('check-mobile: skipped (dist/ not found, run pnpm build first)');
    return ci ? 1 : 0;
  }
  const chrome = findChrome(process.env.CHROME);
  if (!chrome) {
    console.log('check-mobile: skipped (no Chrome found, set CHROME to a Chrome or Chromium binary)');
    return ci ? 1 : 0;
  }

  const results = await checkMobile({ distDir, chrome });
  if (results.length === 0) {
    console.log('check-mobile: no HTML page under dist/');
    return 1;
  }

  const sideways = [];
  const unmeasured = [];
  for (const { page, scrollWidth, clientWidth } of results) {
    if (scrollWidth === undefined) {
      unmeasured.push(page);
      console.log(`FAIL ${page} (not measured)`);
    } else if (scrollWidth > clientWidth) {
      sideways.push(page);
      console.log(`FAIL ${page} (scrollWidth ${scrollWidth} > clientWidth ${clientWidth})`);
    } else {
      console.log(`ok   ${page} (scrollWidth ${scrollWidth}, clientWidth ${clientWidth})`);
    }
  }

  if (unmeasured.length > 0) {
    console.log(`check-mobile: ${unmeasured.length} page(s) not measured: ${unmeasured.join(', ')}`);
    return 1;
  }
  if (sideways.length > 0) {
    console.log(
      `check-mobile: ${sideways.length} page(s) scroll sideways at ${PHONE_WIDTH} px: ${sideways.join(', ')}`
    );
    return 1;
  }
  console.log(`check-mobile: ok (${results.length} pages)`);
  return 0;
}

const isMain =
  Boolean(process.argv[1]) &&
  path.resolve(process.argv[1]) === path.resolve(fileURLToPath(import.meta.url));

if (isMain) {
  main().then(
    (code) => {
      process.exitCode = code;
    },
    (err) => {
      console.error(`check-mobile: ${err.message}`);
      process.exitCode = 1;
    }
  );
}
