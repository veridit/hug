package cli

import (
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/veridit/hug/huginn/piglog"
	"github.com/veridit/hug/huginn/touch"
)

// What a task cost (fg2ngt): the tokens and money PiG logged for the calls
// its sessions made while it was the task they last touched via hug. The
// sessions are those of every checkout of this repository.

// spends are what this repository's PiG sessions spent, per task, member
// and model; nil without PiG agent folders (a test binary has none).
func (a *App) spends(s *session) []piglog.Spend {
	dirs := a.pigDirs()
	if len(dirs) == 0 {
		return nil
	}
	a.spendScans++
	folders := s.r.Checkouts()
	if len(folders) == 0 {
		folders = []string{s.r.Root}
	}
	// What hug recorded (g7db6z) decides the sessions that have it; the
	// others read as before. Read only when a session file must be read, and
	// only the months from when it began.
	load := func(from time.Time) []touch.Touch {
		d := a.touchDir()
		if d == "" {
			return nil
		}
		if min := time.Now().AddDate(0, -touch.KeepMonths, 0); from.Before(min) {
			from = min
		}
		ts, _ := touch.Read(d, from, time.Now().Add(time.Hour))
		return ts
	}
	return piglog.FoldersWith(dirs, folders, load)
}

// costReply is the JSON form of spends: one row per member and model.
func costReply(spends []piglog.Spend) []Reply {
	out := []Reply{}
	for _, s := range spends {
		out = append(out, Reply{"member": s.Member, "model": s.Model, "calls": s.Calls, "tokens": s.Total(),
			"input": s.Input, "output": s.Output, "cache_read": s.CacheRead, "cache_write": s.CacheWrite, "cost": s.Cost})
	}
	return out
}

// tokens says n tokens short: 950, 12.3k, 157.6M.
func tokens(n int64) string {
	switch {
	case n >= 1_000_000_000:
		return fmt.Sprintf("%.1fG", float64(n)/1e9)
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprint(n)
}

func money(c float64) string { return fmt.Sprintf("$%.2f", c) }

// costTotal is one line for spends: "$33.79, 157.6M tokens, 163 calls".
func costTotal(spends []piglog.Spend) string {
	calls, t := piglog.Sum(spends)
	return fmt.Sprintf("%s, %s tokens, %d calls", money(t.Cost), tokens(t.Total()), calls)
}

// writeCost prints a task's cost: the total, then one line per member
// and model, most expensive first.
func writeCost(w io.Writer, rows []Reply) {
	if len(rows) == 0 {
		return
	}
	spends := spendsOf(rows)
	fmt.Fprintf(w, "cost: %s (PiG logs)\n", costTotal(spends))
	mw, dw := 0, 0
	for _, s := range spends {
		mw, dw = max(mw, len(s.Member)), max(dw, len(s.Model))
	}
	for _, s := range spends {
		fmt.Fprintf(w, "  %-*s  %-*s  %5d calls  %7s tokens  %8s\n", mw, s.Member, dw, s.Model, s.Calls, tokens(s.Total()), money(s.Cost))
	}
}

// byMember is spends summed per member over every task and model, the
// dearest first (a4zj2d): what each member of the team cost in these sessions.
func byMember(spends []piglog.Spend) []piglog.Spend {
	sums := map[string]*piglog.Spend{}
	var out []*piglog.Spend
	for _, s := range spends {
		m := sums[s.Member]
		if m == nil {
			m = &piglog.Spend{Member: s.Member}
			sums[s.Member] = m
			out = append(out, m)
		}
		m.Calls += s.Calls
		m.Tokens.Add(s.Tokens)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Cost != out[j].Cost {
			return out[i].Cost > out[j].Cost
		}
		return out[i].Member < out[j].Member
	})
	res := make([]piglog.Spend, 0, len(out))
	for _, m := range out {
		res = append(res, *m)
	}
	return res
}

// writeMembers prints one line per member: calls, tokens, dollars.
func writeMembers(w io.Writer, spends []piglog.Spend) {
	mw := 0
	for _, s := range spends {
		mw = max(mw, len(s.Member))
	}
	for _, s := range spends {
		fmt.Fprintf(w, "  %-*s  %5d calls  %7s tokens  %8s\n", mw, s.Member, s.Calls, tokens(s.Total()), money(s.Cost))
	}
}

// spendsOf reads costReply's rows back.
func spendsOf(rows []Reply) []piglog.Spend {
	var out []piglog.Spend
	for _, r := range rows {
		s := piglog.Spend{}
		s.Member, _ = r["member"].(string)
		s.Model, _ = r["model"].(string)
		s.Calls = toInt(r["calls"])
		s.Input, s.Output = int64(toInt(r["input"])), int64(toInt(r["output"]))
		s.CacheRead, s.CacheWrite = int64(toInt(r["cache_read"])), int64(toInt(r["cache_write"]))
		s.Cost, _ = r["cost"].(float64)
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Cost > out[j].Cost })
	return out
}

func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

// lsCost is ls --cost's footer: the listed tasks' total, then the calls
// no task was touched before, never dropped (finch's ruling, rgqvqw).
func lsCost(w io.Writer, listed []piglog.Spend, unattributed []piglog.Spend) {
	fmt.Fprintf(w, "cost of these tasks: %s (PiG logs)\n", costTotal(listed))
	if len(unattributed) > 0 {
		fmt.Fprintf(w, "unattributed (before first touch or task not on this board): %s\n", costTotal(unattributed))
	}
}

// costCell is a task's cost in ls --cost: "$23.15", or "-".
func costCell(t Reply) string {
	rows, _ := t["cost"].([]Reply)
	if len(rows) == 0 {
		return "-"
	}
	_, sum := piglog.Sum(spendsOf(rows))
	return money(sum.Cost)
}
