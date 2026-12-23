package task

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// lazyCalls counts the lazy(...) calls in the package's own source.
func lazyCalls(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(x ast.Node) bool {
			if c, ok := x.(*ast.CallExpr); ok {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "lazy" {
					n++
				}
			}
			return true
		})
	}
	return n
}

// Every deferred pattern compiles, and a first use from many goroutines at
// once is safe and gives every caller the same *Regexp (5479y5). The
// patterns compile on first use, so an invalid one would otherwise panic in a
// rare command, not at start.
func TestLazyRegexpsCompileAndFirstUseIsConcurrent(t *testing.T) {
	// The registry holds exactly the lazy(...) calls in the source: a call
	// that is not registered, or a pattern that bypassed lazy, differs.
	if calls := lazyCalls(t); len(lazyAll) != calls || calls == 0 {
		t.Fatalf("%d regexps registered in lazyAll, %d lazy(...) calls in the source: they must match", len(lazyAll), calls)
	}
	const workers = 8
	got := make([][]*regexp.Regexp, workers)
	var start, wg sync.WaitGroup
	start.Add(1)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start.Wait() // every worker's first use races with the others'
			for _, get := range lazyAll {
				got[w] = append(got[w], get())
			}
		}()
	}
	start.Done()
	wg.Wait()
	for i := range lazyAll {
		if got[0][i] == nil {
			t.Fatalf("deferred regexp %d is nil", i)
		}
		for w := 1; w < workers; w++ {
			if got[w][i] != got[0][i] {
				t.Fatalf("deferred regexp %d (%s): worker %d got a different *Regexp than worker 0", i, got[0][i], w)
			}
		}
	}
}
