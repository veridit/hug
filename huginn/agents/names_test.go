package agents

import (
	"fmt"
	"strings"
	"testing"
)

// je6dqa R7: an app's name, exact or with digits, and a model family's
// prefix, are reserved; pigeon and hugo are names.
func TestReservedNames(t *testing.T) {
	for name, kind := range map[string]string{
		"antigravity": "app", "agy": "app", "pig": "app", "pig2": "app", "jcode": "app", "hug": "app", "agent": "app", "human": "app",
		"claude": "model", "claudeopus": "model", "gpt5": "model", "gemini": "model", "kimi": "model", "sonnet": "model",
	} {
		if k, ok := Reserved(name); !ok || k != kind {
			t.Errorf("Reserved(%q) = %q, %v, want %s", name, k, ok, kind)
		}
	}
	for _, name := range []string{"pigeon", "hugo", "owl", "agent7x", "heron", "lark"} {
		if k, ok := Reserved(name); ok {
			t.Errorf("Reserved(%q) = %s: it is a name", name, k)
		}
	}
}

// je6dqa R3: the list is short real words, none reserved, all valid names.
func TestListIsValidAndNeverReserved(t *testing.T) {
	if len(List) < 40 {
		t.Fatalf("the list has %d names, want about 60", len(List))
	}
	seen := map[string]bool{}
	for _, n := range List {
		if !ValidName(n) || len(n) > 12 {
			t.Errorf("%q is not a short valid name", n)
		}
		if _, bad := Reserved(n); bad {
			t.Errorf("%q is on the list and reserved", n)
		}
		if seen[n] || strings.ContainsAny(n, "0123456789") {
			t.Errorf("%q is repeated or has a digit: names are never numbered", n)
		}
		seen[n] = true
	}
}

// je6dqa R3, T6: the pick starts at the id's place, is the same each time,
// walks past held names, and has no numbered fallback.
func TestPickIsDeterministicAndWalksPastHeldNames(t *testing.T) {
	always := func(string) bool { return true }
	first := map[string]bool{}
	for i := 0; i < 60; i++ {
		id := fmt.Sprintf("session-%d", i)
		a, b := Pick(id, always), Pick(id, always)
		if a == "" || a != b {
			t.Fatalf("Pick(%q) = %q then %q: want one list name each time", id, a, b)
		}
		first[a] = true
	}
	if len(first) < 20 {
		t.Errorf("60 ids got %d different names: the pick does not use the id", len(first))
	}
	id := "session-7"
	want := Pick(id, always)
	held := map[string]bool{want: true}
	next := Pick(id, func(n string) bool { return !held[n] })
	if next == "" || next == want {
		t.Fatalf("with %s held the pick is %q", want, next)
	}
	held[next] = true
	if third := Pick(id, func(n string) bool { return !held[n] }); third == "" || third == want || third == next {
		t.Fatalf("with two held the pick is %q", third)
	}
	if got := Pick(id, func(string) bool { return false }); got != "" {
		t.Fatalf("with every list name held the pick is %q, want none (never a numbered name)", got)
	}
}
