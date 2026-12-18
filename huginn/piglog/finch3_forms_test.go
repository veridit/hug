package piglog

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestFinch3Forms(t *testing.T) {
	for _, c := range []struct {
		name, key, cmd string
		want           []string
	}{
		{"a regex with a quote before", "code", "const r = await tools.bash({command: 'hug task show abc123'});\ntext(r.output.replace(/\"/g, \"'\"));\nawait tools.bash({command: \"hug task note abc123 done\"});", []string{"abc123"}},
		{"b apostrophe in regex", "code", "const x = s.split(/'/);\nawait tools.bash({command: `hug task note abc123 x`})", []string{"abc123"}},
		{"c nested template", "code", "const m = `a ${ok ? `x` : `y`} b`;\nawait tools.bash({command: `hug task note abc123 x`})", []string{"abc123"}},
		{"d division then comment-like", "code", "const u = 'http://x'; const n = a / b; // c\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"e assignment from subst with args", "command", "x=$(date +%s) hug task note abc123 x", []string{"abc123"}},
		{"f subst in double quotes", "command", "out=\"$(hug task take abc123 --model m)\"; echo \"$out\"", []string{"abc123"}},
		{"g subst unquoted", "command", "out=$(hug task take abc123 --model m)", []string{"abc123"}},
		{"h backtick subst", "command", "out=`hug task take abc123 --model m`", []string{"abc123"}},
		{"j subst closes then newline", "command", "echo $(date)\nhug task done abc123", []string{"abc123"}},
		{"k arith in subst", "command", "echo $(( 1 + $(echo 2) ))\ncat > f <<EOF\nhug task done abc123\nEOF", nil},
		{"l function def", "command", "f() { hug task note abc123 x; }; f", []string{"abc123"}},
		{"m case arm paren in subst", "command", "x=$(case $y in a) echo 1;; esac)\ncat > f <<EOF\nhug task done abc123\nEOF", nil},
		{"n timeout with flags", "command", "timeout -k 5 20s hug task note abc123 x", []string{"abc123"}},
		{"o command key in template in a string", "code", "await tools.write({path:'a.js', content: 'x'}); // it's fine\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"p comment with apostrophe at end", "code", "await tools.bash({command: 'hug task note abc123 x'}) // don't", []string{"abc123"}},
		{"q block comment unclosed after", "code", "/* a */ await tools.bash({command: 'hug task note abc123 x'}) /* b", []string{"abc123"}},
	} {
		args, _ := json.Marshal(map[string]any{c.key: c.cmd})
		name := "bash"
		if c.key == "code" {
			name = "codemode"
		}
		got := touches(block{Type: "toolCall", Name: name, Arguments: args})
		if !(len(got) == 0 && len(c.want) == 0) && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: touches = %v, want %v: %q", c.name, got, c.want, c.cmd)
		}
	}
}

func TestFinch3Refusals(t *testing.T) {
	for _, c := range []struct {
		name, out string
		want      bool
	}{
		{"a two bash calls, a grep exit 1 beside a note that worked", `[{"output":"","exit_code":1},{"output":"noted abc123\nnext: hug task show abc123\n","exit_code":0}]`, false},
		{"b exit 0 but only the tail returned", `{"output":"noted abc123\nnext: hug task show abc123\n","exit_code":0,"wall_time_seconds":0.2}`, false},
		{"c exit_code 3", `{"output":"abc123: over budget: stop and ask\nfix: hug task ask abc123\n","exit_code":3}`, true},
		{"d refusal, script returned only .output", "abc123: over budget: stop and ask\\nfix: hug task ask abc123\\n", true},
		{"e escaped twice", `{\"output\":\"x: refused\\nfix: y\\n\",\"exit_code\":3}`, true},
		{"f plain bash note whose text holds backslash-n fix:", "noted abc123\nnext: hug task show abc123\n", false},
		{"g test log mentions exit_code 1, note ok", "--- FAIL: TestX\n    got {\"exit_code\": 1}\nnoted abc123\nnext: hug task show abc123\n", false},
		{"h exit_code 00", `{"output":"noted abc123\nnext: x\n","exit_code":00}`, false},
		// i: hug ends every success with next:, also beside lint advice, so
		// fix: without next: is a refusal even at exit 0 (hug piped through
		// tail; finch's re-review of 8b476285, case d).
		{"i code 0 and fix: without next", `{"output":"noted abc123\nfix: hug task set abc123 --goal x\n","exit_code":0}`, true},
	} {
		if got := refused(c.out); got != c.want {
			t.Errorf("%s: refused = %v, want %v: %s", c.name, got, c.want, c.out)
		}
	}
}

// finch's round-3 survivors Q1 Q2 Q5 Q8 Q9 H3 H4, and S4's regex literals.
func TestFinch3Survivors(t *testing.T) {
	for _, c := range []struct {
		name, out string
		want      bool
	}{
		{"Q1 second exit_code", `[{"exit_code":0},{"output":"x\nfix: y","exit_code":3}]`, true},
		{"Q9 output prefix trimmed", `{"output":"fix: hug task done aaaaaa\n"}`, true},
		{"S3 grep beside a note", `[{"output":"","exit_code":1},{"output":"noted abc123\nnext: hug task show abc123\n","exit_code":0}]`, false},
		{"lint advice beside next: at exit 0", `{"output":"noted abc123\nfix: hug task set abc123 --goal x\nnext: hug task show abc123\n","exit_code":0}`, false},
	} {
		if got := refused(c.out); got != c.want {
			t.Errorf("%s: refused = %v, want %v", c.name, got, c.want)
		}
	}
	if got := refusedIDs(`{"output":"taken aaaaaa\nnot taking bbbbbb: x\nfix: y\n"}`); !got["bbbbbb"] || got["aaaaaa"] {
		t.Errorf("Q2: refusedIDs = %v, want bbbbbb only", got)
	}
	for _, c := range []struct {
		name, key, cmd string
		want           []string
	}{
		{"Q5 subcommand key", "code", "await tools.x({subcommand: 'hug task done xyz999'})", nil},
		{"Q8 timeout unit", "command", "timeout 20s hug task note abc123 x", []string{"abc123"}},
		{"S5 timeout -k", "command", "timeout -k 5 20s hug task note abc123 x", []string{"abc123"}},
		{"H3 here-doc in subst", "command", "x=$(cat <<EOF\nhug task done abc123\nEOF\n)", nil},
		{"H4 subshell in subst then words", "command", "echo $( (cd /p && ls) ) hug task done abc123", nil},
		{"assignment from a subst holding a subshell runs", "command", "x=$( (cd /p && ls) ) hug task done abc123", []string{"abc123"}},
		{"S4 regex with a quote", "code", "text(r.output.replace(/\"/g, \"'\")); await tools.bash({command: \"hug task note abc123 done\"})", []string{"abc123"}},
		{"S4 split on a quote", "code", "s.split(/'/); await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"S4 division is not a regex", "code", "const r = a / b; await tools.bash({command: 'hug task note abc123 x'}) // b/c", []string{"abc123"}},
	} {
		args, _ := json.Marshal(map[string]any{c.key: c.cmd})
		name := "bash"
		if c.key == "code" {
			name = "codemode"
		}
		got := touches(block{Type: "toolCall", Name: name, Arguments: args})
		if !(len(got) == 0 && len(c.want) == 0) && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: touches = %v, want %v: %q", c.name, got, c.want, c.cmd)
		}
	}
}

// Round 4 (finch's re-review of 8b476285): M3, S1, S2 and survivors P2 P3
// P6 P7 P11.
func TestFinch4Pins(t *testing.T) {
	for _, c := range []struct {
		name, key, cmd string
		want           []string
	}{
		{"M3 block comment over lines", "code", "/*\nawait tools.bash({command: 'hug task done xyz999'})\n*/\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"M3 apostrophe in a block comment", "code", "/*\n don't run twice\n*/\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"S1 timeout --signal=", "command", "timeout --signal=TERM 20 hug task note abc123 x", []string{"abc123"}},
		{"S1 timeout -s KILL", "command", "timeout -s KILL 20s hug task note abc123 x", []string{"abc123"}},
		{"S2 regex after return", "code", "function f(s) { return /'/.test(s) }\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"P2 class with a slash", "code", "s.split(/[/']/); await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"P3 escaped slash", "code", "s.replace(/\\/'/g, ''); await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"P6 quote resumes after $( )", "command", "echo \"$(date); hug task done abc123\"", nil},
		{"P7 backtick in double quotes", "command", "hug task note abc123 \"see `git rev-parse HEAD`\" && hug task done def456", []string{"abc123", "def456"}},
		{"P11 division then a line", "code", "x = a / b\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"P11 a misread regex ends at its line", "code", "x = y++ / 2\nawait tools.bash({command: 'hug task note abc123 x'}) // a/b", []string{"abc123"}},
		{"P1 regex at the start of the code", "code", "/'/.test(x); await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after return", "code", "return /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after typeof", "code", "typeof /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after case", "code", "case /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after in", "code", "in /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after of", "code", "of /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after delete", "code", "delete /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after void", "code", "void /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after throw", "code", "throw /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after new", "code", "new /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after yield", "code", "yield /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"G1 regex after await", "code", "await /'/; await tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
	} {
		args, _ := json.Marshal(map[string]any{c.key: c.cmd})
		name := "bash"
		if c.key == "code" {
			name = "codemode"
		}
		got := touches(block{Type: "toolCall", Name: name, Arguments: args})
		if !(len(got) == 0 && len(c.want) == 0) && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: touches = %v, want %v: %q", c.name, got, c.want, c.cmd)
		}
	}
}

// Round 5, G7: a non-zero exit with no fix: line (hug not found) is a refusal.
func TestFinch5ExitWithoutFix(t *testing.T) {
	if !refused(`{"output":"sh: hug: command not found","exit_code":127}`) {
		t.Error("exit 127 without fix: was not read as a refusal")
	}
}
