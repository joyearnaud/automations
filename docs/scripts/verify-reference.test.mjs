import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { readMessageMap, verifyReference } from './verify-reference.mjs';

const REPO_ROOT = path.resolve(import.meta.dirname, '../..');

// The Go sources and reference pages verifyReference reads, copied into a
// temporary directory so a test can drift one of them against the rest of
// the real repository.
const REPO_FILES_READ = [
  'internal/cli/cli.go',
  'internal/cli/list.go',
  'internal/cli/terminal.go',
  'internal/cli/lang.go',
  'internal/registry/registry.go',
  'internal/state/state.go',
  'internal/tui/keys.go',
  'internal/agent/agent.go',
  'internal/i18n/messages/en.go',
  'internal/i18n/messages/fr.go',
  'docs/src/content/docs/reference/cli.md',
  'docs/src/content/docs/reference/toml-fields.md',
  'docs/src/content/docs/reference/keybindings.md',
  'docs/src/content/docs/reference/statuses.md',
  'docs/src/content/docs/fr/reference/statuses.md',
  'docs/src/content/docs/reference/environment.md',
  'docs/src/content/docs/reference/files.md',
];

function writeFile(root, relPath, content) {
  const fullPath = path.join(root, relPath);
  fs.mkdirSync(path.dirname(fullPath), { recursive: true });
  fs.writeFileSync(fullPath, content);
}

function withTempRepo(files, fn) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'verify-reference-test-'));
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

function withRepoCopy(overrides, fn) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'verify-reference-repo-'));
  try {
    for (const relPath of REPO_FILES_READ) {
      writeFile(dir, relPath, fs.readFileSync(path.join(REPO_ROOT, relPath), 'utf8'));
    }
    for (const [relPath, content] of Object.entries(overrides)) {
      writeFile(dir, relPath, content);
    }
    return fn(dir);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

const MINIMAL_CLI_GO = `package cli

const usageText = \`Usage : automation <commande> [arguments]

Commandes :
  (sans argument)                             ouvre l'interface texte
  list                                        tableau des automatisations
  run <slug>                                  lance maintenant et affiche le rapport
  runs <slug>                                 historique des exécutions
  help                                        cette aide
\`
`;

const MINIMAL_LIST_GO = `package cli

func lastRun() string {
	glyph, facts := "∅", ""
	return glyph + facts
}
`;

const MINIMAL_TERMINAL_GO = `package cli

import "os"

func colorsOn() bool {
	if _, set := os.LookupEnv("NO_COLOR"); set {
		return false
	}
	return true
}
`;

const MINIMAL_LANG_GO = `package cli

import "os"

func lang() string {
	if v := os.Getenv("AUTOMATION_LANG"); v != "" {
		return v
	}
	for _, name := range []string{"LANG", "LC_ALL", "LC_MESSAGES"} {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}
`;

const MINIMAL_REGISTRY_GO = `package registry

import "os"

type Automation struct {
	Slug           string \`toml:"-"\`
	Name           string \`toml:"name"\`
	TimeoutMinutes int    \`toml:"timeout_minutes"\`
}

func DefaultDir() string {
	return os.Getenv("AUTOMATIONS_CONFIG_DIR")
}
`;

const MINIMAL_STATE_GO = `package state

import "os"

const (
	TriggerSchedule = "schedule"
	TriggerManual   = "manual"
)

const (
	StatusCompleted   = "completed"
	StatusInterrupted = "interrupted"
)

func Glyph(status string) string {
	switch status {
	case StatusCompleted:
		return "✓"
	case StatusInterrupted:
		return "⚠"
	}
	return "?"
}

func DefaultRoot() string {
	return os.Getenv("AUTOMATIONS_STATE_DIR")
}

type TickState struct {
	LastTickAt string \`json:"last_tick_at"\`
}

type AutomationState struct {
	NextAt string \`json:"next_at"\`
}

type RunMeta struct {
	Slug string \`json:"slug"\`
	ID   string \`json:"-"\`
}
`;

const MINIMAL_MESSAGES_EN_GO = `package messages

var English = map[string]string{
	"status.completed":   "completed",
	"status.interrupted": "interrupted",
}
`;

const MINIMAL_MESSAGES_FR_GO = `package messages

var French = map[string]string{
	"status.completed":   "réussie",
	"status.interrupted": "interrompue",
}
`;

const MINIMAL_KEYS_GO = `package tui

import bkey "github.com/charmbracelet/bubbles/key"

var keys = struct {
	Up   bkey.Binding
	Down bkey.Binding
	Run  bkey.Binding
	Quit bkey.Binding
}{
	Up:   bkey.NewBinding(bkey.WithKeys("up")),
	Down: bkey.NewBinding(bkey.WithKeys("down")),
	Run:  bkey.NewBinding(bkey.WithKeys("r", "R")),
	Quit: bkey.NewBinding(bkey.WithKeys("q", "Q")),
}
`;

const MINIMAL_AGENT_GO = `package agent

func Build(promptFile, slug string) []string {
	return []string{"AUTOMATION_PROMPT_FILE=" + promptFile, "AUTOMATION_SLUG=" + slug}
}

func PrepareEnv(env []string) []string {
	_, _ = envValue(env, "HOME")
	_, _ = envValue(env, "PATH")
	return []string{"PATH=/usr/bin:/bin"}
}
`;

const MATCHING_CLI_MD = `# CLI

| Command | Description |
|---|---|
| \`list\` | List automations |
| \`run <slug>\` | Run now |
| \`runs <slug>\` | History |
| \`help\` | Usage |

Exit codes: \`0\`, \`1\`, \`2\`, \`130\`.
`;

const MATCHING_TOML_MD = `# TOML fields

| Key | Description |
|---|---|
| \`name\` | Display name |
| \`timeout_minutes\` | Timeout |
`;

const MATCHING_KEYS_MD = `# Keybindings

| Key | Action |
|---|---|
| \`ctrl+c\` | Quit |
| \`↑\` / \`↓\` | Move |
| \`r\` | Run now |
| \`q\` | Quit |
`;

const MATCHING_STATUSES_MD = `# Statuses

| Code | Glyph | English | French |
|---|---|---|---|
| \`completed\` | \`✓\` | completed | \`réussie\` |
| \`interrupted\` | \`⚠\` | interrupted | \`interrompue\` |
| never run | \`∅\` | never ran | — |
| unknown | \`?\` | raw status code | raw status code |

Triggers: \`schedule\`, \`manual\`.
`;

const MATCHING_FR_STATUSES_MD = `# Statuts

| Code | Glyphe | Français | Anglais |
|---|---|---|---|
| \`completed\` | \`✓\` | \`réussie\` | completed |
| \`interrupted\` | \`⚠\` | \`interrompue\` | interrupted |
`;

const MATCHING_ENV_MD = `# Environment

- \`AUTOMATIONS_CONFIG_DIR\`
- \`AUTOMATIONS_STATE_DIR\`
- \`AUTOMATION_LANG\`
- \`LANG\`
- \`LC_ALL\`
- \`LC_MESSAGES\`
- \`NO_COLOR\`
- \`HOME\`
- \`PATH\`
- \`AUTOMATION_PROMPT_FILE\`
- \`AUTOMATION_SLUG\`
`;

const MATCHING_FILES_MD = `# Files

- \`tick.state\` (\`last_tick_at\`)
- \`launchd.log\`
- \`AutomationNotifier.app\`
- \`open-automation.command\`
- \`state.json\` (\`next_at\`)
- \`meta.json\` (\`slug\`)
- \`prompt.txt\`
- \`report.md\`
- \`journal.log\`
- \`output.json\`
- \`rapport.md\`
- \`sortie.json\`
- \`io.github.joyearnaud.automations.plist\`
`;

function baseFixture(overrides = {}) {
  return {
    'internal/cli/cli.go': MINIMAL_CLI_GO,
    'internal/cli/list.go': MINIMAL_LIST_GO,
    'internal/cli/terminal.go': MINIMAL_TERMINAL_GO,
    'internal/cli/lang.go': MINIMAL_LANG_GO,
    'internal/registry/registry.go': MINIMAL_REGISTRY_GO,
    'internal/state/state.go': MINIMAL_STATE_GO,
    'internal/tui/keys.go': MINIMAL_KEYS_GO,
    'internal/agent/agent.go': MINIMAL_AGENT_GO,
    'internal/i18n/messages/en.go': MINIMAL_MESSAGES_EN_GO,
    'internal/i18n/messages/fr.go': MINIMAL_MESSAGES_FR_GO,
    'docs/src/content/docs/reference/cli.md': MATCHING_CLI_MD,
    'docs/src/content/docs/reference/toml-fields.md': MATCHING_TOML_MD,
    'docs/src/content/docs/reference/keybindings.md': MATCHING_KEYS_MD,
    'docs/src/content/docs/reference/statuses.md': MATCHING_STATUSES_MD,
    'docs/src/content/docs/fr/reference/statuses.md': MATCHING_FR_STATUSES_MD,
    'docs/src/content/docs/reference/environment.md': MATCHING_ENV_MD,
    'docs/src/content/docs/reference/files.md': MATCHING_FILES_MD,
    ...overrides,
  };
}

test('readMessageMap returns the message table of a language file', () => {
  const en = readMessageMap('en');
  assert.equal(en['status.completed'], 'completed');
  const fr = readMessageMap('fr');
  assert.equal(fr['status.completed'], 'réussie');
});

test('readMessageMap returns null for a language without a message file', () => {
  assert.equal(readMessageMap('xx'), null);
});

test('readMessageMap names the file and the key on a Go escape JSON cannot decode', () => {
  const enGo = [
    'package messages',
    '',
    'var English = map[string]string{',
    '\t"status.bad": "caf\\q",',
    '}',
    '',
  ].join('\n');
  withTempRepo({ 'internal/i18n/messages/en.go': enGo }, (dir) => {
    assert.throws(() => readMessageMap('en', dir), (err) => {
      assert.match(err.message, /internal\/i18n\/messages\/en\.go/);
      assert.match(err.message, /status\.bad/);
      return true;
    });
  });
});

test('passes when every extracted Go symbol is documented in its reference page', () => {
  withTempRepo(baseFixture(), (dir) => {
    const result = verifyReference(dir);
    assert.deepEqual(result.errors, []);
    assert.ok(result.checked > 0, `expected checked > 0, got ${result.checked}`);
  });
});

test('fails when a reference page omits a subcommand, TOML key, status, keybinding, or env var', () => {
  const driftedFiles = {
    // Drop `runs` subcommand and `130` exit code from cli.md
    'docs/src/content/docs/reference/cli.md': MATCHING_CLI_MD
      .replace('| `runs <slug>` | History |\n', '')
      .replace(', `130`', ''),
    // Drop `timeout_minutes` from toml-fields.md
    'docs/src/content/docs/reference/toml-fields.md': MATCHING_TOML_MD.replace(
      '| `timeout_minutes` | Timeout |\n',
      ''
    ),
    // Drop the `interrupted` status row (English and French labels), the `∅`
    // glyph, and the `?` glyph from statuses.md. Keep bare prose `?` to
    // ensure bare prose does not satisfy a glyph check.
    'docs/src/content/docs/reference/statuses.md': MATCHING_STATUSES_MD
      .replace('| `interrupted` | `⚠` | interrupted | `interrompue` |\n', '')
      .replace('| never run | `∅` | never ran | — |\n', '')
      .replace('| unknown | `?` | raw status code | raw status code |\n', 'What happens on unknown status?\n'),
    // Drop backticked `r` and `↑` tokens while keeping bare prose words `r` and `up`
    'docs/src/content/docs/reference/keybindings.md': MATCHING_KEYS_MD
      .replace('| `↑` / `↓` | Move |\n', '| up / `↓` | Move |\n')
      .replace('| `r` | Run now |\n', '| press r to run a report right now | Run now |\n'),
    // Drop `AUTOMATION_PROMPT_FILE` and `LC_ALL` from environment.md
    'docs/src/content/docs/reference/environment.md': MATCHING_ENV_MD
      .replace('- `AUTOMATION_PROMPT_FILE`\n', '')
      .replace('- `LC_ALL`\n', ''),
    // Drop `report.md`, `sortie.json` and `last_tick_at` from files.md
    'docs/src/content/docs/reference/files.md': MATCHING_FILES_MD
      .replace('- `report.md`\n', '')
      .replace('- `sortie.json`\n', '')
      .replace(' (`last_tick_at`)', ''),
  };

  withTempRepo(baseFixture(driftedFiles), (dir) => {
    const { errors } = verifyReference(dir);

    const expected = [
      ['runs', 'reference/cli.md'],
      ['130', 'reference/cli.md'],
      ['timeout_minutes', 'reference/toml-fields.md'],
      ['interrupted', 'reference/statuses.md'],
      ['⚠', 'reference/statuses.md'],
      ['interrompue', 'reference/statuses.md'],
      ['∅', 'reference/statuses.md'],
      ['?', 'reference/statuses.md'],
      ['↑', 'reference/keybindings.md'],
      ['r', 'reference/keybindings.md'],
      ['AUTOMATION_PROMPT_FILE', 'reference/environment.md'],
      ['LC_ALL', 'reference/environment.md'],
      ['report.md', 'reference/files.md'],
      ['sortie.json', 'reference/files.md'],
      ['last_tick_at', 'reference/files.md'],
    ];

    for (const [symbol, targetFile] of expected) {
      assert.ok(
        errors.some((e) => e.includes(symbol) && e.includes(targetFile)),
        `expected error naming "${symbol}" and "${targetFile}", got:\n${errors.join('\n')}`
      );
    }
  });
});

test('fails clearly when reference pages are missing', () => {
  withTempRepo(
    baseFixture({
      'docs/src/content/docs/reference/cli.md': null,
      'docs/src/content/docs/reference/toml-fields.md': null,
      'docs/src/content/docs/reference/keybindings.md': null,
      'docs/src/content/docs/reference/statuses.md': null,
      'docs/src/content/docs/reference/environment.md': null,
      'docs/src/content/docs/reference/files.md': null,
    }),
    (dir) => {
      const { errors } = verifyReference(dir);
      assert.equal(errors.length, 6);
      for (const page of [
        'reference/cli.md',
        'reference/toml-fields.md',
        'reference/keybindings.md',
        'reference/statuses.md',
        'reference/environment.md',
        'reference/files.md',
      ]) {
        assert.ok(
          errors.some((e) => e.includes(page)),
          `expected missing-page error for ${page}, got:\n${errors.join('\n')}`
        );
      }
    }
  );
});

test('verifyReference reads the status labels from the message maps, not state.go', () => {
  const { errors } = verifyReference(REPO_ROOT);
  assert.ok(
    !errors.some((e) => e.includes('StatusLabel')),
    `expected no StatusLabel error, got:\n${errors.join('\n')}`
  );
});

test('a missing French status label on the real page is reported once', () => {
  const statusesMd = fs.readFileSync(
    path.join(REPO_ROOT, 'docs/src/content/docs/reference/statuses.md'),
    'utf8'
  );
  withRepoCopy(
    { 'docs/src/content/docs/reference/statuses.md': statusesMd.replace('`échec`', '') },
    (dir) => {
      const { errors } = verifyReference(dir);
      assert.deepEqual(errors, ['reference/statuses.md: missing French label "échec"']);
    }
  );
});

test('a missing French status label on the French page is reported', () => {
  const frStatusesMd = fs.readFileSync(
    path.join(REPO_ROOT, 'docs/src/content/docs/fr/reference/statuses.md'),
    'utf8'
  );
  withRepoCopy(
    { 'docs/src/content/docs/fr/reference/statuses.md': frStatusesMd.replace('`échec`', '') },
    (dir) => {
      const { errors } = verifyReference(dir);
      assert.deepEqual(errors, ['fr/reference/statuses.md: missing French label "échec"']);
    }
  );
});
