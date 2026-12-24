// Package archtest enforces the Clean Architecture dependency rule:
// imports may only point inwards (delivery/infrastructure -> usecase -> domain).
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

const mod = "github.com/employee-portal/employee-service/internal/"

// forbidden internal import prefixes per layer.
var rules = map[string][]string{
	"domain":         {mod + "usecase", mod + "delivery", mod + "infrastructure"},
	"usecase":        {mod + "delivery", mod + "infrastructure"},
	"delivery":       {mod + "infrastructure"},
	"infrastructure": {mod + "delivery"},
}

// layers that must stay free of third-party libraries (frameworks, drivers, crypto).
var pure = map[string]bool{"domain": true, "usecase": true}

// isThirdParty: first path segment contains a dot and it is not this module.
func isThirdParty(p string) bool {
	first, _, _ := strings.Cut(p, "/")
	return strings.Contains(first, ".") && !strings.HasPrefix(p, mod)
}

func TestDependencyRule(t *testing.T) {
	for layer, forbidden := range rules {
		root := filepath.Join("..", layer)
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, perr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if perr != nil {
				t.Errorf("parse %s: %v", path, perr)
				return nil
			}
			for _, imp := range f.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				if pure[layer] && isThirdParty(p) {
					t.Errorf("%s (layer %q) must not import third-party package %s", path, layer, p)
				}
				for _, bad := range forbidden {
					if strings.HasPrefix(p, bad) {
						t.Errorf("%s (layer %q) must not import %s", path, layer, p)
					}
				}
			}
			return nil
		})
	}
}
