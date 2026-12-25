package cli

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

// wsdqpg: the maps and lists every command change touches hold one entry per
// line, so two branches that change different commands never meet in one line.

// oneEntryPerLine names, per file, the map and list literals that must be
// laid out that way (a package var or a variable inside commandHelp).
var oneEntryPerLine = map[string][]string{
	"cli.go":              {"Commands", "readsStdin", "allowedFlags", "boolFlags", "refCommands"},
	"../msg/msg.go":       {"allowed"},
	"help.go":             {"usage", "details"},
	"k9xkvp_dash_test.go": {"dashTable"},
}

func TestMapsHoldOneEntryPerLine(t *testing.T) {
	t.Parallel()
	for file, names := range oneEntryPerLine {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		found := map[string]bool{}
		check := func(name string, lit *ast.CompositeLit) {
			if !slices.Contains(names, name) {
				return
			}
			found[name] = true
			line := func(p token.Pos) int { return fset.Position(p).Line }
			prevEnd := line(lit.Lbrace)
			shared, first := 0, 0
			for _, e := range lit.Elts {
				if line(e.Pos()) <= prevEnd {
					if shared == 0 {
						first = line(e.Pos())
					}
					shared++
				}
				prevEnd = line(e.End())
			}
			if shared > 0 {
				t.Errorf("%s: %s has %d entries on a line that holds the brace or another entry (first: line %d): put each entry on its own line, then gofmt", file, name, shared, first)
			}
			if len(lit.Elts) > 0 && line(lit.Rbrace) <= prevEnd {
				t.Errorf("%s: %s closes on line %d, the line of its last entry: put the closing brace on its own line", file, name, line(lit.Rbrace))
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				for i, id := range n.Names {
					if i < len(n.Values) {
						if lit, ok := n.Values[i].(*ast.CompositeLit); ok {
							check(id.Name, lit)
						}
					}
				}
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok && i < len(n.Rhs) {
						if lit, ok := n.Rhs[i].(*ast.CompositeLit); ok {
							check(id.Name, lit)
						}
					}
				}
			}
			return true
		})
		for _, n := range names {
			if !found[n] {
				t.Errorf("%s: no literal named %s: the test's table (oneEntryPerLine) is stale", file, n)
			}
		}
	}
}

// TestDumpMapsForComparison writes every key and value of the maps and lists
// above, sorted, to the file named by HUG_DUMP_MAPS; the formatting step ran it
// before and after and compared the two files. It checks nothing itself.
func TestDumpMapsForComparison(t *testing.T) {
	path := os.Getenv("HUG_DUMP_MAPS")
	if path == "" {
		t.Skip("set HUG_DUMP_MAPS=FILE to write the dump")
	}
	var b strings.Builder
	keys := func(m map[string]string) []string {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	fmt.Fprintf(&b, "Commands %q\nreadsStdin %q\nboolFlags %q\n", Commands, readsStdin, boolFlags)
	for _, k := range keys(allowedFlags) {
		fmt.Fprintf(&b, "allowedFlags %q = %q\n", k, allowedFlags[k])
	}
	var dk []string
	for k := range dashTable {
		dk = append(dk, k)
	}
	sort.Strings(dk)
	for _, k := range dk {
		fmt.Fprintf(&b, "dashTable %q = %q (nil=%v)\n", k, dashTable[k], dashTable[k] == nil)
	}
	// usage and details are locals of commandHelp: its output holds both.
	for _, c := range append([]string{"", "nosuch"}, Commands...) {
		fmt.Fprintf(&b, "commandHelp %q = %q\n", c, commandHelp(c))
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
