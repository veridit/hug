package agents

import "testing"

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
