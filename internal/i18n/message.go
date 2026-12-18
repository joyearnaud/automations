package i18n

import (
	"fmt"

	"github.com/joyearnaud/automations/internal/i18n/messages"
)

// orEnglish maps the zero language and any language without a message
// table to English: an unset or unsupported language always renders
// English, never a blank.
func orEnglish(lang Language) Language {
	if _, ok := messages.Lookup(string(lang)); !ok {
		return English
	}
	return lang
}

// T returns the message of key in lang, formatted with args when there are
// any: the zero language and any language without a message table render
// English; a key the language's table misses renders the key itself.
func T(lang Language, key string, args ...any) string {
	table, _ := messages.Lookup(string(orEnglish(lang)))
	msg, ok := table[key]
	if !ok {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

// Count returns the plural message of key in lang for the count n: the
// "<key>.one" message when n is 1, "<key>.other" otherwise, formatted
// with n as the only argument.
func Count(lang Language, n int, key string) string {
	if n == 1 {
		return T(lang, key+".one", n)
	}
	return T(lang, key+".other", n)
}
