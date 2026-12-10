package piginbox

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestTeamMember(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		name string
		ok   bool
	}{
		{map[string]string{"HUG_USER": "wren"}, "wren", true},
		{map[string]string{"HUG_USER": "  finch \n"}, "finch", true},
		{map[string]string{"HUG_USER": ""}, "", false},
		{map[string]string{"HUG_USER": "  "}, "", false},
		{map[string]string{}, "", false},
		{map[string]string{"PI_SESSION_ID": "s", "JCODE_SESSION_ID": "j"}, "", false},
	} {
		if name, ok := TeamMember(env(c.env)); name != c.name || ok != c.ok {
			t.Errorf("TeamMember(%v) = %q, %v; want %q, %v", c.env, name, ok, c.name, c.ok)
		}
	}
}

func TestCompactAt(t *testing.T) {
	for _, c := range []struct {
		v    string
		want int
	}{
		{"", DefaultCompactAt}, {"200000", 200000}, {" 80000 ", 80000}, {"0", 0},
		{"abc", DefaultCompactAt}, {"-5", DefaultCompactAt}, {"1.5", DefaultCompactAt},
	} {
		if got := CompactAt(env(map[string]string{"HUG_COMPACT_AT": c.v})); got != c.want {
			t.Errorf("HUG_COMPACT_AT=%q: %d, want %d", c.v, got, c.want)
		}
	}
	if DefaultCompactAt != 150000 {
		t.Errorf("the default is %d, want 150000", DefaultCompactAt)
	}
}

func ptr(n int) *int { return &n }

// The decision at the end of a run: over the threshold starts one compaction; at or
// under it, unknown tokens (just after a compaction) or a threshold of 0 starts none; and
// while one runs no second starts, until its done is called.
func TestCompactorDecides(t *testing.T) {
	var done func()
	starts := 0
	start := func(d func()) { starts++; done = d }

	c := &Compactor{At: 150000}
	for name, tokens := range map[string]*int{"at the threshold": ptr(150000), "under": ptr(100), "unknown": nil} {
		if c.AgentEnd(tokens, start) {
			t.Errorf("%s: started a compaction", name)
		}
	}
	if starts != 0 {
		t.Fatalf("%d starts before the threshold", starts)
	}
	if !c.AgentEnd(ptr(150001), start) || starts != 1 {
		t.Fatalf("over the threshold: starts = %d, want 1", starts)
	}
	if c.AgentEnd(ptr(400000), start) || starts != 1 {
		t.Fatalf("a second compaction started while one runs (starts %d)", starts)
	}
	done()
	if !c.AgentEnd(ptr(400000), start) || starts != 2 {
		t.Fatalf("after done, over the threshold: starts = %d, want 2", starts)
	}
	off := &Compactor{At: 0}
	if off.AgentEnd(ptr(900000), start) || starts != 2 {
		t.Fatal("a threshold of 0 compacted")
	}
}
