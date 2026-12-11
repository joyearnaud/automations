import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ALLOWED_BRIGHT_FG = new Set([90, 91, 92, 93, 94]);
const ALLOWED_256_FG = new Set([59, 78, 203, 212, 214, 238, 241]);

const CSI_RE = /\x1b\[([0-?]*)([ -/]*)([@-~])/y;
const OSC_RE = /\x1b\](?:[^\x07\x1b]|\x1b(?!\\))*(?:\x07|\x1b\\)/y;
const OTHER_ESC_RE = /\x1b(?:[ -/]*[@-~])?/y;
const SGR_PARAMS_RE = /^\d+(?:;\d+)*$/;

function escapeHtml(text) {
  return text.replace(/[&<>]/g, (ch) => {
    if (ch === '&') return '&amp;';
    if (ch === '<') return '&lt;';
    return '&gt;';
  });
}

function formatSequence(seq) {
  return seq.replace(/\x1b/g, '\\x1b').replace(/\x07/g, '\\x07');
}

function stateClasses(state) {
  const classes = [];
  if (state.bold) classes.push('a-b');
  if (state.reverse) classes.push('a-rev');
  if (state.fg !== null) classes.push(`a-fg-${state.fg}`);
  return classes.join(' ');
}

function applySgrParams(params, state) {
  if (!SGR_PARAMS_RE.test(params)) {
    return null;
  }

  const codes = params.split(';').map(Number);
  const next = { ...state };

  for (let i = 0; i < codes.length; i += 1) {
    const code = codes[i];
    if (code === 0) {
      next.bold = false;
      next.reverse = false;
      next.fg = null;
    } else if (code === 1) {
      next.bold = true;
    } else if (code === 7) {
      next.reverse = true;
    } else if (ALLOWED_BRIGHT_FG.has(code)) {
      next.fg = String(code);
    } else if (code === 38) {
      if (i + 2 < codes.length && codes[i + 1] === 5 && ALLOWED_256_FG.has(codes[i + 2])) {
        next.fg = String(codes[i + 2]);
        i += 2;
      } else {
        return null;
      }
    } else {
      return null;
    }
  }

  return next;
}

export function ansiToHtml(input, options = {}) {
  if (typeof input !== 'string') {
    throw new TypeError('ansiToHtml: input must be a string');
  }

  const { strict = true } = options;
  const source = input.endsWith('\n') ? input.slice(0, -1) : input;

  let state = { bold: false, reverse: false, fg: null };
  let openClass = '';
  const out = [];

  function emitText(chunk) {
    if (chunk.length === 0) return;
    const desired = stateClasses(state);
    if (desired !== openClass) {
      if (openClass !== '') {
        out.push('</span>');
        openClass = '';
      }
      if (desired !== '') {
        out.push(`<span class="${desired}">`);
        openClass = desired;
      }
    }
    out.push(escapeHtml(chunk));
  }

  let pos = 0;
  while (pos < source.length) {
    const escIdx = source.indexOf('\x1b', pos);
    if (escIdx === -1) {
      emitText(source.slice(pos));
      break;
    }
    if (escIdx > pos) {
      emitText(source.slice(pos, escIdx));
      pos = escIdx;
    }

    CSI_RE.lastIndex = pos;
    const csi = CSI_RE.exec(source);
    if (csi) {
      const [raw, params, intermediates, finalByte] = csi;
      pos = CSI_RE.lastIndex;

      if (finalByte === 'm' && intermediates === '') {
        const nextState = applySgrParams(params, state);
        if (nextState) {
          state = nextState;
          const desired = stateClasses(state);
          if (openClass !== '' && desired !== openClass) {
            out.push('</span>');
            openClass = '';
          }
          continue;
        }
        if (strict) {
          throw new Error(`Unsupported ANSI SGR sequence: ${formatSequence(raw)}`);
        }
        continue;
      }

      if (strict) {
        throw new Error(`Unsupported non-SGR CSI sequence: ${formatSequence(raw)}`);
      }
      continue;
    }

    OSC_RE.lastIndex = pos;
    const osc = OSC_RE.exec(source);
    if (osc) {
      const [raw] = osc;
      pos = OSC_RE.lastIndex;
      if (strict) {
        throw new Error(`Unsupported ANSI OSC sequence: ${formatSequence(raw)}`);
      }
      continue;
    }

    OTHER_ESC_RE.lastIndex = pos;
    const other = OTHER_ESC_RE.exec(source);
    const raw = other ? other[0] : source[pos];
    pos = other ? OTHER_ESC_RE.lastIndex : pos + 1;
    if (strict) {
      throw new Error(`Unsupported escape sequence: ${formatSequence(raw)}`);
    }
  }

  if (openClass !== '') {
    out.push('</span>');
  }

  return out.join('');
}

const isMain =
  Boolean(process.argv[1]) &&
  path.resolve(process.argv[1]) === path.resolve(fileURLToPath(import.meta.url));

if (isMain) {
  const args = process.argv.slice(2);
  let strict = true;

  for (const arg of args) {
    if (arg === '--strict') {
      strict = true;
    } else if (arg === '--lenient') {
      strict = false;
    } else {
      console.error(`ansi-to-html: unknown argument "${arg}" (expected --strict or --lenient)`);
      process.exit(2);
    }
  }

  const input = fs.readFileSync(0, 'utf8');
  try {
    process.stdout.write(ansiToHtml(input, { strict }));
  } catch (err) {
    console.error(`ansi-to-html: ${err.message}`);
    process.exit(1);
  }
}
