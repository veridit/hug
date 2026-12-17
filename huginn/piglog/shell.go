package piglog

import (
	"regexp"
	"strings"
)

var hereDoc = regexp.MustCompile(`^<<-?[ \t]*['"\\]?([A-Za-z_0-9]+)['"]?`)

// shellCommands hides quoted arguments, comments and here-doc bodies so
// examples in a message or a file being written don't move the session.
// This recognizes literal commands only, never evaluates shell input.
func shellCommands(s string) string {
	var out strings.Builder
	var quote byte
	var ends []string
	arith := 0 // inside $(( )): << is a shift, not a here-doc
	for len(s) > 0 {
		c := s[0]
		if c == '\\' && quote != '\'' && len(s) > 1 {
			if s[1] != '\n' {
				out.WriteByte('_')
			}
			s = s[2:]
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			s = s[1:]
			continue
		}
		switch c {
		case '\'', '"', '`':
			quote = c
			out.WriteByte('_')
		case '#':
			if i := out.Len(); i == 0 || strings.ContainsRune(" \t;\n|&(", rune(out.String()[i-1])) {
				if n := strings.IndexByte(s, 10); n >= 0 {
					s = s[n:]
					continue
				}
				return out.String()
			}
			out.WriteByte(c)
		case '$':
			if strings.HasPrefix(s, "$((") {
				arith++
				out.WriteString("$((")
				s = s[3:]
				continue
			}
			out.WriteByte(c)
		case ')':
			if arith > 0 && strings.HasPrefix(s, "))") {
				arith--
				out.WriteString("))")
				s = s[2:]
				continue
			}
			out.WriteByte(c)
		case '<':
			// A here-string (<<<) and a shift in $(( )) have no body.
			if strings.HasPrefix(s, "<<<") {
				out.WriteString("<<<")
				s = s[3:]
				continue
			}
			if m := hereDoc.FindStringSubmatch(s); m != nil && arith == 0 {
				ends = append(ends, m[1])
				s = s[len(m[0]):]
				out.WriteByte('_')
				continue
			}
			out.WriteByte(c)
		case '\n':
			s = s[1:]
			out.WriteByte(c)
			for _, end := range ends {
				for len(s) > 0 {
					var line string
					line, s, _ = strings.Cut(s, "\n")
					if strings.TrimLeft(line, "\t") == end {
						break
					}
				}
			}
			ends = nil
			continue
		default:
			out.WriteByte(c)
		}
		s = s[1:]
	}
	return out.String()
}
