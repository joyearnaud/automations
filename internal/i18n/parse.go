package i18n

import "strings"

// Parse extracts the primary subtag of a language tag or locale name
// ("fr_FR.UTF-8") and reports whether it is a supported language. It trims
// spaces, cuts at the first "." (encoding suffix), replaces "-" with "_",
// keeps what precedes the first "_", lowercases, then matches "fr" or "en".
// Anything else — including "", "C", "POSIX" and "fre" — is not supported.
func Parse(s string) (Language, bool) {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s = s[:i]
	}
	s = strings.ReplaceAll(s, "-", "_")
	if i := strings.IndexByte(s, '_'); i >= 0 {
		s = s[:i]
	}
	switch Language(strings.ToLower(s)) {
	case French:
		return French, true
	case English:
		return English, true
	}
	return "", false
}
