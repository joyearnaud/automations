// Package messages holds the message catalogue: one map per language,
// keyed by "<area>.<thing>[.<detail>]", with plural messages as the two
// keys "<key>.one" and "<key>.other" chosen with i18n.Count. The package
// knows languages by their string code and imports nothing from i18n.
package messages

// tables registers each language's table under its code; a language with
// no entry has no messages and renders English.
var tables = map[string]map[string]string{
	"en": English,
	"fr": French,
}

// Lookup returns the message table of a language code and reports whether
// one is registered.
func Lookup(code string) (map[string]string, bool) {
	table, ok := tables[code]
	return table, ok
}
