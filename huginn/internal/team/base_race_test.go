package team

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// 1fgspk check 1: two hug team run started in the same second build the base
// once. The fake pig is the real one's EEXIST: a second pig -p for the same
// session while the first is still running fails. The build is slow (the
// fake sleeps) so the two builds overlap unless something serializes them.
func TestConcurrentForksBuildTheBaseOnce(t *testing.T) {
	r := newRig(t)
	dir := filepath.Dir(r.log)
	script := "#!/bin/sh\necho \"$PWD|$*\" | tr '\\n' ' ' >> '" + r.log + "'\necho >> '" + r.log + "'\n" +
		"mkdir '" + dir + "/inflight' 2>/dev/null || { echo 'EEXIST: file already exists' >&2; exit 1; }\nsleep 1\nrmdir '" + dir + "/inflight'\nexit 0\n"
	if err := os.WriteFile(r.c.Pig, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	forks := make([]int, 2)
	for i := range errs {
		c := r.c
		c.Out = &bytes.Buffer{}
		c.Exec = func(string, []string, string, []string) error { forks[i]++; return nil }
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = c.Fork("mechanic")
		}()
	}
	wg.Wait()
	for i := range errs {
		if errs[i] != nil || forks[i] != 1 {
			t.Fatalf("run %d: err %v, forks %d; both runs must start", i, errs[i], forks[i])
		}
	}
	if b := r.builds(); len(b) != 1 {
		t.Fatalf("%d base builds, want 1: %q", len(b), strings.Join(b, "\n"))
	}
}
