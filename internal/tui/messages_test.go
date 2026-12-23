package tui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/i18n/messages"
)

// TestMessageCallsNameCatalogueKeys: every message lookup of the package's
// non-test files — m.T, f.T, i18n.T and i18n.Count — names a key of the
// English catalogue. The catalogue's own test walks the i18n.T calls only:
// a key misspelt at the model's or the form's T renders as the key itself,
// and only a test asserting that string would see it.
func TestMessageCallsNameCatalogueKeys(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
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
			x, _ := sel.X.(*ast.Ident)
			fromI18n := x != nil && x.Name == "i18n"
			switch {
			case sel.Sel.Name == "T" && fromI18n && len(call.Args) >= 2:
				checkMessageKey(t, path, call.Args[1], "")
			case sel.Sel.Name == "T" && !fromI18n && len(call.Args) >= 1:
				checkMessageKey(t, path, call.Args[0], "")
			case sel.Sel.Name == "Count" && fromI18n && len(call.Args) >= 3:
				checkMessageKey(t, path, call.Args[2], ".one")
				checkMessageKey(t, path, call.Args[2], ".other")
			}
			return true
		})
	}
}

// checkMessageKey fails when the key argument of a lookup names no key of
// the English catalogue: a string literal must be a key (with suffix, that
// of the plural form a Count call asks for); a concatenation must have a
// constant prefix ending in "." that at least one key extends.
func checkMessageKey(t *testing.T, path string, e ast.Expr, suffix string) {
	t.Helper()
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return
		}
		key, err := strconv.Unquote(v.Value)
		if err != nil {
			t.Errorf("%s: key %s does not unquote: %v", path, v.Value, err)
			return
		}
		if _, ok := messages.English[key+suffix]; !ok {
			t.Errorf("%s: message key %q is not in the catalogue", path, key+suffix)
		}
	case *ast.BinaryExpr:
		if v.Op != token.ADD {
			return
		}
		lit, ok := v.X.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return
		}
		prefix, err := strconv.Unquote(lit.Value)
		if err != nil || !strings.HasSuffix(prefix, ".") {
			t.Errorf("%s: a concatenated key must start with a constant prefix ending in a dot: %s", path, lit.Value)
			return
		}
		for k := range messages.English {
			if strings.HasPrefix(k, prefix) && strings.HasSuffix(k, suffix) {
				return
			}
		}
		t.Errorf("%s: no catalogue key extends %q with %q", path, prefix, suffix)
	}
}
