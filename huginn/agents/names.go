package agents

import "strings"

// appNames are the names of apps and roles every session of one shares:
// reserved when exact, or followed only by digits (pig2), so pigeon and hugo
// stay names (je6dqa R7).
var appNames = []string{"antigravity", "agy", "pig", "jcode", "hug", "huginn", "muninn", "claudecode", "cursor", "terminal", "human", "agent", "assistant", "model", "user", "ai"}

// modelFamilies are reserved as a prefix: claudeopus and gpt5 are the model's,
// not a session's.
var modelFamilies = []string{"claude", "gpt", "gemini", "opus", "sonnet", "haiku", "fable", "kimi", "qwen", "grok", "mistral", "deepseek", "codex", "copilot"}

// Reserved says name is the name of an app or a model family, which every
// session of it shares, and which kind ("app" or "model") it is.
func Reserved(name string) (kind string, ok bool) {
	for _, a := range appNames {
		if rest, has := strings.CutPrefix(name, a); has && strings.Trim(rest, "0123456789") == "" {
			return "app", true
		}
	}
	for _, m := range modelFamilies {
		if strings.HasPrefix(name, m) {
			return "model", true
		}
	}
	return "", false
}

// ReservedWhy is the refusal for a reserved name, naming whose it is.
func ReservedWhy(name string) string {
	kind, ok := Reserved(name)
	if !ok {
		return ""
	}
	if kind == "app" {
		return name + " is the app's name, which every session in it shares"
	}
	return name + " is a model's name, which every session of that model shares"
}
