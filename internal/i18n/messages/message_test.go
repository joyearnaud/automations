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
	// Both languages of a key take the same arguments.
	for k, en := range messages.English {
		if n, m := len(verbRe.FindAllString(en, -1)), len(verbRe.FindAllString(messages.French[k], -1)); n != m {
			t.Errorf("%q: en has %d verbs, fr %d", k, n, m)
		}
	}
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
// of en. A literal key must exist; a concatenated prefix ("status."+code)
// must match at least one key.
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
// excluded) and records the key argument of every i18n.T call — a string
// literal to literals, a concatenation whose constant left part ends in
// "." to prefixes; an i18n.Count call records its "<key>.one" and
// "<key>.other" keys the same way.
func walkCallSites(t *testing.T, roots ...string) (literals, prefixes []string) {
	t.Helper()
	var files []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if strings.HasSuffix(filepath.ToSlash(path), "internal/i18n/messages") {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	for _, path := range files {
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "i18n" {
				return true
			}
			switch sel.Sel.Name {
			case "T":
				if len(call.Args) >= 2 {
					addKey(call.Args[1], "", &literals, &prefixes)
				}
			case "Count":
				if len(call.Args) >= 3 {
					addKey(call.Args[2], ".one", &literals, &prefixes)
					addKey(call.Args[2], ".other", &literals, &prefixes)
				}
			}
			return true
		})
	}
	return literals, prefixes
}

// addKey records the key argument of an i18n.T or i18n.Count call site:
// a string literal key (with the plural suffix of Count) goes to
// literals; a concatenation whose constant left part ends in "." goes to
// prefixes, the prefix its dynamic keys live under.
func addKey(e ast.Expr, suffix string, literals, prefixes *[]string) {
	if s, ok := stringLit(e); ok {
		*literals = append(*literals, s+suffix)
		return
	}
	if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.ADD {
		if p, ok := constPrefix(b); ok && strings.HasSuffix(p, ".") {
			*prefixes = append(*prefixes, p)
		}
	}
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
