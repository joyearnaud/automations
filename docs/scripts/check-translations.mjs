import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const PAGE_EXTENSIONS = new Set(['.md', '.mdx']);

function findAstroConfig(startDir) {
  let dir = path.resolve(startDir);
  for (;;) {
    const candidate = path.join(dir, 'astro.config.mjs');
    if (fs.existsSync(candidate)) {
      return candidate;
    }
    const parent = path.dirname(dir);
    if (parent === dir) {
      throw new Error(`check-translations: no astro.config.mjs above ${startDir}`);
    }
    dir = parent;
  }
}

function skipString(source, start) {
  const quote = source[start];
  for (let i = start + 1; i < source.length; i += 1) {
    if (source[i] === '\\') {
      i += 1;
    } else if (source[i] === quote) {
      return i;
    }
  }
  return source.length - 1;
}

function unquote(literal) {
  if (literal.length >= 2 && (literal[0] === '"' || literal[0] === "'" || literal[0] === '`')) {
    return literal.slice(1, -1);
  }
  return literal;
}

function parseLocaleKeys(source, braceIndex) {
  const keys = [];
  let depth = 0;
  let token = '';

  for (let i = braceIndex; i < source.length; i += 1) {
    const ch = source[i];
    if (ch === '"' || ch === "'" || ch === '`') {
      const end = skipString(source, i);
      if (depth === 1) {
        token = unquote(source.slice(i, end + 1));
      }
      i = end;
      continue;
    }
    if (ch === '{' || ch === '[' || ch === '(') {
      depth += 1;
      if (depth === 1) {
        token = '';
      }
      continue;
    }
    if (ch === '}' || ch === ']' || ch === ')') {
      depth -= 1;
      token = '';
      if (depth === 0) {
        break;
      }
      continue;
    }
    if (depth !== 1) {
      continue;
    }
    if (ch === ':') {
      const key = token.trim();
      if (key !== '') {
        keys.push(key);
      }
      token = '';
    } else if (ch === ',') {
      token = '';
    } else {
      token += ch;
    }
  }

  return keys;
}

// The non-root locale codes of Starlight's `locales` option: the keys of the
// `locales: { … }` object literal, read from the config source because the
// starlight() integration does not expose them after definition.
function readNonRootLocales(configPath) {
  const source = fs.readFileSync(configPath, 'utf8');
  const match = source.match(/\blocales\s*:\s*\{/);
  if (!match) {
    throw new Error(`check-translations: no locales block in ${configPath}`);
  }
  const braceIndex = match.index + match[0].length - 1;
  return parseLocaleKeys(source, braceIndex).filter((code) => code !== 'root');
}

function walkPages(dir) {
  const pages = [];
  if (!fs.existsSync(dir)) {
    return pages;
  }

  function walk(current, prefix) {
    const entries = fs.readdirSync(current, { withFileTypes: true });
    entries.sort((a, b) => a.name.localeCompare(b.name));
    for (const entry of entries) {
      const rel = prefix === '' ? entry.name : `${prefix}/${entry.name}`;
      if (entry.isDirectory()) {
        walk(path.join(current, entry.name), rel);
      } else if (entry.isFile() && PAGE_EXTENSIONS.has(path.extname(entry.name))) {
        pages.push(rel);
      }
    }
  }

  walk(dir, '');
  return pages;
}

/**
 * Check the localized pages of docsDir against the English root pages.
 *
 * Every declared non-root locale (Starlight's `locales` keys other than
 * `root`) contributes its pages under docsDir/<locale>. A localized page with
 * no English twin at the same relative path is an error (the site must not
 * ship a translation of a page that does not exist); an English page with no
 * translated twin is reported as missing under its locale (`<locale>/<path>`),
 * so a page present in one locale never hides its absence in another.
 */
export function checkTranslations(docsDir) {
  const configPath = findAstroConfig(docsDir);
  const localeCodes = readNonRootLocales(configPath);
  const localeDirs = new Set(localeCodes);
  const rootPages = walkPages(docsDir).filter((rel) => !localeDirs.has(rel.split('/')[0]));

  const errors = [];
  const missing = [];

  for (const locale of localeCodes) {
    const localePages = walkPages(path.join(docsDir, locale));
    const localePageSet = new Set(localePages);
    for (const rel of localePages) {
      if (!rootPages.includes(rel)) {
        errors.push(`${locale}/${rel}: no English page at ${rel}`);
      }
    }
    for (const rel of rootPages) {
      if (!localePageSet.has(rel)) {
        missing.push(`${locale}/${rel}`);
      }
    }
  }

  return { errors, missing };
}

const isMain =
  Boolean(process.argv[1]) &&
  path.resolve(process.argv[1]) === path.resolve(fileURLToPath(import.meta.url));

if (isMain) {
  const docsDir = process.argv[2] ? path.resolve(process.argv[2]) : path.resolve(import.meta.dirname, '../src/content/docs');
  const { errors, missing } = checkTranslations(docsDir);
  if (errors.length === 0) {
    console.log(`check-translations: ok (${missing.length} page(s) still English only)`);
  } else {
    for (const err of errors) {
      console.error(err);
    }
    process.exitCode = 1;
  }
}
