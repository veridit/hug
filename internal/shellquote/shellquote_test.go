package shellquote

import "testing"

// hyexyj: each text, in each shell, as the literal word the shell must be
// given. Single quotes keep $ and the backtick literal in Git Bash and in
// PowerShell (Windows runs 51865986276 and 51868499779 showed double quotes
// expanding both); only a quote inside the text differs.
func TestQuoteTable(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, in, posix, ps string }{
		{"plain", "plain", `'plain'`, `'plain'`},
		{"space", "a b", `'a b'`, `'a b'`},
		{"empty", "", `''`, `''`},
		{"dollar name", "$HOME", `'$HOME'`, `'$HOME'`},
		{"dollar env and substitution", "$env:PATH $(whoami)", `'$env:PATH $(whoami)'`, `'$env:PATH $(whoami)'`},
		{"backtick", "`x`", "'`x`'", "'`x`'"},
		{"dollar and backtick", "$HOME `x`", "'$HOME `x`'", "'$HOME `x`'"},
		{"single quote", "it's", `'it'\''s'`, `'it''s'`},
		{"double quote", `say "x"`, `'say "x"'`, `'say "x"'`},
		{"both quotes", `a'b"c`, `'a'\''b"c'`, `'a''b"c'`},
		{"two single quotes in a row", "''", `''\'''\'''`, `''''''`},
		{"backslash path", `C:\Users\a b\x`, `'C:\Users\a b\x'`, `'C:\Users\a b\x'`},
		{"typographic quotes", "‘x’", `'‘x’'`, `'‘‘x’’'`},
		{"newline", "a\nb", "'a\nb'", "'a\nb'"},
		{"percent and bang", "50% !x", `'50% !x'`, `'50% !x'`},
	}
	for _, c := range cases {
		if got := Quote(POSIX, c.in); got != c.posix {
			t.Errorf("%s: Quote(POSIX, %q) = %s, want %s", c.name, c.in, got, c.posix)
		}
		if got := Quote(PowerShell, c.in); got != c.ps {
			t.Errorf("%s: Quote(PowerShell, %q) = %s, want %s", c.name, c.in, got, c.ps)
		}
	}
}

func TestWordIsBareOnlyWhenNothingIsSpecial(t *testing.T) {
	t.Parallel()
	// bare in both shells
	for _, in := range []string{"plain", "a/b.c-d_e", "id=12", "a@b:c+e%f", "C:/Users/RUNNER~1/x", "--accept", "-x", "/Users/jørgen/bin/hug", "データ", "a~b"} {
		for _, sh := range []Shell{POSIX, PowerShell} {
			if got := Word(sh, in); got != in {
				t.Errorf("Word(%d, %q) = %s, want it bare", sh, in, got)
			}
		}
	}
	// quoted in both
	for _, in := range []string{"", "a b", "$x", "`x`", "it's", `a"b`, "a;b", "a&b", "a|b", "=ls", "=", "=x", "~", "~/x", "a=~/x", "a:~/x", "*", `a\b`, "(x)", "{a,b}", "a#b", "x!"} {
		for _, sh := range []Shell{POSIX, PowerShell} {
			if got := Word(sh, in); got != Quote(sh, in) {
				t.Errorf("Word(%d, %q) = %s, want the quoted %s", sh, in, got, Quote(sh, in))
			}
		}
	}
	// PowerShell reads these, POSIX does not: a,b is an array, @x a splat, and
	// -a.b=c is split at the dot.
	for _, in := range []string{"a,b", "@x", "-a.b=c", "-a:b", "-a=b"} {
		if got := Word(PowerShell, in); got != Quote(PowerShell, in) {
			t.Errorf("Word(PowerShell, %q) = %s, want the quoted %s", in, got, Quote(PowerShell, in))
		}
		if got := Word(POSIX, in); got != in {
			t.Errorf("Word(POSIX, %q) = %s, want it bare", in, got)
		}
	}
}

// Windows agents run commands in Git Bash or PowerShell: MSYSTEM is set by
// Git Bash, SHELL by a POSIX shell (only if it names one); anything else is
// PowerShell. Off Windows the shell is always POSIX.
func TestDetectsTheShellFromTheEnvironment(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		goos string
		env  map[string]string
		want Shell
	}{
		{"linux", "linux", nil, POSIX},
		{"linux with pwsh as SHELL", "linux", map[string]string{"SHELL": "/usr/bin/pwsh"}, POSIX},
		{"darwin", "darwin", map[string]string{"SHELL": "/bin/zsh"}, POSIX},
		{"windows git bash", "windows", map[string]string{"MSYSTEM": "MINGW64"}, POSIX},
		{"windows git bash with SHELL too", "windows", map[string]string{"MSYSTEM": "UCRT64", "SHELL": "/usr/bin/bash"}, POSIX},
		{"windows SHELL bash", "windows", map[string]string{"SHELL": "/usr/bin/bash"}, POSIX},
		{"windows SHELL bash.exe", "windows", map[string]string{"SHELL": `C:\Program Files\Git\bin\bash.exe`}, POSIX},
		{"windows SHELL sh", "windows", map[string]string{"SHELL": "/bin/sh"}, POSIX},
		{"windows SHELL names powershell", "windows", map[string]string{"SHELL": `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`}, PowerShell},
		{"windows SHELL names a tool ending in sh", "windows", map[string]string{"SHELL": "/usr/bin/fish"}, PowerShell},
		{"windows nothing set", "windows", nil, PowerShell},
		{"windows SHELL empty", "windows", map[string]string{"SHELL": ""}, PowerShell},
	}
	for _, c := range cases {
		got := detect(c.goos, func(k string) string { return c.env[k] })
		if got != c.want {
			t.Errorf("%s: detect(%s, %v) = %d, want %d", c.name, c.goos, c.env, got, c.want)
		}
	}
}
