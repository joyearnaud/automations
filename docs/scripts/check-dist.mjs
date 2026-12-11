import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ASSET_LINK_RELS = new Set([
  'stylesheet',
  'icon',
  'preload',
  'prefetch',
  'modulepreload',
  'apple-touch-icon',
  'manifest',
  'preconnect',
  'dns-prefetch',
]);

const EXTERNAL_URL_RE = /^(?:https?:)?\/\//i;
const CSS_URL_RE = /url\(\s*(?:"([^"]*)"|'([^']*)'|([^)\s'"]+))\s*\)/gi;
const LIGHT_THEME_SELECTOR_RE = /\[data-theme=['"]?light['"]?\]/i;
const RAW_LIGHT_SURFACE_RE = /#faf7ef(?![0-9a-f])/i;
const DARK_PAPER_TOKEN_RE = /#15130f(?![0-9a-f])/i;
const LIGHT_PAPER_TOKEN_RE = /#f4efe4(?![0-9a-f])/i;

function isExternalUrl(value) {
  return EXTERNAL_URL_RE.test(value.trim());
}

function isFile(filePath) {
  try {
    return fs.statSync(filePath).isFile();
  } catch {
    return false;
  }
}

function isWithinDir(rootDir, targetPath) {
  const rel = path.relative(rootDir, targetPath);
  return rel !== '' && rel !== '..' && !rel.startsWith(`..${path.sep}`) && !path.isAbsolute(rel);
}

function decodeUriPath(raw) {
  try {
    return decodeURIComponent(raw);
  } catch {
    return raw;
  }
}

function walkFiles(dir, result = []) {
  const entries = fs.readdirSync(dir, { withFileTypes: true });
  entries.sort((a, b) => a.name.localeCompare(b.name));
  for (const entry of entries) {
    const fullPath = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      walkFiles(fullPath, result);
    } else if (entry.isFile()) {
      result.push(fullPath);
    }
  }
  return result;
}

function parseAttributes(attrString) {
  let cleaned = attrString.trim();
  if (cleaned.endsWith('/')) {
    const beforeSlash = cleaned.slice(0, -1);
    if (beforeSlash === '' || /[\s"']$/.test(beforeSlash)) {
      cleaned = beforeSlash;
    }
  }
  const attrs = Object.create(null);
  const attrRe =
    /([a-zA-Z_:][a-zA-Z0-9_.:-]*)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+)))?/g;
  let match;
  while ((match = attrRe.exec(cleaned)) !== null) {
    const name = match[1].toLowerCase();
    const value = match[2] ?? match[3] ?? match[4] ?? '';
    attrs[name] = value;
  }
  return attrs;
}

function stripCssComments(css) {
  return css.replace(/\/\*[\s\S]*?\*\//g, '');
}

function splitTopLevelSelectors(selectorList) {
  const parts = [];
  let current = '';
  let parenDepth = 0;
  let bracketDepth = 0;
  let quote = null;

  for (let i = 0; i < selectorList.length; i += 1) {
    const ch = selectorList[i];
    if (quote) {
      current += ch;
      if (ch === '\\' && i + 1 < selectorList.length) {
        current += selectorList[++i];
      } else if (ch === quote) {
        quote = null;
      }
      continue;
    }
    if (ch === '"' || ch === "'") {
      quote = ch;
      current += ch;
    } else if (ch === '(') {
      parenDepth += 1;
      current += ch;
    } else if (ch === ')') {
      parenDepth = Math.max(0, parenDepth - 1);
      current += ch;
    } else if (ch === '[') {
      bracketDepth += 1;
      current += ch;
    } else if (ch === ']') {
      bracketDepth = Math.max(0, bracketDepth - 1);
      current += ch;
    } else if (ch === ',' && parenDepth === 0 && bracketDepth === 0) {
      if (current.trim()) parts.push(current.trim());
      current = '';
    } else {
      current += ch;
    }
  }
  if (current.trim()) parts.push(current.trim());
  return parts;
}

function isLightThemeSelector(selectorList) {
  const parts = splitTopLevelSelectors(selectorList);
  return parts.length > 0 && parts.every((part) => LIGHT_THEME_SELECTOR_RE.test(part));
}

function checkCssSurfaceRules(strippedCss, relFile, errors) {
  const stack = [];
  let buffer = '';
  let parenDepth = 0;
  let quote = null;

  for (let i = 0; i < strippedCss.length; i += 1) {
    const ch = strippedCss[i];
    if (quote) {
      buffer += ch;
      if (ch === '\\' && i + 1 < strippedCss.length) {
        buffer += strippedCss[++i];
      } else if (ch === quote) {
        quote = null;
      }
      continue;
    }
    if (ch === '"' || ch === "'") {
      quote = ch;
      buffer += ch;
      continue;
    }
    if (ch === '(') {
      parenDepth += 1;
      buffer += ch;
      continue;
    }
    if (ch === ')') {
      parenDepth = Math.max(0, parenDepth - 1);
      buffer += ch;
      continue;
    }
    if (ch === ';' && parenDepth === 0) {
      if (stack.length > 0) {
        stack[stack.length - 1].declarations += `${buffer};`;
      }
      buffer = '';
      continue;
    }
    if (ch === '{' && parenDepth === 0) {
      stack.push({ header: buffer.trim(), declarations: '' });
      buffer = '';
      continue;
    }
    if (ch === '}' && parenDepth === 0) {
      if (stack.length > 0) {
        const block = stack[stack.length - 1];
        block.declarations += buffer;
        buffer = '';

        if (RAW_LIGHT_SURFACE_RE.test(block.declarations)) {
          const selectors = stack
            .map((entry) => entry.header)
            .filter((header) => header && !header.startsWith('@'));
          const scopedToLight = selectors.some((sel) => isLightThemeSelector(sel));
          if (!scopedToLight) {
            const label = selectors.join(' > ') || block.header || '<root>';
            errors.push(
              `${relFile}: raw #faf7ef used outside [data-theme=light] selector (${label})`
            );
          }
        }
        stack.pop();
      } else {
        buffer = '';
      }
      continue;
    }
    buffer += ch;
  }
}

function checkCssUrls(strippedCss, sourceFilePath, relFile, rootDir, normalizedBase, errors) {
  CSS_URL_RE.lastIndex = 0;
  let match;
  while ((match = CSS_URL_RE.exec(strippedCss)) !== null) {
    const rawUrl = (match[1] ?? match[2] ?? match[3] ?? '').trim();
    if (!rawUrl || rawUrl.startsWith('#') || /^data:/i.test(rawUrl)) {
      continue;
    }
    if (isExternalUrl(rawUrl)) {
      errors.push(`${relFile}: third-party CSS url(${rawUrl})`);
      continue;
    }

    const clean = decodeUriPath(rawUrl.split('#')[0].split('?')[0]);
    if (!clean) continue;

    if (clean.startsWith('/')) {
      if (normalizedBase === '') {
        const target = path.resolve(rootDir, clean.replace(/^\/+/, ''));
        if (!isWithinDir(rootDir, target) || !isFile(target)) {
          errors.push(`${relFile}: unresolved CSS url(${rawUrl})`);
        }
      } else if (clean.startsWith(`${normalizedBase}/`)) {
        const sub = clean.slice(normalizedBase.length + 1);
        const target = path.resolve(rootDir, sub);
        if (!isWithinDir(rootDir, target) || !isFile(target)) {
          errors.push(`${relFile}: unresolved CSS url(${rawUrl})`);
        }
      } else {
        errors.push(`${relFile}: CSS url(${rawUrl}) missing base "${normalizedBase}"`);
      }
    } else {
      const target = path.resolve(path.dirname(sourceFilePath), clean);
      if (!isWithinDir(rootDir, target) || !isFile(target)) {
        errors.push(`${relFile}: unresolved relative CSS url(${rawUrl})`);
      }
    }
  }
}

function checkInternalHref(href, relFile, rootDir, normalizedBase, kind, errors) {
  const targetPath = href.split('#')[0].split('?')[0];

  if (
    normalizedBase !== '' &&
    targetPath !== normalizedBase &&
    !targetPath.startsWith(`${normalizedBase}/`)
  ) {
    errors.push(`${relFile}: ${kind} "${href}" missing base "${normalizedBase}"`);
    return;
  }

  const subPath =
    normalizedBase === '' ? targetPath : targetPath.slice(normalizedBase.length);
  const decodedSub = decodeUriPath(subPath);
  const cleanSub = decodedSub.replace(/^\/+/, '');

  let resolved = false;
  if (cleanSub === '') {
    const indexTarget = path.resolve(rootDir, 'index.html');
    resolved = isWithinDir(rootDir, indexTarget) && isFile(indexTarget);
  } else if (decodedSub.endsWith('/')) {
    const dirIndex = path.resolve(rootDir, cleanSub, 'index.html');
    resolved = isWithinDir(rootDir, dirIndex) && isFile(dirIndex);
  } else {
    const fileTarget = path.resolve(rootDir, cleanSub);
    const dirIndex = path.resolve(rootDir, cleanSub, 'index.html');
    resolved =
      (isWithinDir(rootDir, fileTarget) && isFile(fileTarget)) ||
      (isWithinDir(rootDir, dirIndex) && isFile(dirIndex));
  }

  if (!resolved) {
    errors.push(`${relFile}: broken ${kind} "${href}"`);
  }
}

export function checkDist(distDir, { base = '/automations' } = {}) {
  const errors = [];
  const stats = { htmlFiles: 0, cssFiles: 0, internalLinks: 0, internalLinkAssets: 0 };
  const rootDir = path.resolve(distDir);
  const normalizedBase = base.replace(/\/+$/, '');

  if (!fs.existsSync(rootDir) || !fs.statSync(rootDir).isDirectory()) {
    errors.push(`dist directory not found: ${rootDir}`);
    return { errors, stats };
  }

  const allFiles = walkFiles(rootDir);
  let hasDarkToken = false;
  let hasLightToken = false;

  for (const filePath of allFiles) {
    const ext = path.extname(filePath).toLowerCase();
    const relFile = path.relative(rootDir, filePath).split(path.sep).join('/');

    if (ext === '.html') {
      stats.htmlFiles += 1;
      const rawHtml = fs.readFileSync(filePath, 'utf8');
      const noComments = rawHtml.replace(/<!--[\s\S]*?-->/g, '');

      // Inspect inline <style> blocks for CSS url() and raw #faf7ef rules
      const styleRe = /<style\b[^>]*>([\s\S]*?)<\/style>/gi;
      let styleMatch;
      while ((styleMatch = styleRe.exec(noComments)) !== null) {
        const strippedStyle = stripCssComments(styleMatch[1]);
        if (DARK_PAPER_TOKEN_RE.test(strippedStyle)) hasDarkToken = true;
        if (LIGHT_PAPER_TOKEN_RE.test(strippedStyle)) hasLightToken = true;
        checkCssUrls(strippedStyle, filePath, relFile, rootDir, normalizedBase, errors);
        checkCssSurfaceRules(strippedStyle, relFile, errors);
      }

      // Strip <script> and <style> bodies while preserving opening tags (e.g. <script src=...>)
      const scannableHtml = noComments
        .replace(/(<script\b[^>]*>)[\s\S]*?(<\/script>)/gi, '$1$2')
        .replace(/(<style\b[^>]*>)[\s\S]*?(<\/style>)/gi, '$1$2');

      const tagRe = /<([a-zA-Z][a-zA-Z0-9:-]*)\b((?:[^>"']|"[^"]*"|'[^']*')*)>/g;
      let tagMatch;
      while ((tagMatch = tagRe.exec(scannableHtml)) !== null) {
        const tagName = tagMatch[1].toLowerCase();
        const attrs = parseAttributes(tagMatch[2]);

        if ('src' in attrs && isExternalUrl(attrs.src)) {
          errors.push(`${relFile}: third-party <${tagName} src="${attrs.src}">`);
        }

        if (tagName === 'link' && 'href' in attrs) {
          const relTokens = (attrs.rel ?? '')
            .toLowerCase()
            .split(/\s+/)
            .filter(Boolean);
          if (relTokens.some((token) => ASSET_LINK_RELS.has(token))) {
            const href = attrs.href.trim();
            if (isExternalUrl(href)) {
              errors.push(
                `${relFile}: third-party <link rel="${attrs.rel}" href="${attrs.href}">`
              );
            } else if (href.startsWith('/') && !href.startsWith('//')) {
              stats.internalLinkAssets += 1;
              checkInternalHref(
                href,
                relFile,
                rootDir,
                normalizedBase,
                'internal link asset',
                errors
              );
            } else if (href && !href.startsWith('#') && !/^[a-z][a-z0-9+.-]*:/i.test(href)) {
              stats.internalLinkAssets += 1;
              const clean = decodeUriPath(href.split('#')[0].split('?')[0]);
              const target = path.resolve(path.dirname(filePath), clean);
              if (!clean || !isWithinDir(rootDir, target) || !isFile(target)) {
                errors.push(`${relFile}: broken internal link asset "${href}"`);
              }
            }
          }
        }

        if (tagName === 'a' && 'href' in attrs) {
          const href = attrs.href.trim();
          if (!href.startsWith('/') || href.startsWith('//')) {
            continue;
          }

          stats.internalLinks += 1;
          checkInternalHref(
            href,
            relFile,
            rootDir,
            normalizedBase,
            'internal link',
            errors
          );
        }
      }
    } else if (ext === '.css') {
      stats.cssFiles += 1;
      const rawCss = fs.readFileSync(filePath, 'utf8');
      const strippedCss = stripCssComments(rawCss);

      if (DARK_PAPER_TOKEN_RE.test(strippedCss)) hasDarkToken = true;
      if (LIGHT_PAPER_TOKEN_RE.test(strippedCss)) hasLightToken = true;

      checkCssUrls(strippedCss, filePath, relFile, rootDir, normalizedBase, errors);
      checkCssSurfaceRules(strippedCss, relFile, errors);
    }
  }

  if (!isFile(path.join(rootDir, 'pagefind', 'pagefind.js'))) {
    errors.push('missing search index: pagefind/pagefind.js not found');
  }

  if (!hasDarkToken) {
    errors.push('built CSS missing dark theme token #15130f');
  }
  if (!hasLightToken) {
    errors.push('built CSS missing light theme token #f4efe4');
  }

  return { errors, stats };
}

const isMain =
  Boolean(process.argv[1]) &&
  path.resolve(process.argv[1]) === path.resolve(fileURLToPath(import.meta.url));

if (isMain) {
  const scriptDir = path.dirname(fileURLToPath(import.meta.url));
  const distDir = process.argv[2]
    ? path.resolve(process.argv[2])
    : path.resolve(scriptDir, '..', 'dist');
  const base = process.argv[3] ?? '/automations';

  const { errors, stats } = checkDist(distDir, { base });
  if (errors.length === 0) {
    console.log(
      `check-dist: ok (${stats.htmlFiles} html, ${stats.cssFiles} css, ${stats.internalLinks} internal links, ${stats.internalLinkAssets} link assets)`
    );
  } else {
    for (const err of errors) {
      console.error(err);
    }
    process.exit(1);
  }
}
