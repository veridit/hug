// Package shellquote is hug's one place that quotes text for a shell: every
// fix: line, printed command and hint that holds a value goes through it
// (hyexyj). Quote is pure: the shell is a parameter. Current is the one place
// that guesses the shell from the environment.
package shellquote

import (
	"os"
	"runtime"
	"strings"
	"unicode"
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

// plain reports whether no shell reads s: letters of any script, digits and
// a few marks. A leading = is read by zsh. A ~ is read at the start of a word and after = or :, so it
// stays bare only after a letter or digit (RUNNER~1). PowerShell also reads a
// comma (an array: a,b reaches a program as two arguments), a leading @ (a
// splat), and splits a word that starts with - at a dot, a colon or an equals
// sign (-test.run=X, run 51865986276).
func plain(sh Shell, s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '=' { // zsh reads a leading = (=ls is /bin/ls)
		return false
	}
	var prev rune
	for _, r := range s {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
		case r == '~':
			if !(unicode.IsLetter(prev) || unicode.IsDigit(prev)) {
				return false
			}
		case strings.ContainsRune("_./:@%+=-", r):
		case r == ',' && sh == POSIX:
		default:
			return false
		}
		prev = r
	}
	if sh == PowerShell {
		if s[0] == '@' {
			return false
		}
		if s[0] == '-' && strings.ContainsAny(s, ".:=") {
			return false
		}
	}
	return true
}

// Word is s as one shell word: bare when it holds nothing a shell reads,
// else Quote.
func Word(sh Shell, s string) string {
	if plain(sh, s) {
		return s
	}
	return Quote(sh, s)
}

// Join is cmds as one line that runs each only when the one before it
// succeeded (ycsy7f). POSIX shells (sh, bash, zsh, Git Bash) read &&, and the
// line is what it always was. PowerShell has && only from 7: Windows
// PowerShell 5.1 does not, so there each next command waits in an if on $?,
// which is false after a native command that exits non-zero or a cmdlet that
// fails, and works in 5.1 and 7 alike.
func Join(sh Shell, cmds ...string) string {
	if sh != PowerShell {
		return strings.Join(cmds, " && ")
	}
	switch len(cmds) {
	case 0:
		return ""
	case 1:
		return cmds[0]
	}
	return cmds[0] + "; if ($?) { " + Join(sh, cmds[1:]...) + " }"
}

// Remove is the command that deletes path, already quoted by the caller
// (ycsy7f). POSIX is rm (rm -rf for a folder); in PowerShell rm is an alias of
// Remove-Item, which has no -rf. Removing what is already gone may go on in
// every shell: the goal is met, as with rm -rf (PowerShell 5.1 says nothing
// about a literal path that is not there, run 51929825201). Only a failure
// that leaves the file (held open, no right) stops the line.
func Remove(sh Shell, quotedPath string, recursive bool) string {
	if sh == PowerShell {
		if recursive {
			return "Remove-Item -ErrorAction Stop -Recurse -Force -LiteralPath " + quotedPath
		}
		return "Remove-Item -ErrorAction Stop -LiteralPath " + quotedPath
	}
	if recursive {
		return "rm -rf " + quotedPath
	}
	return "rm " + quotedPath
}

// Move is the command that renames from to to, both already quoted: mv in
// POSIX, Move-Item in PowerShell (mv is an alias there, but -LiteralPath is
// the one that reads [ and ] as themselves). -ErrorAction Stop makes a
// cmdlet that fails end the whole pasted line; with it, a Move-Item of what is
// not there and a Remove-Item of a file held open stop the line in Windows
// PowerShell 5.1 and 7 (CI run 51929825201).
func Move(sh Shell, quotedFrom, quotedTo string) string {
	if sh == PowerShell {
		return "Move-Item -ErrorAction Stop -LiteralPath " + quotedFrom + " " + quotedTo
	}
	return "mv " + quotedFrom + " " + quotedTo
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
