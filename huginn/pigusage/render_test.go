package pigusage

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/veridit/hug/huginn/pigusage/pace"
)

func keep(s string, _ int) string { return s }

func TestOnlyOffPaceIsColoured(t *testing.T) {
	t.Parallel()
	now := time.Now()
	for _, c := range []struct {
		used, left float64
		want       string
	}{
		{20, 0.2, "\x1b[32m▲20/80%"},
		{80, 0.2, "A ●80/80%"},
		{80, 0.8, "\x1b[38;5;208m▼80/20%"},
		{100, 0.5, "\x1b[31m■100/50%"},
	} {
		w := pace.Window{Name: "7d", Used: c.used, Length: 7 * day, Reset: now.Add(time.Duration(c.left * float64(7*day)))}
		cache := Cache{Accounts: []Account{{Short: "A", Title: "A", Windows: []pace.Window{w}}}}
		if got := Footer(cache, now); !strings.Contains(got, c.want) {
			t.Errorf("%v used, %v left: %q", c.used, c.left, got)
		}
	}
}

func TestGoneSignInAndNoAnswer(t *testing.T) {
	t.Parallel()
	now := time.Now()
	w := []pace.Window{{Name: "7d", Used: 5}}
	old := Cache{Accounts: []Account{
		{Key: "gone", Title: "Gone", Windows: w, At: now},
		{Key: "dead", Title: "Dead x@y", Short: "Dead", Windows: w, At: now},
		{Key: "down", Title: "Down", Windows: w, At: now},
	}}
	c := merge(old, []Account{{Key: "dead", Short: "Dead", SignIn: true}, {Key: "down", Err: "x"}, {Key: "never", Err: "x"}}, now)
	if len(c.Accounts) != 2 {
		t.Fatalf("want only dead and down: %+v", c.Accounts)
	}
	if d := c.Accounts[0]; len(d.Windows) != 0 || d.Title != "Dead x@y" {
		t.Errorf("a dead login keeps its name, not its numbers: %+v", d)
	}
	if len(c.Accounts[1].Windows) != 1 {
		t.Errorf("no answer keeps the numbers: %+v", c.Accounts[1])
	}
	if s := strings.Join(Render(c, now, 100, false, keep), "\n"); !strings.Contains(s, "Dead x@y  needs sign-in: /login") {
		t.Error(s)
	}
}

func TestTokenFromPigsAnswer(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		raw     string
		tok     string
		wantErr error
	}{
		{`{"ok":true,"apiKey":"k1"}`, "k1", nil},
		{`{"ok":true,"headers":{"Authorization":"Bearer k2"}}`, "k2", nil},
		{`{"ok":false,"error":"OpenAI Codex token refresh failed (401): {"}`, "", ErrSignIn},
		{`{"ok":false,"error":"Kimi Code token refresh unauthorized (status 400): The provided authorization grant is invalid"}`, "", ErrSignIn},
		{`{"ok":false,"error":"token refresh: Post \"https://platform.claude.com/v1/oauth/token\": connect: connection refused"}`, "", errNoToken},
		{`{"ok":true}`, "", ErrSignIn},
		{`not json`, "", errNoToken},
	} {
		tok, err := TokenFromAuth([]byte(c.raw), nil)
		if tok != c.tok || err != c.wantErr {
			t.Errorf("%s: %q, %v", c.raw, tok, err)
		}
	}
	if _, err := TokenFromAuth(nil, errTest); err != errNoToken {
		t.Errorf("pig's own error: %v", err)
	}
}

var errTest = &testErr{}

type testErr struct{}

func (*testErr) Error() string { return "model not found: secret words" }

// At 60 and 80 columns the advice is not cut off, and no line is wider than
// the terminal; at 100 at 120 the look is the one line per window it always was.
func TestRowsFitTheWidthWithTheAdviceWhole(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	mk := func(name string, used, elapsed float64, length time.Duration) pace.Window {
		return pace.Window{Name: name, Used: used, Length: length, Reset: now.Add(time.Duration(float64(length) * (1 - elapsed/100)))}
	}
	bal := 12.34
	c := Cache{Accounts: []Account{{Key: "anthropic", Title: "Claude  someone.long@example.test", Short: "Claude", Windows: []pace.Window{
		mk("5h", 80, 20, 5*hour), mk("7d", 20, 80, 7*day), mk("7d Fable", 100, 50, 7*day), mk("7d Opus", 50, 50, 7*day),
	}}, {Key: "deepseek", Title: "DeepSeek (prepaid)", Short: "DeepSeek", Balance: &bal, Unit: "USD"}}}
	wantAdvice := []string{"slow down: out in", "use more: 25% at reset", "limit reached", "on pace: 100% at reset", "spending rate shows after a day of readings"}
	for _, width := range []int{60, 80, 100, 120} {
		cut := false
		trunc := func(s string, w int) string {
			if n := utf8.RuneCountInString(plain(s)); n > w {
				t.Errorf("width %d: a line of %d is cut: %q", width, n, plain(s))
				cut = true
			}
			return s
		}
		out := strings.Join(Render(c, now, width, false, trunc), "\n")
		for _, a := range wantAdvice {
			if !strings.Contains(out, a) {
				t.Errorf("width %d: no %q in\n%s", width, a, out)
			}
		}
		if cut {
			t.Logf("\n%s", out)
		}
		if width == 120 {
			for _, line := range strings.Split(out, "\n") {
				if strings.HasPrefix(line, "  5h") && !(strings.Contains(line, "used") && strings.Contains(line, "time") && strings.Contains(line, "slow down") && strings.Contains(line, "↻")) {
					t.Errorf("width 120 keeps one line per window: %q", line)
				}
			}
		}
	}
}
