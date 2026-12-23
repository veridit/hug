// Package guard refuses a shell command that can end processes the agent did
// not start (y70rra): pkill, killall, kill -1 and kill 0, and a kill whose
// pids come from a search (kill $(pgrep ...), pgrep ... | xargs kill, a loop
// over pgrep). A kill by literal pid, or by a pid the command line keeps in a
// variable ($!, $PID, $(cat run.pid)), runs.
//
// One check serves every harness hug hooks into: Check for a command string,
// PiG for the extension's tool_call event, Hook for the PreToolUse hook of
// Claude Code and Codex. It is a local scan of the command, no model call and
// no prompt; it reads the shell's words, not its meaning, so what it cannot
// parse it lets run.
//
// The package imports only the standard library: hug's PiG extension carries
// a copy of it (cmd/hug/_pigext).
package guard

import (
	"encoding/json"
	"io"
	"path"
	"regexp"
	"strings"
)

// Check returns "" when command may run, else the refusal text: what was
// refused and why, then a last line "fix: ..." naming the safe form.
func Check(command string) string {
	// Every refusal needs one of these words in the text; most commands do not.
	if !strings.Contains(command, "kill") && !strings.Contains(command, "fuser") {
		return ""
	}
	why := scanCommand(command, 0)
	if why == "" {
		return ""
	}
	return "hug guard refused `" + oneLine(command) + "`: " + why + "\nfix: " + fix
}

// fix names the form that keeps a pid and stops that run with its children.
// Both commands pass Check (a test holds them to it).
const fix = "start the run in its own process group and keep its pid: `(set -m; scripts/pretest > FILE 2>&1 & echo $! > FILE.pid)`; then stop that run and its children by that pid: `kill -TERM -- -$(cat FILE.pid)`. A pid you did not start is not yours to kill."

const (
	whyName  = "it picks processes by name or pattern, so it also ends a teammate's run or another session's hug mcp, not only yours"
	whyPids  = "its pids come from a search (pgrep, pidof, ps, lsof, fuser), which finds every process that matches, not only yours"
	whyGroup = "pid 0 and -1 signal a whole process group or every process of the user"
)

// PiG answers a PiG tool_call event: nil to let it run, {block, reason} to
// refuse it (PiG's contract for a tool_call handler). Only the bash tool's
// command is checked.
func PiG(data map[string]any) any {
	if tool, _ := data["toolName"].(string); !strings.EqualFold(tool, "bash") {
		return nil
	}
	in, _ := data["input"].(map[string]any)
	cmd, _ := in["command"].(string)
	if reason := Check(cmd); reason != "" {
		return map[string]any{"block": true, "reason": reason}
	}
	return nil
}

// Hook answers the PreToolUse payload of Claude Code or Codex on r: nil to
// let the call run, else the JSON that denies it. A payload that cannot be
// read lets the call run: a hook never breaks the harness.
func Hook(r io.Reader) []byte {
	b, err := io.ReadAll(io.LimitReader(r, 4<<20))
	if err != nil {
		return nil
	}
	var in struct {
		Input struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	if json.Unmarshal(b, &in) != nil {
		return nil
	}
	reason := Check(in.Input.Command)
	if reason == "" {
		return nil
	}
	out, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName":            "PreToolUse",
		"permissionDecision":       "deny",
		"permissionDecisionReason": reason,
	}})
	return out
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "`", "'")), " ")
	if r := []rune(s); len(r) > 120 {
		s = string(r[:120]) + "..."
	}
	return s
}

// simple is one command of the text: its words (quotes removed; a command
// substitution is the word $(…)), whether a substitution in it runs a search
// for pids, and the pipeline it belongs to.
type simple struct {
	words  []string
	finder bool
	pipe   int
}

// scanCommand reads text as shell words and returns why it is refused, or "".
func scanCommand(text string, depth int) string {
	sc := &scanner{s: text}
	sc.list(0)
	if sc.fail {
		return "" // not parseable: let it run
	}
	return analyze(sc.out, depth)
}

type heredoc struct {
	delim string
	dash  bool
}

type scanner struct {
	s     string
	i     int
	fail  bool
	out   []simple
	pipes int
	pipe  int
	pend  []heredoc
}

const subWord = "$(…)"

// list reads commands until the end of the text, or until the ')' or '`' that
// closes a substitution (stop).
func (sc *scanner) list(stop byte) {
	var words []string
	var cur strings.Builder
	inWord, finder, depth, closed := false, false, 0, false
	endWord := func() {
		if inWord {
			words = append(words, cur.String())
			cur.Reset()
			inWord = false
		}
	}
	endCmd := func(newPipe bool) {
		endWord()
		if len(words) > 0 || finder {
			sc.out = append(sc.out, simple{words, finder, sc.pipe})
		}
		words, finder = nil, false
		if newPipe {
			sc.pipes++
			sc.pipe = sc.pipes
		}
	}
	for sc.i < len(sc.s) && !sc.fail && !closed {
		c := sc.s[sc.i]
		var next, next2 byte
		if sc.i+1 < len(sc.s) {
			next = sc.s[sc.i+1]
		}
		if sc.i+2 < len(sc.s) {
			next2 = sc.s[sc.i+2]
		}
		switch {
		case c == '\\':
			if next == '\n' {
				sc.i += 2
				continue
			}
			if next != 0 {
				cur.WriteByte(next)
				inWord = true
				sc.i++
			}
			sc.i++
		case c == '\'':
			j := strings.IndexByte(sc.s[sc.i+1:], '\'')
			if j < 0 {
				sc.fail = true
				return
			}
			cur.WriteString(sc.s[sc.i+1 : sc.i+1+j])
			inWord = true
			sc.i += j + 2
		case c == '"':
			sc.i++
			if sc.dquote(&cur, &finder) {
				inWord = true
			}
		case c == '`':
			if stop == '`' {
				sc.i++
				closed = true
				continue
			}
			sc.i++
			finder = sc.sub('`') || finder
			cur.WriteString(subWord)
			inWord = true
		case c == '$' && next == '(' && next2 == '(':
			j := strings.Index(sc.s[sc.i:], "))")
			if j < 0 {
				sc.fail = true
				return
			}
			cur.WriteString("$((…))")
			inWord = true
			sc.i += j + 2
		case c == '$' && next == '(':
			sc.i += 2
			finder = sc.sub(')') || finder
			cur.WriteString(subWord)
			inWord = true
		case c == '#' && !inWord:
			for sc.i < len(sc.s) && sc.s[sc.i] != '\n' {
				sc.i++
			}
		case c == ' ' || c == '\t' || c == '\r':
			endWord()
			sc.i++
		case c == '\n':
			endCmd(true)
			sc.i++
			sc.skipHeredocs()
		case c == ';':
			endCmd(true)
			sc.i++
		case c == '&':
			last := byte(0)
			if cur.Len() > 0 {
				last = cur.String()[cur.Len()-1]
			}
			if inWord && (last == '>' || last == '<') || next == '>' {
				cur.WriteByte(c) // 2>&1, >&2, &>file
				inWord = true
				sc.i++
				continue
			}
			endCmd(true)
			sc.i++
			if next == '&' {
				sc.i++
			}
		case c == '|':
			if next == '|' {
				endCmd(true)
				sc.i += 2
				continue
			}
			endCmd(false) // the next stage joins this pipeline
			sc.i++
			if next == '&' {
				sc.i++
			}
		case c == '(':
			endCmd(true)
			depth++
			sc.i++
		case c == ')':
			if depth == 0 && stop == ')' {
				sc.i++
				closed = true
				continue
			}
			if depth > 0 {
				depth--
			}
			endCmd(true)
			sc.i++
		case c == '<' && next == '<' && next2 != '<':
			endWord()
			sc.i += 2
			sc.readHeredocWord()
		default:
			cur.WriteByte(c)
			inWord = true
			sc.i++
		}
	}
	endCmd(true)
	if stop != 0 && !closed {
		sc.fail = true
	}
}

// sub reads a command substitution (the text after $( or `) and reports
// whether it runs a search for pids. Its commands join the scan.
func (sc *scanner) sub(stop byte) bool {
	from, outer := len(sc.out), sc.pipe
	sc.pipes++
	sc.pipe = sc.pipes
	sc.list(stop)
	sc.pipe = outer
	for _, s := range sc.out[from:] {
		if cmd, _, _ := command(s.words); finders[cmd] {
			return true
		}
		if s.finder {
			return true
		}
	}
	return false
}

// dquote reads a double-quoted string (after the opening quote) into cur.
func (sc *scanner) dquote(cur *strings.Builder, finder *bool) bool {
	for sc.i < len(sc.s) {
		c := sc.s[sc.i]
		switch {
		case c == '"':
			sc.i++
			return true
		case c == '\\' && sc.i+1 < len(sc.s):
			cur.WriteByte(sc.s[sc.i+1])
			sc.i += 2
		case c == '$' && sc.i+1 < len(sc.s) && sc.s[sc.i+1] == '(':
			sc.i += 2
			*finder = sc.sub(')') || *finder
			cur.WriteString(subWord)
		case c == '`':
			sc.i++
			*finder = sc.sub('`') || *finder
			cur.WriteString(subWord)
		default:
			cur.WriteByte(c)
			sc.i++
		}
	}
	sc.fail = true
	return false
}

// readHeredocWord reads the delimiter after <<, to be skipped at the next
// newline.
func (sc *scanner) readHeredocWord() {
	h := heredoc{}
	if sc.i < len(sc.s) && sc.s[sc.i] == '-' {
		h.dash = true
		sc.i++
	}
	for sc.i < len(sc.s) && (sc.s[sc.i] == ' ' || sc.s[sc.i] == '\t') {
		sc.i++
	}
	var d strings.Builder
	for sc.i < len(sc.s) {
		c := sc.s[sc.i]
		if c == '\'' || c == '"' || c == '\\' {
			sc.i++
			continue
		}
		if c == ' ' || c == '\t' || c == '\n' || c == ';' || c == '&' || c == '|' || c == ')' || c == '<' || c == '>' {
			break
		}
		d.WriteByte(c)
		sc.i++
	}
	if d.Len() > 0 {
		h.delim = d.String()
		sc.pend = append(sc.pend, h)
	}
}

// skipHeredocs skips the bodies of the here-documents opened on the line just
// ended: their text is data, not commands.
func (sc *scanner) skipHeredocs() {
	for _, h := range sc.pend {
		for sc.i < len(sc.s) {
			j := strings.IndexByte(sc.s[sc.i:], '\n')
			line := sc.s[sc.i:]
			if j >= 0 {
				line = sc.s[sc.i : sc.i+j]
				sc.i += j + 1
			} else {
				sc.i = len(sc.s)
			}
			if h.dash {
				line = strings.TrimLeft(line, "\t")
			}
			if line == h.delim {
				break
			}
		}
	}
	sc.pend = nil
}

var (
	assignRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	pidRe    = regexp.MustCompile(`^-?[0-9]+$`)
	// finders are the commands that look processes up by name, port or file.
	finders = map[string]bool{"pgrep": true, "pidof": true, "ps": true, "lsof": true, "fuser": true}
	// byName kill by name or pattern, always.
	byName = map[string]bool{"pkill": true, "killall": true, "killall5": true, "skill": true, "snice": true}
	shells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true}
	// skipped words before the command word.
	keywords = map[string]bool{"if": true, "then": true, "else": true, "elif": true, "do": true, "!": true, "{": true, "}": true,
		"time": true, "command": true, "exec": true, "builtin": true, "nohup": true, "setsid": true, "caffeinate": true, "unbuffer": true, "chronic": true}
	loops = map[string]bool{"for": true, "while": true, "until": true, "select": true}
	// wrappers run the command word that follows their options; valued are
	// the options that take a value.
	valued = map[string][]string{"sudo": {"-u", "-g", "-h", "-p", "-C", "-r", "-t", "-T", "-U"}, "doas": {"-u", "-C"}, "env": {"-u", "-C", "-S"},
		"nice": {"-n"}, "ionice": {"-c", "-n", "-p", "-t"}, "timeout": {"-s", "-k"}, "stdbuf": {"-i", "-o", "-e"}}
)

func baseName(w string) string {
	w = strings.TrimPrefix(w, `\`)
	if strings.Contains(w, "/") {
		w = path.Base(w)
	}
	return w
}

// command finds the command word of a simple command and its arguments,
// past assignments, shell keywords and wrappers (sudo, env, nice, timeout...).
// loop is true when a for, while or until opened the command.
func command(words []string) (cmd string, args []string, loop bool) {
	i := 0
	for i < len(words) {
		w := words[i]
		if assignRe.MatchString(w) {
			i++
			continue
		}
		b := baseName(w)
		switch {
		case loops[b]:
			loop = true
			i++
		case keywords[b]:
			i++
		case valued[b] != nil:
			i++
			for i < len(words) && strings.HasPrefix(words[i], "-") && words[i] != "-" {
				opt := words[i]
				i++
				if opt == "--" {
					break
				}
				for _, v := range valued[b] {
					if opt == v && i < len(words) {
						i++
						break
					}
				}
			}
			if b == "timeout" && i < len(words) {
				i++ // the duration
			}
		default:
			return b, words[i+1:], loop
		}
	}
	return "", nil, loop
}

// analyze returns why the commands are refused, or "".
func analyze(cmds []simple, depth int) string {
	pipeFinds := map[int]bool{}
	for _, s := range cmds {
		cmd, _, _ := command(s.words)
		if finders[cmd] || s.finder {
			pipeFinds[s.pipe] = true
		}
	}
	tainted := map[string]bool{} // variables that hold pids from a search
	loopFinds := false
	for _, s := range cmds {
		cmd, args, loop := command(s.words)
		if loop && (s.finder || pipeFinds[s.pipe]) {
			loopFinds = true
		}
		switch {
		case cmd == "done":
			loopFinds = false
		case byName[cmd]:
			return whyName
		case cmd == "fuser":
			for _, a := range args {
				if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.Contains(a, "k") {
					return whyPids
				}
			}
		case cmd == "kill":
			if why := killArgs(args, s.finder, loopFinds, tainted); why != "" {
				return why
			}
		case cmd == "xargs":
			for _, a := range args {
				if b := baseName(a); (b == "kill" || byName[b]) && pipeFinds[s.pipe] {
					return whyPids
				}
			}
		case shells[cmd] && depth < 4:
			for i, a := range args {
				if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.Contains(a, "c") && i+1 < len(args) {
					if why := scanCommand(args[i+1], depth+1); why != "" {
						return why
					}
					break
				}
			}
		case cmd == "eval" && depth < 4:
			if why := scanCommand(strings.Join(args, " "), depth+1); why != "" {
				return why
			}
		case cmd == "" || cmd == "export" || cmd == "local" || cmd == "declare" || cmd == "readonly":
			if s.finder {
				for _, w := range append(append([]string{}, s.words...), args...) {
					if assignRe.MatchString(w) {
						tainted[w[:strings.IndexByte(w, '=')]] = true
					}
				}
			}
		}
	}
	return ""
}

// killArgs checks the arguments of kill: the first option is the signal (kill
// -9, -TERM, -s TERM), the rest are pids.
func killArgs(args []string, finder, loopFinds bool, tainted map[string]bool) string {
	// Signal 0 only asks whether a process lives; it ends nothing.
	if len(args) > 0 && (args[0] == "-0" || len(args) > 1 && (args[0] == "-s" || args[0] == "-n") && args[1] == "0") {
		return ""
	}
	if finder {
		return whyPids
	}
	sig, pids := "", 0
	endOpts := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--" && !endOpts:
			endOpts = true
		case !endOpts && sig == "" && strings.HasPrefix(a, "-") && len(a) > 1:
			if a == "-l" || a == "-L" {
				return "" // lists signal names
			}
			sig = a
			if (a == "-s" || a == "-n") && i+1 < len(args) {
				i++
			}
		default:
			pids++
			if pidRe.MatchString(a) {
				if a == "0" || a == "-1" || a == "-0" {
					return whyGroup
				}
				continue
			}
			if loopFinds && !strings.HasPrefix(a, "%") {
				return whyPids
			}
			for _, name := range varNames(a) {
				if tainted[name] {
					return whyPids
				}
			}
		}
	}
	if sig == "-1" && pids == 0 {
		return whyGroup // kill -1: the intent is every process
	}
	return ""
}

// varNames are the variables a word names: $NAME and ${NAME}, whole names.
func varNames(w string) []string {
	var out []string
	for i := 0; i < len(w); i++ {
		if w[i] != '$' {
			continue
		}
		j := i + 1
		if j < len(w) && w[j] == '{' {
			j++
		}
		k := j
		for k < len(w) && (w[k] == '_' || w[k] >= '0' && w[k] <= '9' || w[k] >= 'a' && w[k] <= 'z' || w[k] >= 'A' && w[k] <= 'Z') {
			k++
		}
		if k > j {
			out = append(out, w[j:k])
		}
	}
	return out
}
