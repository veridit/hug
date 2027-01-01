package task

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ss51aj guard: a stamp on the board is a string in one of two forms (the
// old zoneless minute, the new one with a Z), so < > <= >= on two of them
// compares text, not moments. Stamps are compared with StampCmp or
// StampBefore. This reads the sources of huginn/internal and fails on an
// ordering operator with a stamp on either side: a selector named like a
// stamp field, or a variable named like one. TakenAt and WaitSince are
// normalised when read (NormStamp), so their text order is their time order
// and they are allowed; so is a line that says "// stamps: text order" for a
// comparison that is text on purpose.
var stampNames = map[string]bool{
	"At": true, "ApprovedAt": true, "Since": true, "reqAt": true, "askedAt": true,
	"Created": true, "Updated": true, "DoingSince": true, "ReviewSince": true,
}

func TestStampsAreNotComparedAsText(t *testing.T) {
	root := ".."
	fset := token.NewFileSet()
	var bad []string
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, _ := readFile(path)
		f, e := parser.ParseFile(fset, path, src, parser.ParseComments)
		if e != nil {
			t.Errorf("%s: %v", path, e)
			return nil
		}
		lines := strings.Split(string(src), "\n")
		stampy := func(x ast.Expr) bool {
			switch v := x.(type) {
			case *ast.SelectorExpr:
				return stampNames[v.Sel.Name]
			case *ast.Ident:
				return stampNames[v.Name]
			}
			return false
		}
		ast.Inspect(f, func(n ast.Node) bool {
			b, ok := n.(*ast.BinaryExpr)
			if !ok || (b.Op != token.LSS && b.Op != token.GTR && b.Op != token.LEQ && b.Op != token.GEQ) {
				return true
			}
			if !stampy(b.X) && !stampy(b.Y) {
				return true
			}
			pos := fset.Position(b.Pos())
			if strings.Contains(lines[pos.Line-1], "// stamps: text order") {
				return true
			}
			// A number, not a stamp: a literal or len() on the other side.
			if lit, ok := b.Y.(*ast.BasicLit); ok && lit.Kind == token.INT {
				return true
			}
			bad = append(bad, pos.String())
			return true
		})
		return nil
	})
	if len(bad) > 0 {
		t.Errorf("stamps compared as text (use StampCmp or StampBefore, or say '// stamps: text order' on the line):\n%s", strings.Join(bad, "\n"))
	}
}

func readFile(p string) ([]byte, error) { return os.ReadFile(p) }
