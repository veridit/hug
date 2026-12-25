package pigusage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/huginn/pigusage/pace"
)

// The fixed texts an account's Err can hold. None comes from pig or from a
// server: a credential or a personal detail cannot get into the cache this way.
var (
	ErrSignIn   = errors.New("needs sign-in")
	errNoAnswer = errors.New("no answer")
	errRate     = errors.New("asked too often (429)")
	errBad      = errors.New("unreadable answer")
	errNoToken  = errors.New("no token from pig")
)

// hosts is the one place a token's destination comes from: a login's token
// goes to this host and no other, and a redirect is not followed.
var hosts = map[string]string{
	"anthropic":    "https://api.anthropic.com",
	"openai-codex": "https://chatgpt.com",
	"kimi-coding":  "https://api.kimi.com",
	"deepseek":     "https://api.deepseek.com",
}

func (r *Reader) httpClient() *http.Client {
	if r.client != nil {
		return r.client
	}
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (r *Reader) host(login string) string {
	if b := r.base[login]; b != "" {
		return b
	}
	return hosts[login]
}

// get asks login's host for path with its token. The context is the whole
// read's deadline.
func (r *Reader) get(ctx context.Context, login, path, tok string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", r.host(login)+path, nil)
	if err != nil {
		return errNoAnswer
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	// The client never follows a redirect, so a token cannot reach another host.
	cl := *r.httpClient()
	cl.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := cl.Do(req)
	if err != nil {
		return errNoAnswer
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return errNoAnswer
	}
	switch {
	case res.StatusCode == 401, res.StatusCode == 403 && json.Valid(body): // a 403 page is a proxy's
		return ErrSignIn
	case res.StatusCode == 429:
		return errRate
	case res.StatusCode != 200:
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	if json.Unmarshal(body, out) != nil {
		return errBad
	}
	return nil
}

// fetchAll asks every provider pig is signed in to, at once.
func (r *Reader) fetchAll(ctx context.Context) []Account {
	pig := r.logins()
	var jobs []func() Account
	add := func(login string, a Account, read func(r *Reader, ctx context.Context, tok string, a *Account) error) {
		if !pig[login] {
			return
		}
		jobs = append(jobs, func() Account {
			a.Key, a.At = login, r.clock()
			tok, err := r.Token(login)
			if err == nil && tok == "" {
				err = errNoToken
			}
			if err == nil {
				err = read(r, ctx, tok, &a)
			}
			switch {
			case err == nil:
			case errors.Is(err, ErrSignIn):
				a.SignIn = true
			case isFixed(err):
				a.Err = err.Error()
			default:
				a.Err = errNoAnswer.Error()
			}
			return a
		})
	}
	add("anthropic", Account{Short: "Claude", Title: "Claude"}, (*Reader).claude)
	add("openai-codex", Account{Short: "GPT", Title: "OpenAI"}, (*Reader).openai)
	add("kimi-coding", Account{Short: "Kimi", Title: "Kimi for Coding"}, (*Reader).kimi)
	add("deepseek", Account{Short: "DeepSeek", Title: "DeepSeek (prepaid)"}, (*Reader).deepseek)

	all := make([]Account, len(jobs))
	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Add(1)
		go func() { defer wg.Done(); all[i] = job() }()
	}
	wg.Wait()
	return all
}

// isFixed: err is one of this file's fixed texts, never a server's or pig's.
func isFixed(err error) bool {
	for _, f := range []error{errNoAnswer, errRate, errBad, errNoToken} {
		if errors.Is(err, f) {
			return true
		}
	}
	return strings.HasPrefix(err.Error(), "HTTP ") || strings.HasPrefix(err.Error(), "no limits in ") ||
		err.Error() == "no balance in DeepSeek's answer" || err.Error() == "unreadable balance"
}

func (r *Reader) claude(ctx context.Context, tok string, a *Account) error {
	h := map[string]string{"anthropic-beta": "oauth-2025-04-20"}
	var p struct {
		Account struct{ Email string } `json:"account"`
	}
	if r.get(ctx, "anthropic", "/api/oauth/profile", tok, h, &p) == nil {
		a.Title += "  " + p.Account.Email
	}
	type win struct {
		Utilization *float64   `json:"utilization"`
		ResetsAt    *time.Time `json:"resets_at"`
	}
	var u struct {
		FiveHour *win `json:"five_hour"`
		SevenDay *win `json:"seven_day"`
		Limits   []struct {
			Kind    string     `json:"kind"`
			Percent float64    `json:"percent"`
			Precise *float64   `json:"percent_precise"`
			Resets  *time.Time `json:"resets_at"`
			Scope   *struct {
				Model *struct {
					Name string `json:"display_name"`
				} `json:"model"`
			} `json:"scope"`
		} `json:"limits"`
	}
	if err := r.get(ctx, "anthropic", "/api/oauth/usage", tok, h, &u); err != nil {
		return err
	}
	add := func(name string, w *win, length time.Duration) {
		x := pace.Window{Name: name, Length: length}
		if w != nil {
			if w.Utilization != nil {
				x.Used = *w.Utilization
			}
			if w.ResetsAt != nil {
				x.Reset = *w.ResetsAt
			}
		}
		a.Windows = append(a.Windows, x)
	}
	add("5h", u.FiveHour, 5*hour)
	add("7d", u.SevenDay, 7*day)
	for _, l := range u.Limits {
		if l.Precise != nil {
			l.Percent = *l.Precise
		}
		if l.Kind == "weekly_all" {
			a.Windows[1].Used = l.Percent // more digits than seven_day
		}
		if l.Kind == "weekly_scoped" && l.Scope != nil && l.Scope.Model != nil {
			x := pace.Window{Name: "7d " + l.Scope.Model.Name, Used: l.Percent, Length: 7 * day}
			if l.Resets != nil {
				x.Reset = *l.Resets
			}
			a.Windows = append(a.Windows, x)
		}
	}
	return nil
}

func (r *Reader) openai(ctx context.Context, tok string, a *Account) error {
	type win struct {
		Used    float64 `json:"used_percent"`
		Seconds int64   `json:"limit_window_seconds"`
		Reset   int64   `json:"reset_at"`
	}
	var u struct {
		Email string `json:"email"`
		Rate  struct {
			Primary   *win `json:"primary_window"`
			Secondary *win `json:"secondary_window"`
		} `json:"rate_limit"`
	}
	if err := r.get(ctx, "openai-codex", "/backend-api/wham/usage", tok, nil, &u); err != nil {
		return err
	}
	a.Title += "  " + u.Email
	for _, w := range []*win{u.Rate.Primary, u.Rate.Secondary} {
		if w == nil {
			continue
		}
		length := time.Duration(w.Seconds) * time.Second
		name := fmt.Sprintf("%dh", int(length.Hours()))
		if length >= day {
			name = fmt.Sprintf("%dd", int(length/day))
		}
		a.Windows = append(a.Windows, pace.Window{Name: name, Used: w.Used, Reset: time.Unix(w.Reset, 0), Length: length})
	}
	if len(a.Windows) == 0 {
		return errors.New("no limits in OpenAI's answer")
	}
	return nil
}

func (r *Reader) kimi(ctx context.Context, tok string, a *Account) error {
	type lim struct {
		Used  float64   `json:"used_ratio"`
		Reset time.Time `json:"reset_time"`
	}
	var u struct {
		Usages map[string]lim `json:"usages"`
	}
	if err := r.get(ctx, "kimi-coding", "/coding/v1/usages", tok, nil, &u); err != nil {
		return err
	}
	for _, k := range [][2]string{{"limit_5h", "5h"}, {"limit_7d", "7d"}, {"limit_month_code", "month code"}, {"limit_month_total", "month"}} {
		l, ok := u.Usages[k[0]]
		if !ok {
			continue
		}
		length := 5 * hour
		switch {
		case k[1] == "7d":
			length = 7 * day
		case strings.HasPrefix(k[1], "month"):
			length = l.Reset.Sub(l.Reset.AddDate(0, -1, 0))
		}
		a.Windows = append(a.Windows, pace.Window{Name: k[1], Used: l.Used * 100, Reset: l.Reset, Length: length})
	}
	if len(a.Windows) == 0 {
		return errors.New("no limits in Kimi's answer")
	}
	return nil
}

func (r *Reader) deepseek(ctx context.Context, tok string, a *Account) error {
	var u struct {
		Infos []struct {
			Currency string `json:"currency"`
			Total    string `json:"total_balance"`
		} `json:"balance_infos"`
	}
	if err := r.get(ctx, "deepseek", "/user/balance", tok, nil, &u); err != nil {
		return err
	}
	if len(u.Infos) == 0 {
		return errors.New("no balance in DeepSeek's answer")
	}
	v, err := strconv.ParseFloat(u.Infos[0].Total, 64)
	if err != nil {
		return errors.New("unreadable balance")
	}
	a.Balance, a.Unit = &v, u.Infos[0].Currency
	return nil
}
