// Package i18n holds the languages automation speaks and the formatters
// that depend on one.
package i18n

import "sync"

// Language is a supported language of the binary: "en" or "fr".
type Language string

const (
	// English is the zero value and the fallback of every language lookup.
	English Language = "en"
	// French is the second supported language.
	French Language = "fr"
)

// Supported lists the languages automation speaks, in the order the site
// switcher and the fallback chain use.
var Supported = []Language{English, French}

var (
	defaultMu sync.RWMutex
	// defaultLang is the process-wide language; "" means English.
	defaultLang Language
)

// Default returns the process-wide language, English while never set or
// after SetDefault("").
func Default() Language {
	defaultMu.RLock()
	defer defaultMu.RUnlock()
	return orEnglish(defaultLang)
}

// SetDefault sets the process-wide language; it is safe for concurrent use.
func SetDefault(lang Language) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	defaultLang = lang
}

// orEnglish maps the zero language to English: an unset language always
// means English.
func orEnglish(lang Language) Language {
	if lang == "" {
		return English
	}
	return lang
}
