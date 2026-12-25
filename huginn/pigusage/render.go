package pigusage

import (
	"fmt"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/pigusage/pace"
)

const (
	hour = time.Hour
	day  = 24 * hour
)

func sgr(code, s string) string { return "\x1b[" + code + "m" + s + "\x1b[0m" }
func Dim(s string) string       { return sgr("2", s) }

// Only what asks for a change is coloured: green has room to use more, orange
// should slow down, red is out. On pace is plain text.
func paint(v pace.Verdict, s string) string {
	switch v {
	case pace.Under:
		return sgr("32", s)
	case pace.Over:
		return sgr(orange, s)
	case pace.Reached:
		return sgr("31", s)
	case pace.OnPace:
		return s
	}
	return Dim(s)
}

const (
	barWidth = 20
	orange   = "38;5;208"
)

// bar fills to the share used; the │ marks how much of the time has passed.
func bar(used, elapsed float64, timed bool) string {
	fill := min(barWidth, max(0, int(used/100*barWidth+0.5)))
	at := -1
	if timed {
		at = min(barWidth-1, int(elapsed/100*barWidth))
	}
	var b strings.Builder
	for i := range barWidth {
		switch {
		case i == at:
			b.WriteString("│")
		case i < fill:
			b.WriteString("█")
		default:
			b.WriteString("░")
		}
	}
	return b.String()
}

// Render is the /usage overview, one string per line. trunc cuts a line to a
// width (pig's tui.TruncateToWidth): a line wider than the terminal ends pig.
func Render(c Cache, now time.Time, width int, colour bool, trunc func(string, int) string) []string {
	out := []string{sgr("1", "Usage pace") + Dim("   █ limit used   │ time passed"), ""}
	for _, a := range c.Accounts {
		title := sgr("1", a.Title)
		if a.SignIn {
			title += sgr(orange, "  needs sign-in: /login")
		} else if a.Err != "" {
			title += Dim("  no answer now, numbers from " + pace.Dur(now.Sub(a.At)) + " ago")
		}
		out = append(out, title)
		for _, w := range a.Windows {
			r := pace.Judge(w, now)
			if r.Verdict == pace.Idle {
				out = append(out, fmt.Sprintf("  %-11s", w.Name)+Dim(bar(0, 0, false)+"  "+r.Advice()))
				continue
			}
			out = append(out, fmt.Sprintf("  %-11s%s  %3.0f%% used %3.0f%% time  %s  %s", w.Name,
				paint(r.Verdict, bar(w.Used, r.Elapsed, true)), w.Used, r.Elapsed,
				paint(r.Verdict, r.Verdict.Mark()+" "+r.Advice()), Dim("↻ "+pace.Dur(r.Left))))
		}
		if a.Balance != nil {
			s := fmt.Sprintf("  %.2f %s left", *a.Balance, a.Unit)
			if burn, ok := pace.Burn(c.Samples[a.Key]); !ok {
				s += Dim("   spending rate shows after a day of readings")
			} else if burn > 0 {
				s += fmt.Sprintf("   %.2f a day, lasts %.0f days", burn, *a.Balance/burn)
			} else {
				s += Dim("   nothing spent lately")
			}
			out = append(out, s)
		}
		out = append(out, "")
	}
	for i := range out {
		// A line wider than the terminal ends pig.
		out[i] = trunc(out[i], width)
		if !colour {
			out[i] = plain(out[i])
		}
	}
	return out
}

func plain(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// footer names one window per account: the one to slow down for, or else the
// longest, since unused time there is what is lost.
func Footer(c Cache, now time.Time) string {
	var parts []string
	for _, a := range c.Accounts {
		if a.SignIn {
			parts = append(parts, a.Short+" "+sgr(orange, "sign in"))
			continue
		}
		if a.Balance != nil {
			parts = append(parts, fmt.Sprintf("%s %.0f %s", a.Short, *a.Balance, a.Unit))
			continue
		}
		if len(a.Windows) == 0 {
			continue
		}
		pick := -1
		var pr pace.Result
		for i, w := range a.Windows {
			r := pace.Judge(w, now)
			hot := r.Verdict >= pace.Over
			if pick < 0 || hot && (pr.Verdict < pace.Over || r.Verdict > pr.Verdict) ||
				!hot && pr.Verdict < pace.Over && w.Length > a.Windows[pick].Length {
				pick, pr = i, r
			}
		}
		w := a.Windows[pick]
		parts = append(parts, fmt.Sprintf("%s %s ", a.Short, w.Name)+
			paint(pr.Verdict, fmt.Sprintf("%s %.0f%%/%.0f%%t", pr.Verdict.Mark(), w.Used, pr.Elapsed)))
	}
	return strings.Join(parts, " · ")
}
