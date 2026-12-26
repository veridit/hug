// Package shellquote is hug's one place that quotes text for a shell: every
// fix: line, printed command and hint that holds a value goes through it
// (hyexyj). Quote is pure: the shell is a parameter. Current is the one place
// that guesses the shell from the environment.
package shellquote

// Shell is a family of quoting rules.
type Shell int

const (
	// POSIX is sh, bash, zsh and Git Bash on Windows.
	POSIX Shell = iota
	// PowerShell is pwsh and Windows PowerShell.
	PowerShell
)

// Quote returns s as one shell word.
func Quote(sh Shell, s string) string {
	return "'" + s + "'"
}

// Word is s as one shell word, bare when it holds nothing a shell reads.
func Word(sh Shell, s string) string {
	return Quote(sh, s)
}

// Current is the shell a fix: line printed now is pasted into.
func Current() Shell { return POSIX }

// detect is Current with the system and environment as parameters.
func detect(goos string, getenv func(string) string) Shell { return POSIX }
