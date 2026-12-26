package pigusage

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/veridit/hug/huginn/pigusage/pace"
)

// footerAt is a window `elapsed` percent through its length with `used` used.
func footerAt(now time.Time, name string, used, elapsed float64, length time.Duration) pace.Window {
	return pace.Window{Name: name, Used: used, Length: length, Reset: now.Add(time.Duration(float64(length) * (1 - elapsed/100)))}
}

// fourAccounts are Jørgen's numbers of 26 December (the cut footer line).
func fourAccounts(now time.Time) Cache {
	bal := 93.91
	return Cache{Accounts: []Account{
		{Key: "anthropic", Short: "Claude", Windows: []pace.Window{footerAt(now, "5h", 10, 50, 5*hour), footerAt(now, "7d", 38, 73, 7*day)}},
		{Key: "openai-codex", Short: "GPT", Windows: []pace.Window{footerAt(now, "7d", 0, 0, 7*day)}},
		{Key: "kimi-coding", Short: "Kimi", Windows: []pace.Window{footerAt(now, "5h", 0, 95, 5*hour), footerAt(now, "month code", 0, 26, 30*day), footerAt(now, "month", 0, 26, 30*day)}},
		{Key: "deepseek", Short: "DeepSeek", Balance: &bal, Unit: "USD"},
	}}
}

// Jørgen's aim: used/time passed, one % at the end, the mark against the
// number, no window name while the window is the one shown when nothing is hot.
func TestFooterIsUsedOverTimePassedWithoutWindowNames(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	got := plain(Footer(fourAccounts(now), now))
	want := "Claude ▲38/73% · GPT 0/0% · Kimi ▲0/26% · DeepSeek $94"
	if got != want {
		t.Errorf("footer\n got %q\nwant %q", got, want)
	}
}

// A window other than the calm choice is named, also when two windows have
// the same length (Kimi's month code and month).
func TestFooterNamesAWindowOnlyWhenItIsNotTheCalmOne(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	c := fourAccounts(now)
	c.Accounts[0].Windows[0] = footerAt(now, "5h", 92, 40, 5*hour)
	if got := plain(Footer(c, now)); !strings.Contains(got, "Claude 5h ▼92/40% · GPT") {
		t.Errorf("a hot 5h window is named: %q", got)
	}
	k := &c.Accounts[2]
	k.Windows[2] = footerAt(now, "month", 90, 26, 30*day)
	if got := plain(Footer(c, now)); !strings.Contains(got, "Kimi month ▼90/26% · DeepSeek") {
		t.Errorf("the second window of the same length is named when it is the hot one: %q", got)
	}
	k.Windows[1], k.Windows[2] = footerAt(now, "month code", 90, 26, 30*day), footerAt(now, "month", 0, 26, 30*day)
	if got := plain(Footer(c, now)); !strings.Contains(got, "Kimi ▼90/26% · DeepSeek") {
		t.Errorf("the calm choice itself needs no name: %q", got)
	}
}

func TestFooterBalanceIsDollarsOrTheCurrency(t *testing.T) {
	t.Parallel()
	now := time.Now()
	for unit, want := range map[string]string{"USD": "DeepSeek $94", "CNY": "DeepSeek 94 CNY"} {
		bal := 93.91
		got := plain(Footer(Cache{Accounts: []Account{{Short: "DeepSeek", Balance: &bal, Unit: unit}}}, now))
		if got != want {
			t.Errorf("%s: got %q want %q", unit, got, want)
		}
	}
}

// Check 7: after "🦀 crab · foreman · " (the creature is 2 wide) the four
// accounts fit 80 columns, calm and with one hot 5h window. A longer member
// name or role takes the room: the footer is not cut by hug, pig cuts it at
// the right end, DeepSeek first.
func TestFooterWithFourAccountsFitsEightyColumnsAfterCrabForeman(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	hot := fourAccounts(now)
	hot.Accounts[0].Windows[0] = footerAt(now, "5h", 92, 40, 5*hour)
	prefix := "🦀 crab · foreman · "
	for name, c := range map[string]Cache{"calm": fourAccounts(now), "one hot 5h": hot} {
		line := prefix + plain(Footer(c, now))
		if w := utf8.RuneCountInString(line) + 1; w > 80 { // the creature is two columns
			t.Errorf("%s: %d columns: %q", name, w, line)
		}
	}
}

// pig joins the footer parts with one space, hug's part first: with hug's
// part shown the usage part starts with " ·" so "foreman Claude" does not read
// as one thing; with none it must not start with a stray dot.
func TestStatusTextHasADotOnlyAfterHugsPart(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		line     string
		afterHug bool
		want     string
	}{
		{"Claude ▲1/2%", true, "· Claude ▲1/2%"},
		{"Claude ▲1/2%", false, "Claude ▲1/2%"},
		{"", true, ""},
		{"", false, ""},
	} {
		if got := StatusText(c.line, c.afterHug); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}
