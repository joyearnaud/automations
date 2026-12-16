import assert from 'node:assert/strict';
import test from 'node:test';
import { ansiToHtml } from './ansi-to-html.mjs';

const BRIGHT_FGS = [90, 91, 92, 93, 94];
const PALETTE_256_FGS = [59, 78, 203, 212, 214, 238, 241];

test('renders every contracted SGR sequence and closes spans cleanly', () => {
  assert.equal(ansiToHtml('\x1b[1mbold\x1b[0m plain'), '<span class="a-b">bold</span> plain');
  assert.equal(ansiToHtml('\x1b[7m \x1b[0m'), '<span class="a-rev"> </span>');

  for (const code of BRIGHT_FGS) {
    assert.equal(
      ansiToHtml(`\x1b[${code}mtxt\x1b[0m`),
      `<span class="a-fg-${code}">txt</span>`
    );
    assert.equal(
      ansiToHtml(`\x1b[1;${code}mtxt\x1b[0m`),
      `<span class="a-b a-fg-${code}">txt</span>`
    );
  }

  for (const code of PALETTE_256_FGS) {
    assert.equal(
      ansiToHtml(`\x1b[38;5;${code}mtxt\x1b[0m`),
      `<span class="a-fg-${code}">txt</span>`
    );
    assert.equal(
      ansiToHtml(`\x1b[1;38;5;${code}mtxt\x1b[0m`),
      `<span class="a-b a-fg-${code}">txt</span>`
    );
  }

  // Combined sequence examples from the contract
  assert.equal(
    ansiToHtml('\x1b[1;92m✓\x1b[0m \x1b[38;5;212mNightly\x1b[0m \x1b[1;38;5;214mwarn\x1b[0m \x1b[38;5;59mmuted\x1b[0m'),
    '<span class="a-b a-fg-92">✓</span> <span class="a-fg-212">Nightly</span> <span class="a-b a-fg-214">warn</span> <span class="a-fg-59">muted</span>'
  );

  // Reverse-video cells of the agenda and graph: bright and palette colours
  assert.equal(ansiToHtml('\x1b[7;92m✓\x1b[0m'), '<span class="a-rev a-fg-92">✓</span>');
  assert.equal(ansiToHtml('\x1b[7;38;5;241m·\x1b[0m'), '<span class="a-rev a-fg-241">·</span>');

  // Unclosed styles close cleanly at EOF
  assert.equal(ansiToHtml('\x1b[1;92munclosed'), '<span class="a-b a-fg-92">unclosed</span>');

  // Strips a single trailing newline from tui-snapshot before wrapping
  assert.equal(ansiToHtml('\x1b[92mOK\x1b[0m\n'), '<span class="a-fg-92">OK</span>');
  assert.equal(ansiToHtml('line1\nline2\n'), 'line1\nline2');
  assert.equal(ansiToHtml('line1\n\n'), 'line1\n');
});

test('escapes HTML special characters inside and outside spans', () => {
  const input = 'a < b & c > d \x1b[38;5;212m▌ ─ 🟢 <tag & "ok">\x1b[0m\n';
  assert.equal(
    ansiToHtml(input),
    'a &lt; b &amp; c &gt; d <span class="a-fg-212">▌ ─ 🟢 &lt;tag &amp; "ok"&gt;</span>'
  );
});

test('strict mode rejects unmapped SGR and non-SGR sequences', () => {
  const rejected = [
    { input: '\x1b[38;2;255;0;0mx\x1b[0m', expected: '38;2;255;0;0m' },
    { input: '\x1b[42mx\x1b[0m', expected: '42m' },
    { input: '\x1b[38;5;196mx\x1b[0m', expected: '38;5;196m' },
    { input: '\x1b[2Jx', expected: '2J' },
    { input: '\x1b]0;title\x07x', expected: ']0;title' },
    { input: '\x1b]0;title\x1b\\x', expected: ']0;title' },
    { input: '\x1b[mx', expected: '[m' },
    { input: '\x1b(Bx', expected: '(B' },
  ];

  for (const { input, expected } of rejected) {
    assert.throws(
      () => ansiToHtml(input, { strict: true }),
      (err) => {
        assert.ok(err instanceof Error);
        assert.ok(
          err.message.includes(expected),
          `expected error "${err.message}" to include "${expected}"`
        );
        return true;
      }
    );
  }
});

test('lenient mode strips non-SGR and unmapped sequences without leaking ESC', () => {
  const input =
    '\x1b]0;title\x07\x1b[2J\x1b[38;2;255;0;0mhello \x1b[42mworld \x1b[92mOK\x1b[0m\x1b]0;end\x1b\\\x1b(B\x1b';
  const out = ansiToHtml(input, { strict: false });
  assert.equal(out.includes('\x1b'), false);
  assert.equal(out, 'hello world <span class="a-fg-92">OK</span>');
});
