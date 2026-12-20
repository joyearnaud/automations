import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const CLI_EXIT_CODES = ['0', '1', '2', '130'];

const DEFAULT_REPO_ROOT = path.resolve(import.meta.dirname, '../..');

// The key paths of the state tree, English names first, then the French
// names the runs recorded before the English ones still carry.
const KEY_FILE_PATHS = [
  'tick.state',
  'launchd.log',
  'AutomationNotifier.app',
  'open-automation.command',
  'state.json',
  'meta.json',
  'prompt.txt',
  'report.md',
  'journal.log',
  'output.json',
  'rapport.md',
  'sortie.json',
  'io.github.joyearnaud.automations.plist',
];

const STATE_JSON_STRUCTS = ['TickState', 'AutomationState', 'RunMeta'];

const ENV_SOURCE_FILES = [
  'internal/registry/registry.go',
  'internal/state/state.go',
  'internal/cli/terminal.go',
  'internal/cli/lang.go',
  'internal/agent/agent.go',
];

function escapeRegex(str) {
  return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function readOptionalFile(filePath) {
  try {
    return fs.readFileSync(filePath, 'utf8');
  } catch (err) {
    if (err && err.code === 'ENOENT') {
      return null;
    }
    throw err;
  }
}

/**
 * Strip Go // and /* *\/ comments while keeping string, raw-string, and rune
 * literals untouched.
 */
function stripGoComments(src) {
  let out = '';
  let i = 0;
  const n = src.length;

  while (i < n) {
    const ch = src[i];
    const next = i + 1 < n ? src[i + 1] : '';

    if (ch === '/' && next === '/') {
      i += 2;
      while (i < n && src[i] !== '\n') i += 1;
      continue;
    }
    if (ch === '/' && next === '*') {
      i += 2;
      while (i + 1 < n && !(src[i] === '*' && src[i + 1] === '/')) {
        if (src[i] === '\n') out += '\n';
        i += 1;
      }
      i += 2;
      continue;
    }
    if (ch === '`') {
      out += ch;
      i += 1;
      while (i < n) {
        out += src[i];
        if (src[i] === '`') {
          i += 1;
          break;
        }
        i += 1;
      }
      continue;
    }
    if (ch === '"' || ch === "'") {
      const quote = ch;
      out += ch;
      i += 1;
      while (i < n) {
        const c = src[i];
        out += c;
        if (c === '\\' && i + 1 < n) {
          out += src[i + 1];
          i += 2;
          continue;
        }
        i += 1;
        if (c === quote) break;
      }
      continue;
    }
    out += ch;
    i += 1;
  }
  return out;
}

/**
 * Scan forward from a known opening delimiter (`{` or `(`) respecting Go
 * literals and return the index of its matching closing delimiter, or -1.
 */
function findMatchingDelimiter(src, openIdx, openChar, closeChar) {
  let depth = 0;
  let i = openIdx;
  const n = src.length;

  while (i < n) {
    const ch = src[i];
    if (ch === '`') {
      i += 1;
      while (i < n && src[i] !== '`') i += 1;
      i += 1;
      continue;
    }
    if (ch === '"' || ch === "'") {
      const quote = ch;
      i += 1;
      while (i < n) {
        if (src[i] === '\\' && i + 1 < n) {
          i += 2;
          continue;
        }
        if (src[i] === quote) {
          i += 1;
          break;
        }
        i += 1;
      }
      continue;
    }
    if (ch === openChar) {
      depth += 1;
    } else if (ch === closeChar) {
      depth -= 1;
      if (depth === 0) return i;
    }
    i += 1;
  }
  return -1;
}

function extractGoStructBody(strippedGo, structName) {
  const re = new RegExp(`\\btype\\s+${escapeRegex(structName)}\\s+struct\\s*\\{`);
  const match = re.exec(strippedGo);
  if (!match) return null;
  const openBrace = match.index + match[0].length - 1;
  const closeBrace = findMatchingDelimiter(strippedGo, openBrace, '{', '}');
  if (closeBrace < 0) return null;
  return strippedGo.slice(openBrace + 1, closeBrace);
}

function extractGoFuncBody(strippedGo, funcName) {
  const re = new RegExp(`\\bfunc\\s+(?:\\([^)]*\\)\\s*)?${escapeRegex(funcName)}\\s*\\(`);
  const match = re.exec(strippedGo);
  if (!match) return null;
  const openParen = match.index + match[0].length - 1;
  const closeParen = findMatchingDelimiter(strippedGo, openParen, '(', ')');
  if (closeParen < 0) return null;

  let parenDepth = 0;
  let openBrace = -1;
  for (let i = closeParen + 1; i < strippedGo.length; i += 1) {
    const ch = strippedGo[i];
    if (ch === '(') parenDepth += 1;
    else if (ch === ')') parenDepth = Math.max(0, parenDepth - 1);
    else if (ch === '{' && parenDepth === 0) {
      openBrace = i;
      break;
    }
  }
  if (openBrace < 0) return null;
  const closeBrace = findMatchingDelimiter(strippedGo, openBrace, '{', '}');
  if (closeBrace < 0) return null;
  return strippedGo.slice(openBrace + 1, closeBrace);
}

/**
 * Read the message table of a language: the single
 * `var <Name> = map[string]string{…}` literal of
 * `internal/i18n/messages/<code>.go`, one `"key": "value"` pair per line
 * with the Go escapes decoded. Returns null when the file or the literal
 * is missing. Back-quoted raw values (`cli.usage`, `cli.notify.*Help`) do
 * not match the pair regex and are skipped. Throws when a pair holds a Go
 * escape JSON does not decode, naming the file and the key.
 */
export function readMessageMap(code, repoRoot = DEFAULT_REPO_ROOT) {
  const raw = readOptionalFile(
    path.join(repoRoot, 'internal', 'i18n', 'messages', `${code}.go`)
  );
  if (raw === null) return null;
  const stripped = stripGoComments(raw);
  const open = /\bvar\s+\w+\s*=\s*map\[string\]string\s*\{/.exec(stripped);
  if (!open) return null;
  const openBrace = open.index + open[0].length - 1;
  const closeBrace = findMatchingDelimiter(stripped, openBrace, '{', '}');
  if (closeBrace < 0) return null;
  const body = stripped.slice(openBrace + 1, closeBrace);
  const table = {};
  const relPath = `internal/i18n/messages/${code}.go`;
  for (const pair of body.matchAll(/"((?:[^"\\]|\\.)*)"\s*:\s*"((?:[^"\\]|\\.)*)"/g)) {
    try {
      table[JSON.parse(`"${pair[1]}"`)] = JSON.parse(`"${pair[2]}"`);
    } catch (err) {
      throw new Error(`${relPath}: cannot decode message "${pair[1]}": ${err.message}`);
    }
  }
  return table;
}

function extractStructTags(structBody, tagKey) {
  const tags = [];
  const seen = new Set();
  const tagRe = new RegExp('`[^`]*\\b' + escapeRegex(tagKey) + ':"([^",]+)(?:,[^"]*)?"[^`]*`', 'g');
  for (const match of structBody.matchAll(tagRe)) {
    const val = match[1];
    if (val === '-' || seen.has(val)) continue;
    seen.add(val);
    tags.push(val);
  }
  return tags;
}

function extractUsageSubcommands(strippedCliGo) {
  const match = /\bconst\s+usageText\s*=\s*`([^`]+)`/.exec(strippedCliGo);
  if (!match) return null;
  const subcommands = [];
  const seen = new Set();
  for (const line of match[1].split('\n')) {
    const lineMatch = /^\s{2}([a-z][a-z0-9-]*)\b/.exec(line);
    if (!lineMatch) continue;
    const cmd = lineMatch[1];
    if (!seen.has(cmd)) {
      seen.add(cmd);
      subcommands.push(cmd);
    }
  }
  return subcommands;
}

function normalizeKey(raw) {
  if (raw === 'up') return '↑';
  if (raw === 'down') return '↓';
  if (/^[A-Z]$/.test(raw)) return raw.toLowerCase();
  return raw;
}

function extractKeybindings(strippedKeysGo) {
  const keys = [];
  const seen = new Set();
  const add = (k) => {
    const norm = normalizeKey(k);
    if (!seen.has(norm)) {
      seen.add(norm);
      keys.push(norm);
    }
  };
  let foundCall = false;
  for (const callMatch of strippedKeysGo.matchAll(/\bWithKeys\(([^)]*)\)/g)) {
    foundCall = true;
    for (const strMatch of callMatch[1].matchAll(/"([^"]+)"/g)) {
      add(strMatch[1]);
    }
  }
  if (!foundCall) return null;
  add('ctrl+c');
  return keys;
}

function extractStringConstants(strippedGo, prefix) {
  const values = [];
  const seen = new Set();
  const re = new RegExp(`\\b${escapeRegex(prefix)}[A-Z]\\w*\\s*=\\s*"([^"]+)"`, 'g');
  for (const match of strippedGo.matchAll(re)) {
    if (!seen.has(match[1])) {
      seen.add(match[1]);
      values.push(match[1]);
    }
  }
  return values;
}

function extractReturnStrings(funcBody) {
  const values = [];
  const seen = new Set();
  for (const match of funcBody.matchAll(/\breturn\s+"([^"]+)"/g)) {
    if (!seen.has(match[1])) {
      seen.add(match[1]);
      values.push(match[1]);
    }
  }
  return values;
}

// extractNoRunGlyphs reads the glyphs lastRun builds its cell from; the
// declaration names other variables after glyph.
function extractNoRunGlyphs(strippedListGo) {
  const body = extractGoFuncBody(strippedListGo, 'lastRun');
  if (!body) return null;
  const glyphs = [];
  const seen = new Set();
  for (const match of body.matchAll(/\bglyph(?:\s*,\s*\w+)*\s*:?\s*=\s*"([^"]+)"/g)) {
    if (!seen.has(match[1])) {
      seen.add(match[1]);
      glyphs.push(match[1]);
    }
  }
  return glyphs;
}

// extractEnvVars collects the environment variable names a Go source reads:
// the literal arguments of os.Getenv/os.LookupEnv, the second argument of
// envValue, "NAME=" assignments, and the names of a range over a []string
// literal that feeds os.Getenv — lang.go reads LANG, LC_ALL and LC_MESSAGES
// that way; the uppercase-only filter keeps program names and paths out.
function extractEnvVars(strippedGo) {
  const vars = [];
  const seen = new Set();
  const add = (name) => {
    if (!seen.has(name)) {
      seen.add(name);
      vars.push(name);
    }
  };
  for (const m of strippedGo.matchAll(/\bos\.(?:Getenv|LookupEnv)\(\s*"([A-Z][A-Z0-9_]*)"\s*\)/g)) {
    add(m[1]);
  }
  for (const m of strippedGo.matchAll(/\benvValue\(\s*[^,]+,\s*"([A-Z][A-Z0-9_]*)"\s*\)/g)) {
    add(m[1]);
  }
  for (const m of strippedGo.matchAll(/\brange\s+\[\]string\s*\{([^}]*)\}/g)) {
    for (const s of m[1].matchAll(/"([A-Z][A-Z0-9_]*)"/g)) {
      add(s[1]);
    }
  }
  for (const m of strippedGo.matchAll(/"([A-Z][A-Z0-9_]*)="/g)) {
    add(m[1]);
  }
  return vars;
}

function extractInlineCodeTokens(markdown) {
  const withoutFences = markdown.replace(/^```[\s\S]*?^```/gm, '');
  const tokens = new Set();
  for (const match of withoutFences.matchAll(/(?<!`)`([^`\n]+)`(?!`)/g)) {
    tokens.add(match[1]);
  }
  return tokens;
}

function hasPathMention(markdown, filename) {
  const re = new RegExp(
    `(?:^|[\\s/\\\\\`"'({<\\[])${escapeRegex(filename)}(?:$|[\\s/\\\\\`"'})>\\]:,;])`,
    'm'
  );
  return re.test(markdown);
}

export function verifyReference(repoRoot) {
  const root = path.resolve(repoRoot);
  const errors = [];
  let checked = 0;

  const refDir = path.join(root, 'docs', 'src', 'content', 'docs', 'reference');

  const readGo = (relPath) => {
    const raw = readOptionalFile(path.join(root, relPath));
    if (raw === null) {
      errors.push(`missing Go source: ${relPath}`);
      return null;
    }
    return stripGoComments(raw);
  };

  const readRef = (filename) => {
    const relPath = `docs/src/content/docs/reference/${filename}`;
    const raw = readOptionalFile(path.join(refDir, filename));
    if (raw === null) {
      errors.push(`missing reference page: ${relPath}`);
      return null;
    }
    return raw;
  };

  // 1. CLI subcommands and exit codes -> reference/cli.md
  {
    const cliGo = readGo('internal/cli/cli.go');
    const cliMd = readRef('cli.md');
    if (cliGo !== null && cliMd !== null) {
      const subcommands = extractUsageSubcommands(cliGo);
      if (!subcommands || subcommands.length === 0) {
        errors.push('internal/cli/cli.go: could not extract usageText subcommands');
      } else {
        const tokens = extractInlineCodeTokens(cliMd);
        for (const cmd of subcommands) {
          checked += 1;
          const cmdRe = new RegExp(`(?:^|\\s)(?:automation\\s+)?${escapeRegex(cmd)}(?:$|\\s)`);
          const found = [...tokens].some((tok) => cmdRe.test(tok));
          if (!found) {
            errors.push(
              `reference/cli.md: missing CLI subcommand "${cmd}" (from internal/cli/cli.go)`
            );
          }
        }
        for (const code of CLI_EXIT_CODES) {
          checked += 1;
          if (!tokens.has(code)) {
            errors.push(`reference/cli.md: missing exit code "${code}"`);
          }
        }
      }
    }
  }

  // 2. TOML fields -> reference/toml-fields.md
  const registryGo = readGo('internal/registry/registry.go');
  {
    const tomlMd = readRef('toml-fields.md');
    if (registryGo !== null && tomlMd !== null) {
      const body = extractGoStructBody(registryGo, 'Automation');
      const keys = body ? extractStructTags(body, 'toml') : [];
      if (keys.length === 0) {
        errors.push('internal/registry/registry.go: could not extract Automation toml tags');
      } else {
        const tokens = extractInlineCodeTokens(tomlMd);
        for (const key of keys) {
          checked += 1;
          if (!tokens.has(key)) {
            errors.push(
              `reference/toml-fields.md: missing TOML field "${key}" (from internal/registry/registry.go)`
            );
          }
        }
      }
    }
  }

  // 3. Keybindings -> reference/keybindings.md
  {
    const keysGo = readGo('internal/tui/keys.go');
    const keysMd = readRef('keybindings.md');
    if (keysGo !== null && keysMd !== null) {
      const keys = extractKeybindings(keysGo);
      if (!keys || keys.length === 0) {
        errors.push('internal/tui/keys.go: could not extract WithKeys bindings');
      } else {
        const tokens = extractInlineCodeTokens(keysMd);
        for (const key of keys) {
          checked += 1;
          if (!tokens.has(key)) {
            errors.push(
              `reference/keybindings.md: missing backticked keybinding token \`${key}\` (from internal/tui/keys.go)`
            );
          }
        }
      }
    }
  }

  // 4. Statuses, triggers, glyphs, labels, and no-run glyph -> reference/statuses.md
  const stateGo = readGo('internal/state/state.go');
  {
    const listGo = readGo('internal/cli/list.go');
    const statusesMd = readRef('statuses.md');
    const frStatusesMd = readOptionalFile(
      path.join(root, 'docs', 'src', 'content', 'docs', 'fr', 'reference', 'statuses.md')
    );
    if (frStatusesMd === null) {
      errors.push('missing reference page: docs/src/content/docs/fr/reference/statuses.md');
    }
    if (stateGo !== null && listGo !== null && statusesMd !== null) {
      const statuses = extractStringConstants(stateGo, 'Status');
      const triggers = extractStringConstants(stateGo, 'Trigger');
      const glyphBody = extractGoFuncBody(stateGo, 'Glyph');
      const glyphs = glyphBody ? extractReturnStrings(glyphBody) : [];
      const noRunGlyphs = extractNoRunGlyphs(listGo);
      const readMessages = (code) => {
        try {
          return { table: readMessageMap(code, root), error: null };
        } catch (err) {
          return { table: null, error: err.message };
        }
      };
      const enRead = readMessages('en');
      const frRead = readMessages('fr');
      const enMessages = enRead.table;
      const frMessages = frRead.table;

      if (statuses.length === 0) {
        errors.push('internal/state/state.go: could not extract Status* constants');
      }
      if (triggers.length === 0) {
        errors.push('internal/state/state.go: could not extract Trigger* constants');
      }
      if (glyphs.length === 0) {
        errors.push('internal/state/state.go: could not extract Glyph symbols');
      }
      if (enRead.error !== null) {
        errors.push(enRead.error);
      } else if (enMessages === null) {
        errors.push('internal/i18n/messages/en.go: could not extract message map');
      }
      if (frRead.error !== null) {
        errors.push(frRead.error);
      } else if (frMessages === null) {
        errors.push('internal/i18n/messages/fr.go: could not extract message map');
      }
      if (!noRunGlyphs || noRunGlyphs.length === 0) {
        errors.push('internal/cli/list.go: could not extract no-run glyph from lastRun');
      }

      const tokens = extractInlineCodeTokens(statusesMd);
      for (const status of statuses) {
        checked += 1;
        if (!tokens.has(status)) {
          errors.push(
            `reference/statuses.md: missing status "${status}" (from internal/state/state.go)`
          );
        }
      }
      for (const trigger of triggers) {
        checked += 1;
        if (!tokens.has(trigger)) {
          errors.push(
            `reference/statuses.md: missing trigger "${trigger}" (from internal/state/state.go)`
          );
        }
      }
      for (const glyph of glyphs) {
        checked += 1;
        if (!tokens.has(glyph)) {
          errors.push(
            `reference/statuses.md: missing glyph \`${glyph}\` (from internal/state/state.go)`
          );
        }
      }
      for (const [key, enLabel] of Object.entries(enMessages ?? {})) {
        if (!key.startsWith('status.')) continue;
        checked += 1;
        if (frMessages !== null && !(key in frMessages)) {
          errors.push(`internal/i18n/messages/fr.go: missing status key "${key}"`);
        }
        if (!statusesMd.includes(enLabel)) {
          errors.push(`reference/statuses.md: missing English label "${enLabel}"`);
        }
        const frLabel = frMessages?.[key];
        if (typeof frLabel === 'string') {
          checked += 1;
          if (!statusesMd.includes(frLabel)) {
            errors.push(`reference/statuses.md: missing French label "${frLabel}"`);
          }
          checked += 1;
          if (frStatusesMd !== null && !frStatusesMd.includes(frLabel)) {
            errors.push(`fr/reference/statuses.md: missing French label "${frLabel}"`);
          }
        }
      }
      for (const glyph of noRunGlyphs ?? []) {
        checked += 1;
        if (!tokens.has(glyph)) {
          errors.push(
            `reference/statuses.md: missing no-run glyph \`${glyph}\` (from internal/cli/list.go)`
          );
        }
      }
    }
  }

  // 5. Environment variables -> reference/environment.md
  {
    const envSources = new Map([
      ['internal/registry/registry.go', registryGo],
      ['internal/state/state.go', stateGo],
    ]);
    for (const relPath of ENV_SOURCE_FILES) {
      if (!envSources.has(relPath)) {
        envSources.set(relPath, readGo(relPath));
      }
    }
    const envMd = readRef('environment.md');
    const allSourcesLoaded = [...envSources.values()].every((src) => src !== null);
    if (allSourcesLoaded && envMd !== null) {
      const envVars = new Map();
      for (const [relPath, src] of envSources) {
        for (const name of extractEnvVars(src)) {
          if (!envVars.has(name)) {
            envVars.set(name, relPath);
          }
        }
      }
      if (envVars.size === 0) {
        errors.push('could not extract environment variables from Go sources');
      } else {
        const tokens = extractInlineCodeTokens(envMd);
        for (const [name, relPath] of envVars) {
          checked += 1;
          if (!tokens.has(name)) {
            errors.push(
              `reference/environment.md: missing environment variable "${name}" (from ${relPath})`
            );
          }
        }
      }
    }
  }

  // 6. Key paths and JSON state keys -> reference/files.md
  {
    const filesMd = readRef('files.md');
    if (filesMd !== null) {
      for (const keyPath of KEY_FILE_PATHS) {
        checked += 1;
        if (!hasPathMention(filesMd, keyPath)) {
          errors.push(`reference/files.md: missing key path "${keyPath}"`);
        }
      }
      if (stateGo !== null) {
        const tokens = extractInlineCodeTokens(filesMd);
        for (const structName of STATE_JSON_STRUCTS) {
          const body = extractGoStructBody(stateGo, structName);
          if (!body) continue;
          for (const key of extractStructTags(body, 'json')) {
            checked += 1;
            if (!tokens.has(key)) {
              errors.push(
                `reference/files.md: missing JSON field "${key}" from ${structName} (internal/state/state.go)`
              );
            }
          }
        }
      }
    }
  }

  return { errors, checked };
}

const isMain =
  Boolean(process.argv[1]) &&
  path.resolve(process.argv[1]) === path.resolve(fileURLToPath(import.meta.url));

if (isMain) {
  const defaultRoot = path.resolve(import.meta.dirname, '../..');
  const repoRoot = process.argv[2] ? path.resolve(process.argv[2]) : defaultRoot;
  const { errors, checked } = verifyReference(repoRoot);
  if (errors.length === 0) {
    console.log(`verify-reference: ok (${checked} checks)`);
  } else {
    for (const err of errors) {
      console.error(err);
    }
    process.exitCode = 1;
  }
}
