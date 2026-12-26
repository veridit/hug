package pigusage

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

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
			out = append(out, windowRow(w, r, width)...)
		}
		if a.Balance != nil {
			s := fmt.Sprintf("  %.2f %s left", *a.Balance, a.Unit)
			var rate string
			if burn, ok := pace.Burn(c.Samples[a.Key]); !ok {
				rate = Dim("spending rate shows after a day of readings")
			} else if burn > 0 {
				rate = fmt.Sprintf("%.2f a day, lasts %.0f days", burn, *a.Balance/burn)
			} else {
				rate = Dim("nothing spent lately")
			}
			if utf8.RuneCountInString(plain(s+"   "+rate)) <= width {
				out = append(out, s+"   "+rate)
			} else {
				out = append(out, s, "    "+rate)
			}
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

// Footer names one window per account: the one to slow down for, or else the
// longest, since unused time there is what is lost. Used/time passed, one %.
func Footer(c Cache, now time.Time) string {
	var parts []string
	for _, a := range c.Accounts {
		if a.SignIn {
			parts = append(parts, a.Short+" "+sgr(orange, "sign in"))
			continue
		}
		if a.Balance != nil {
			if a.Unit == "USD" {
				parts = append(parts, fmt.Sprintf("%s $%.0f", a.Short, *a.Balance))
			} else {
				parts = append(parts, fmt.Sprintf("%s %.0f %s", a.Short, *a.Balance, a.Unit))
			}
			continue
		}
		if len(a.Windows) == 0 {
			continue
		}
		pick, calm := -1, 0
		var pr pace.Result
		for i, w := range a.Windows {
			if w.Length > a.Windows[calm].Length {
				calm = i
			}
			r := pace.Judge(w, now)
			hot := r.Verdict >= pace.Over
			if pick < 0 || hot && (pr.Verdict < pace.Over || r.Verdict > pr.Verdict) ||
				!hot && pr.Verdict < pace.Over && w.Length > a.Windows[pick].Length {
				pick, pr = i, r
			}
		}
		w := a.Windows[pick]
		// The window is named only when it is not the one shown while nothing
		// is hot (the longest, the first of equals): then the name is needed.
		name := a.Short + " "
		if pick != calm {
			name += w.Name + " "
		}
		mark := pr.Verdict.Mark()
		if pr.Verdict <= pace.Early {
			mark = "" // "·" says nothing the numbers do not
		}
		parts = append(parts, name+paint(pr.Verdict, fmt.Sprintf("%s%.0f/%.0f%%", mark, w.Used, pr.Elapsed)))
	}
	return strings.Join(parts, " · ")
}

// windowRow is one window: on one line when it fits, else the numbers on the
// first and the advice, whole, on a second (the terminal would cut it off).
func windowRow(w pace.Window, r pace.Result, width int) []string {
	advice := paint(r.Verdict, r.Verdict.Mark()+" "+r.Advice())
	left := Dim("↻ " + pace.Dur(r.Left))
	b := paint(r.Verdict, bar(w.Used, r.Elapsed, true))
	one := fmt.Sprintf("  %-11s%s  %3.0f%% used %3.0f%% time  %s  %s", w.Name, b, w.Used, r.Elapsed, advice, left)
	if utf8.RuneCountInString(plain(one)) <= width {
		return []string{one}
	}
	return []string{
		fmt.Sprintf("  %-11s%s  %.0f%%/%.0f%%t  %s", w.Name, b, w.Used, r.Elapsed, left),
		"    " + advice,
	}
}

// StatusText is the footer text to set: pig joins the parts with one space,
// hug's own part first, so behind it a dot keeps "foreman" and "Claude" apart.
// An empty line stays empty, and without hug's part nothing starts with a dot.
func StatusText(line string, afterHug bool) string {
	if line == "" || !afterHug {
		return line
	}
	return "· " + line
}
