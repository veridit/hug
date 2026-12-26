// Package shellquote is hug's one place that quotes text for a shell: every
// fix: line, printed command and hint that holds a value goes through it
// (hyexyj). Quote is pure: the shell is a parameter. Current is the one place
// that guesses the shell from the environment.
package shellquote

import (
	"os"
	"runtime"
	"strings"
)

// Shell is a family of quoting rules.
type Shell int

const (
	// POSIX is sh, bash, zsh and Git Bash on Windows.
	POSIX Shell = iota
	// PowerShell is pwsh and Windows PowerShell.
	PowerShell
)

// Quote returns s as one shell word, in single quotes: there $ and the
// backtick are literal in Git Bash and in PowerShell, which double quotes are
// not (Windows runs 51865986276 and 51868499779). Only a quote inside s
// differs: POSIX ends the quoted word, writes \' and starts it again;
// PowerShell doubles it, and reads the typographic single quotes as quotes
// too, so it doubles those.
func Quote(sh Shell, s string) string {
	if sh == PowerShell {
		var b strings.Builder
		b.WriteByte('\'')
		for _, r := range s {
			b.WriteRune(r)
			if isPSQuote(r) {
				b.WriteRune(r)
			}
		}
		b.WriteByte('\'')
		return b.String()
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func isPSQuote(r rune) bool {
	return r == '\'' || r == '\u2018' || r == '\u2019' || r == '\u201a' || r == '\u201b'
}

// plain is what no shell reads: letters, digits and these marks.
func plain(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r == '~' && i > 0: // only a leading ~ is read (home); Windows temp paths hold RUNNER~1
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("_./:@%+=,-", r):
		default:
			return false
		}
	}
	return true
}

// Word is s as one shell word: bare when it holds nothing a shell reads,
// else Quote.
func Word(sh Shell, s string) string {
	if plain(s) {
		return s
	}
	return Quote(sh, s)
}

// Current is the shell a fix: line printed now is pasted into.
func Current() Shell { return detect(runtime.GOOS, os.Getenv) }

// detect is Current with the system and the environment as parameters. Off
// Windows the shell is POSIX. On Windows MSYSTEM is set by Git Bash; SHELL
// counts only when it names a POSIX shell; anything else is PowerShell.
func detect(goos string, getenv func(string) string) Shell {
	if goos != "windows" {
		return POSIX
	}
	if getenv("MSYSTEM") != "" {
		return POSIX
	}
	if sh := getenv("SHELL"); sh != "" {
		base := sh[strings.LastIndexAny(sh, `/\`)+1:]
		base = strings.TrimSuffix(strings.ToLower(base), ".exe")
		switch base {
		case "sh", "bash", "dash", "zsh":
			return POSIX
		}
	}
	return PowerShell
}
