package task

import (
	"regexp"
	"sync"
)

// lazyAll is every deferred regexp, for the test that compiles them all.
var lazyAll []func() *regexp.Regexp

// lazy is regexp.MustCompile deferred to first use (5479y5): a package-level
// MustCompile runs before main, on every hug command, and this package held
// 60 of them (1 ms and 1.1 MB at start). The pattern is not changed; an
// invalid one panics at first use, so TestLazyRegexpsCompileAndFirstUseIsConcurrent
// compiles them all.
func lazy(expr string) func() *regexp.Regexp {
	get := sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(expr) })
	lazyAll = append(lazyAll, get)
	return get
}
