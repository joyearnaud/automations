package messages_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/i18n/messages"
)

func TestEveryKeyInBothLanguages(t *testing.T) {
	for k, v := range messages.English {
		if v == "" {
			t.Errorf("en: %q is empty", k)
		}
		if _, ok := messages.French[k]; !ok {
			t.Errorf("fr misses %q", k)
		}
	}
	for k, v := range messages.French {
		if v == "" {
			t.Errorf("fr: %q is empty", k)
		}
		if _, ok := messages.English[k]; !ok {
			t.Errorf("en misses %q (fr only)", k)
		}
	}
}

var verbRe = regexp.MustCompile(`%(?:%|[-+#0 ]*\d*(?:\.\d+)?[a-zA-Z])`)

func TestEveryPercentIsAVerb(t *testing.T) {
	for _, m := range []map[string]string{messages.English, messages.French} {
		for k, v := range m {
			if rest := verbRe.ReplaceAllString(v, ""); strings.Contains(rest, "%") {
				t.Errorf("%q holds a %% that is not a fmt verb: %q", k, v)
			}
		}
	}
	// Both languages of a key take the same arguments, in the same order.
	for k, en := range messages.English {
		enVerbs, frVerbs := verbRe.FindAllString(en, -1), verbRe.FindAllString(messages.French[k], -1)
		if len(enVerbs) != len(frVerbs) {
			t.Errorf("%q: en has %d verbs, fr %d", k, len(enVerbs), len(frVerbs))
			continue
		}
		for i := range enVerbs {
			if !sameVerbShape(enVerbs[i], frVerbs[i]) {
				t.Errorf("%q: verb %d is %q in en, %q in fr", k, i+1, enVerbs[i], frVerbs[i])
			}
		}
	}
}

// sameVerbShape reports whether two fmt verbs differ at most by their type
// letter: a translation may choose another verb for the same argument, never
// another order or another flag, width or precision.
func sameVerbShape(a, b string) bool {
	return a == "%%" && b == "%%" || a != "%%" && b != "%%" && a[:len(a)-1] == b[:len(b)-1]
}

// TestSupportedLanguagesHaveAFile makes a third language one file: every
// language of Supported other than en and fr has its messages/<code>.go
// with the same keys as en, and is registered in tables.
func TestSupportedLanguagesHaveAFile(t *testing.T) {
	for _, lang := range i18n.Supported {
		if lang == i18n.English || lang == i18n.French {
			continue
		}
		keys := parseMessageFile(t, string(lang)+".go") // go/parser: the file's single var map literal
		for k := range messages.English {
			if _, ok := keys[k]; !ok {
				t.Errorf("messages/%s.go misses %q", lang, k)
			}
		}
		if _, ok := messages.Lookup(string(lang)); !ok {
			t.Errorf("language %q is not registered in tables", lang)
		}
	}
}

// TestTCallSitesUseExistingKeys: every i18n.T / i18n.Count call of the
// non-test files under internal/ and cmd/ (messages/ excluded) names a key
// of en — the qualifier resolved by import path, aliased or not, and the
// bare calls of the i18n package itself included. A literal key must
// exist; a concatenated prefix ("status."+code) must match at least one
// key; a forwarded key — a plain identifier, the shape of the language-
// carrying helpers' T methods, or one decorated with a dotted literal
// suffix, the shape of Count's plural machinery — is trusted, not checked
// at its callers.
func TestTCallSitesUseExistingKeys(t *testing.T) {
	literals, prefixes := walkCallSites(t, "../../../internal", "../../../cmd")
	for _, k := range literals {
		if _, ok := messages.English[k]; !ok {
			t.Errorf("call site key %q is not in en", k)
		}
	}
	for _, p := range prefixes {
		found := false
		for k := range messages.English {
			found = found || strings.HasPrefix(k, p)
		}
		if !found {
			t.Errorf("no en key under prefix %q", p)
		}
	}
}

// frenchWords is the French word list of the French-literal scan: the 150
// most common French words, started by the plan's list and pruned against
// the final tree, every pruning documented here. The prunes:
//
//   - plus, on, chose, main, moment, encore, car, fin, son, tour, cent —
//     English words a French list shares (the brief's known collisions);
//   - en — the language code is a literal of internal/i18n and
//     cmd/tui-snapshot;
//   - mon — the weekday abbreviation is a literal of internal/schedule
//     and the tui form;
//   - an — the English article of the usage text ("runs an automation");
//   - journal — the English word of the catalogue key tui.report.journal.
//
// The brief's "nas" is not a French word and was never listed. bien, mal,
// ma and sur stay: they are French alone and name no literal of the tree.
// The accent half of FrenchLiteral is the main net; this list catches the
// unaccented French a leak could carry.
var frenchWords = []string{
	"le", "la", "les", "de", "du", "des", "une", "est", "et", "à", "pour",
	"dans", "avec", "sur", "par", "que", "qui", "pas", "ou", "où", "ce",
	"ces", "aux", "cette", "au", "un", "être", "avoir", "il", "je", "ne",
	"se", "vous", "sa", "ses", "mais", "nous", "ils", "elle", "elles",
	"tout", "aller", "voir", "même", "sans", "tu", "leur", "homme", "si",
	"deux", "savoir", "trouver", "dire", "demander", "temps", "jour",
	"enfant", "femme", "monde", "prendre", "donner", "falloir", "parler",
	"mettre", "passer", "vouloir", "comprendre", "croire", "arriver",
	"devenir", "rester", "tenir", "entendre", "sortir", "venir", "penser",
	"grand", "petit", "roi", "ville", "peu", "très", "trop", "aussi",
	"autre", "partie", "lieu", "heure", "demi", "hors", "dès", "lors",
	"donc", "alors", "ainsi", "tant", "jamais", "toujours", "souvent",
	"partir", "répondre", "commencer", "laisser", "bon", "bonjour", "soir",
	"matin", "nuit", "semaine", "mois", "année", "hier", "demain", "ici",
	"là", "bien", "mal", "ma", "cours", "moi", "toi", "lui", "eux",
	"celui", "celle", "quel", "quelle", "quand", "pourquoi", "personne",
	"beaucoup", "rien", "prompt", "rapport", "sortie",
}

// accents are the letters French writes and English never does; the class
// carries their capitals too ("Éditeur" opens with one).
const accents = "éèêàçôûîïùâÉÈÊÀÇÔÛÎÏÙÂ"

// FrenchLiteral matches one word of a string literal: either a whole word
// of the French list — the first letter alone case-insensitive, the only
// place French capitalises — or any word carrying a French accent. The
// scan cuts the literal into its words first, so the bounding also cuts
// struct-tag text, file suffixes and fmt verbs away from the words.
var FrenchLiteral = regexp.MustCompile(`^(?:` + wordAlternation(frenchWords) + `|\p{L}*[` + accents + `]\p{L}*)$`)

// wordAlternation builds the alternation of words: each word with its
// first letter in a one-letter case class.
func wordAlternation(words []string) string {
	var b strings.Builder
	for i, w := range words {
		if i > 0 {
			b.WriteByte('|')
		}
		r, size := utf8.DecodeRuneInString(w)
		b.WriteString(`[` + string(unicode.ToUpper(r)) + string(unicode.ToLower(r)) + `]`)
		b.WriteString(regexp.QuoteMeta(w[size:]))
	}
	return b.String()
}

// TestNoFrenchLiteralOutsideMessages: French lives in the catalogue
// (messages/fr.go), in the one French test per package and in the demo's
// user data — nowhere else. Every string literal (interpreted and raw) of
// the non-test .go files under internal/ and cmd/ — messages/, demo.go
// and every testdata/ excluded — is cut into its words; a word
// FrenchLiteral matches that messages.Allowed does not cover reports the
// literal with its file:line.
func TestNoFrenchLiteralOutsideMessages(t *testing.T) {
	fset := token.NewFileSet()
	files := goFiles(t, func(path string) bool {
		s := filepath.ToSlash(path)
		return strings.HasSuffix(s, "/internal/i18n/messages") || strings.HasSuffix(s, "/testdata")
	}, func(path string) bool {
		return filepath.ToSlash(path) == "../../../internal/tui/demo.go"
	}, "../../../internal", "../../../cmd")
	for _, path := range files {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Errorf("%s: string %s does not unquote: %v", fset.Position(lit.Pos()), lit.Value, err)
				return true
			}
			for _, w := range strings.FieldsFunc(value, func(r rune) bool { return !unicode.IsLetter(r) }) {
				if FrenchLiteral.MatchString(w) && !excused(value, w) {
					t.Errorf("%s: %q carries the French word %q", fset.Position(lit.Pos()), value, w)
				}
			}
			return true
		})
	}
}

// excused reports whether the Allowed list covers the word w of the
// literal value: an entry may name the whole literal (the legacy artifact
// names) or the word itself (the tool's English words that share their
// literal with French ones, like toml:"prompt" and prompt.txt).
func excused(value, word string) bool {
	for _, a := range messages.Allowed {
		if a == value || a == word {
			return true
		}
	}
	return false
}

// goFiles lists the .go files under roots, excluding _test.go files, the
// directories dirSkip reports and the files fileSkip reports.
func goFiles(t *testing.T, dirSkip, fileSkip func(path string) bool, roots ...string) []string {
	t.Helper()
	var files []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if dirSkip(path) {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") && !fileSkip(path) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	return files
}

// parseMessageFile parses messages/<name> from the test's working
// directory (the package directory) and returns the keys of the
// var <Name> = map[string]string{…} literals it declares.
func parseMessageFile(t *testing.T, name string) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	keys := map[string]bool{}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Values) != 1 {
				continue
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if k, ok := stringLit(kv.Key); ok {
					keys[k] = true
				}
			}
		}
	}
	return keys
}

// walkCallSites walks the non-test .go files under roots (messages/ itself
// excluded) and records the key argument of every i18n.T call — the
// qualifier resolved by import path, so an aliased import counts too, and
// the bare T/Count calls of the i18n package itself as well. A string
// literal key goes to literals, a concatenation whose constant left part
// ends in "." to prefixes; an i18n.Count call records its "<key>.one" and
// "<key>.other" keys the same way. A plain identifier key is trusted, not
// checked: the walk does not follow it to its callers. A key expression
// the walk can neither check nor recognise as forwarded is reported with
// its file:line instead of being dropped silently.
func walkCallSites(t *testing.T, roots ...string) (literals, prefixes []string) {
	t.Helper()
	files := goFiles(t, func(path string) bool {
		return strings.HasSuffix(filepath.ToSlash(path), "/internal/i18n/messages")
	}, func(string) bool { return false }, roots...)
	fset := token.NewFileSet()
	for _, path := range files {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		qualifiers := i18nQualifiers(f)
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := call.Fun.(type) {
			case *ast.SelectorExpr:
				x, ok := fun.X.(*ast.Ident)
				if !ok || !qualifiers[x.Name] {
					return true
				}
				recordCall(t, fset, fun.Sel.Name, call, &literals, &prefixes)
			case *ast.Ident:
				if f.Name.Name != "i18n" {
					return true // a bare call of another package's helper
				}
				recordCall(t, fset, fun.Name, call, &literals, &prefixes)
			}
			return true
		})
	}
	return literals, prefixes
}

// recordCall records the key argument of one i18n.T or i18n.Count call
// site: a string literal key (with the plural suffix of Count) goes to
// literals; a concatenation whose constant left part ends in "." goes to
// prefixes, the prefix its dynamic keys live under. Any other key
// expression is reported: the walk cannot check what it cannot read.
func recordCall(t *testing.T, fset *token.FileSet, name string, call *ast.CallExpr, literals, prefixes *[]string) {
	switch name {
	case "T":
		if len(call.Args) >= 2 {
			addKey(t, fset, call.Args[1], "", literals, prefixes)
		}
	case "Count":
		if len(call.Args) >= 3 {
			addKey(t, fset, call.Args[2], ".one", literals, prefixes)
			addKey(t, fset, call.Args[2], ".other", literals, prefixes)
		}
	}
}

// i18nQualifiers returns the identifiers the file binds to the i18n
// import: the import's alias when it has one, the package's name
// otherwise.
func i18nQualifiers(f *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || path != "github.com/joyearnaud/automations/internal/i18n" {
			continue
		}
		name := path[strings.LastIndexByte(path, '/')+1:]
		if spec.Name != nil {
			name = spec.Name.Name
		}
		names[name] = true
	}
	return names
}

// addKey records the key argument of an i18n.T or i18n.Count call site:
// a string literal key (with the plural suffix of Count) goes to
// literals; a concatenation whose constant left part ends in "." goes to
// prefixes, the prefix its dynamic keys live under; a forwarded key — a
// plain identifier, as the language-carrying helpers' T methods pass
// theirs, or an identifier decorated with a dotted literal suffix, as
// Count builds its plural keys — is trusted, not checked: the walk skips
// it without checking the literals it names. Anything else is reported
// with its file:line: the walk never drops what it cannot read.
func addKey(t *testing.T, fset *token.FileSet, e ast.Expr, suffix string, literals, prefixes *[]string) {
	if s, ok := stringLit(e); ok {
		*literals = append(*literals, s+suffix)
		return
	}
	if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.ADD {
		if p, ok := constPrefix(b); ok && strings.HasSuffix(p, ".") {
			*prefixes = append(*prefixes, p)
			return
		}
		if _, ok := b.X.(*ast.Ident); ok {
			if r, ok := stringLit(b.Y); ok && strings.HasPrefix(r, ".") {
				return // key+".one": a forwarded key, Count's plural machinery
			}
		}
	}
	if _, ok := e.(*ast.Ident); ok {
		return // a plain identifier key: trusted, not checked
	}
	t.Errorf("%s: i18n key %s is neither a string literal nor a dotted-literal-prefixed concatenation", fset.Position(e.Pos()), nodeText(e))
}

// nodeText names the kind of an expression the walk cannot read.
func nodeText(e ast.Expr) string {
	if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.ADD {
		return "concatenation"
	}
	return "expression"
}

// constPrefix returns the constant left part of a concatenation: the
// leading string literal of its + chain.
func constPrefix(e ast.Expr) (string, bool) {
	switch v := e.(type) {
	case *ast.BasicLit:
		return stringLit(v)
	case *ast.BinaryExpr:
		if v.Op == token.ADD {
			return constPrefix(v.X)
		}
	}
	return "", false
}

// stringLit returns the value of a string-literal expression.
func stringLit(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return s, true
}
