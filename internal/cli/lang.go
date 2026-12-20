package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/BurntSushi/toml"
	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

// current is the language of every message the process prints, resolved
// once by Run before the dispatch. Nothing about the language is logged or
// printed: the user sees it only in the language of the messages.
var current i18n.Language

// lang resolves the language of the process: preferences.toml in the
// registry directory, then AUTOMATION_LANG, then the locale environment,
// then the AppleLanguages user default, English last. Every step falls
// through on a missing, unsupported or broken source, so a bad value never
// keeps the tool from starting.
func lang() i18n.Language {
	if dir, err := registry.DefaultDir(); err == nil {
		if l, ok := preference(dir); ok {
			return l
		}
	}
	if l, ok := i18n.Parse(os.Getenv("AUTOMATION_LANG")); ok {
		return l
	}
	// The order of the locale variables is this tool's, not POSIX's:
	// LC_ALL would come first there.
	for _, name := range []string{"LANG", "LC_ALL", "LC_MESSAGES"} {
		if l, ok := i18n.Parse(os.Getenv(name)); ok {
			return l
		}
	}
	for _, tag := range systemLanguages() {
		if l, ok := i18n.Parse(tag); ok {
			return l
		}
	}
	return i18n.English
}

// preference reads lang from the preferences.toml of the registry directory
// dir. A missing file, a missing key, an unparsable file or an unknown
// value reports false, never an error: the file is optional. An empty file
// is a valid TOML document with no key.
func preference(dir string) (i18n.Language, bool) {
	data, err := os.ReadFile(filepath.Join(dir, "preferences.toml"))
	if err != nil {
		return "", false
	}
	var p struct {
		Lang string `toml:"lang"`
	}
	if _, err := toml.Decode(string(data), &p); err != nil {
		return "", false
	}
	return i18n.Parse(p.Lang)
}

// systemLanguages returns the user's system languages. Tests replace it —
// TestMain stubs it for the whole test binary — so no test ever runs the
// host's defaults command.
var systemLanguages = defaultsLanguages

// defaultsLanguages reads the AppleLanguages user default, the ordered
// list the user picked in System Settings; a failure of the command
// returns nil.
func defaultsLanguages() []string {
	out, err := exec.Command("defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return nil
	}
	return parseAppleLanguages(string(out))
}

// appleLanguagesItem matches one language tag of a defaults read listing,
// whichever of the two shapes the command prints: a double-quoted string
// or a bare word of letters, digits, underscores and hyphens starting
// with a letter — some machines print the tags unquoted.
var appleLanguagesItem = regexp.MustCompile(`"([^"]*)"|[A-Za-z][A-Za-z0-9_-]*`)

// parseAppleLanguages keeps every language tag of out, in order — the
// quoted strings and the bare words alike — ignoring the punctuation,
// the whitespace and the brackets around them. i18n.Parse filters the
// unsupported tokens downstream.
func parseAppleLanguages(out string) []string {
	var items []string
	for _, m := range appleLanguagesItem.FindAllStringSubmatch(out, -1) {
		if m[0][0] == '"' {
			items = append(items, m[1])
		} else {
			items = append(items, m[0])
		}
	}
	return items
}
