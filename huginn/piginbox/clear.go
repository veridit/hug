package piginbox

// Stubs: the signatures the tests are written against (q5t0yh). Red first.

const ClearLimitTokens = 75_000
const RestoreMaxChars = 24_000

type CompactInput struct{}

type ClearOutcome struct{ Status, Reason string }

func ContextAfter(chars int) int { return 0 }

func BeforeCompact(data map[string]any, getenv func(string) string, s CompactSettings) (any, ClearOutcome) {
	return nil, ClearOutcome{Status: "fallback", Reason: "not built"}
}

func decide(data map[string]any, getenv func(string) string, s CompactSettings, build func(CompactInput) (string, int, error)) (any, ClearOutcome) {
	return nil, ClearOutcome{Status: "fallback", Reason: "not built"}
}

func (s CompactSettings) ClearOn() bool { return true }

func RestoreText(read func(args ...string) ([]byte, error), member, role, known string, before *int) string {
	return ""
}
