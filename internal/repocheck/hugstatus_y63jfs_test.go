package repocheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// y63jfs check 1: hug's bottom line is only usage. The extension (its own
// module, built by pig, so no test can run inside it) sets the terminal title
// with the name and no status named "hug": such a status sat on the same line
// as the usage and said the name twice. The one status that remains is the
// usage line's.
func TestNoHugStatusCarriesTheName(t *testing.T) {
	root := repoRoot(t)
	files, _ := filepath.Glob(filepath.Join(root, "pig", "hug", "*.go"))
	if len(files) == 0 {
		t.Fatal("no pig/hug/*.go found")
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "SetStatus" || len(call.Args) == 0 {
				return true
			}
			if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Value == `"hug"` {
				t.Errorf("%s: SetStatus(\"hug\", ...) puts the name on hug's bottom line\nfix: show the name in the title (SetTitle) and on the upper line only", fset.Position(call.Pos()))
			}
			return true
		})
	}
}
