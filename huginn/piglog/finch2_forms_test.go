package piglog

import (
	"encoding/json"
	"reflect"
	"testing"
)

// finch's re-review of 2fc85e49: S1, S2, S4 and the surviving mutants P1,
// P2, P6, P7, P8, P9. A command passed through a variable, a ${} id or a
// concatenation is not a literal command and is not read (m, n, o).
func TestFinch2Forms(t *testing.T) {
	for _, c := range []struct {
		name, key, cmd string
		want           []string
	}{
		{"a subst then words", "command", "echo $(date) hug task done abc123", nil},
		{"b bang in prose", "command", "echo done! hug task done abc123", nil},
		{"c brace word", "command", "echo {hug task done abc123}", nil},
		{"d subshell in subst then here-doc", "command", "x=$( (cd /p && ls) )\ncat > f <<EOF\nhug task done abc123\nEOF", nil},
		{"e arith command shift", "command", "((x<<2))\nhug task done abc123", []string{"abc123"}},
		{"f case arm", "command", "case $x in a) hug task note abc123 x ;; esac", []string{"abc123"}},
		{"g nice plain", "command", "nice hug task note abc123 x", []string{"abc123"}},
		{"h timeout", "command", "timeout 20 hug task note abc123 x", []string{"abc123"}},
		{"i assignment from subst", "command", "x=$(pwd) hug task note abc123 x", []string{"abc123"}},
		{"j nested command: in a note", "code", "await tools.bash({command: `hug task note abc123 \"the form command: 'hug task done xyz999' is lost\"`})", []string{"abc123"}},
		{"k write of an example", "code", `await tools.write({path: "x.md", content: "run it as command: \"hug task done xyz999\""})`, nil},
		{"k2 command: in another string", "code", `await tools.write({path: "x.md", content: "command: 'hug task done xyz999'"})`, nil},
		{"l code order (P2)", "code", "await tools.bash({command: 'hug task note aaaaaa x'}); await tools.mcp__hug.task_update({id: 'bbbbbb', action: 'note', text: 'y'})", []string{"aaaaaa", "bbbbbb"}},
		{"m variable command", "code", "const c = 'hug task note abc123 x'; await tools.bash({command: c})", nil},
		{"n template id", "code", "const id='abc123'; await tools.bash({command: `hug task note ${id} x`})", nil},
		{"o concat", "code", "await tools.bash({command: 'cd /p && ' + 'hug task note abc123 x'})", nil},
		{"p escaped newline (P1)", "code", `await tools.bash({command: "cd /p\nhug task note abc123 x"})`, []string{"abc123"}},
		{"q json key quoted", "code", `await tools.bash({"command": "hug task note abc123 x"})`, []string{"abc123"}},
		{"r comment in code", "code", "// run tools.bash({command: 'hug task done xyz999'}) later\nreturn 1", nil},
		{"s block comment", "code", "/* tools.bash({command: 'hug task done xyz999'}) */ return 1", nil},
		{"t template literal (P7)", "code", "await tools.bash({command: `cd /p && hug task note abc123 x`})", []string{"abc123"}},
		{"u quote inside double quotes (P8)", "code", `await tools.bash({command: "echo 'a' && hug task note abc123 x"})`, []string{"abc123"}},
		{"v arith closes (P6)", "command", "x=$((1+1))\ncat > f <<EOF\nhug task done abc123\nEOF", nil},
		{"w )) with no arith open (P9)", "command", "echo $(echo $(date))\ncat > f <<EOF\nhug task done abc123\nEOF", nil},
		{"x command substitution runs", "command", "x=$(hug task note abc123 x)", []string{"abc123"}},
		{"y if bang", "command", "if ! hug task note abc123 x; then :; fi", []string{"abc123"}},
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

// S3 and M1: a refused take inside codemode's JSON result is read; an
// exit_code of 0 is a success.
func TestFinch2Refusals(t *testing.T) {
	for _, c := range []struct {
		name, out string
		want      map[string]bool
		whole     bool
	}{
		{"take refused, real format", "not taking bbbbbb: one ticket in doing at a time\nfix: hug task done aaaaaa\nnoted cccccc\nnext: hug task show cccccc", map[string]bool{"bbbbbb": true}, false},
		{"codemode result holding output as JSON", `{"output":"not taking bbbbbb: one ticket\nfix: hug task done aaaaaa\n","exit_code":3}`, map[string]bool{"bbbbbb": true}, true},
		{"codemode returns the text of a failed take", `"not taking bbbbbb: one ticket\nfix: hug task done aaaaaa\n"`, map[string]bool{"bbbbbb": true}, true},
		{"indented in a larger output", "$ hug task take bbbbbb\n  not taking bbbbbb: x\nfix: y\nnext: z", map[string]bool{"bbbbbb": true}, false},
		{"codemode success", `{"output":"noted abc123\nnext: hug task show abc123\n","exit_code":0}`, map[string]bool{}, false},
		{"allSettled, all 0", `[{"status":"fulfilled","value":{"output":"sent 3vmvb4\n","exit_code":0}},{"status":"fulfilled","value":{"output":"noted abc123\n","exit_code": 0}}]`, map[string]bool{}, false},
	} {
		if got := refused(c.out); got != c.whole {
			t.Errorf("%s: refused = %v, want %v", c.name, got, c.whole)
		}
		if got := refusedIDs(c.out); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: refusedIDs = %v, want %v", c.name, got, c.want)
		}
	}
}

// M1 fail-first: a codemode call whose result carries exit_code 0 moves the
// session to the task; the same with exit_code 3 does not.
func TestFinch2CodemodeResultMoves(t *testing.T) {
	for _, c := range []struct {
		code string
		want float64
	}{{"0", 2}, {"3", 0}} {
		l := newLog(t, "s1")
		id := l.call("claude-opus-5-5", use(1, 1, 1, 1, 1), map[string]any{"name": "codemode"},
			map[string]any{"code": "return await tools.bash({command: `hug task note abc123 x`})"})
		out := `noted abc123\nnext: hug task show abc123\n`
		if c.code != "0" {
			out = `abc123: over budget: stop and ask\nfix: hug task ask abc123 --to NAME\n`
		}
		l.result(id, `{"output":"`+out+`","exit_code":`+c.code+`}`)
		l.think(use(1, 1, 1, 1, 2))
		if got := sumCost(Of(l.read(t), "abc123")); got != c.want {
			t.Errorf("exit_code %s: abc123 = $%v, want $%v", c.code, got, c.want)
		}
	}
}
