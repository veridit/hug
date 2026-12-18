package piglog

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestFinch4Forms(t *testing.T) {
	for _, c := range []struct {
		name, key, cmd string
		want           []string
	}{
		{"a block comment many lines at start holds a call", "code", "/*\nawait tools.bash({command: 'hug task done xyz999'})\n*/\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"b block comment many lines with apostrophe", "code", "/*\n don't run twice\n*/\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"c block comment after ; many lines", "code", "const a = 1; /* it's\n fine */\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"d jsdoc after brace", "code", "function f() {\n  /**\n   * doesn't matter\n   */\n  return 1 }\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"e division after paren then quote", "code", "const n = (a + b) / 2; const s = 'x/y';\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"f return regex", "code", "const f = s => { return /'/.test(s) };\nawait tools.bash({command: 'hug task note abc123 x'})", []string{"abc123"}},
		{"g note text with escaped backticks", "command", "hug task note abc123 \"uses \\`x\\` here\"; hug task done def456", []string{"abc123", "def456"}},
		{"h note text with backticks in double quotes", "command", "hug task note abc123 \"see `git rev-parse HEAD`\" && hug task done def456", []string{"abc123", "def456"}},
		{"i backtick in single quotes", "command", "hug task note abc123 'a ` b'; hug task done def456", []string{"abc123", "def456"}},
		{"j lone backtick in a comment", "command", "true # a ` here\nhug task done abc123", []string{"abc123"}},
		{"k timeout -s KILL", "command", "timeout -s KILL 20s hug task note abc123 x", []string{"abc123"}},
		{"l timeout --signal=TERM", "command", "timeout --signal=TERM 20 hug task note abc123 x", []string{"abc123"}},
		{"m subst in quotes holds a paren in quotes", "command", "x=\"$(echo ')')\" hug task note abc123 x", []string{"abc123"}},
		{"n text in quotes after a subst is no command", "command", "echo \"$(date); hug task done abc123\"", nil},
		{"o heredoc in quoted subst", "command", "x=\"$(cat <<EOF\nhug task done abc123\nEOF\n)\"", nil},
		{"p word after quoted subst", "command", "echo \"$(date)\" hug task done abc123", nil},
		{"q assignment value with two substs", "command", "x=$(date)-$(id -u) hug task note abc123 x", []string{"abc123"}},
		{"r backtick assignment prefix", "command", "x=`date +%s` hug task note abc123 x", []string{"abc123"}},
		{"s quoted backtick text is no command after", "command", "echo \"`date`; hug task done abc123\"", nil},
		{"t arith in double quotes", "command", "echo \"$((1+2)) hug task done abc123\"; hug task note def456 x", []string{"def456"}},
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

func TestFinch4Refused(t *testing.T) {
	for _, c := range []struct {
		name, text string
		want       bool
	}{
		// a: not refused as a whole (the show worked); refusedIDs drops the take.
		{"a refused take beside a show that prints next:", `[{"output":"not taking abc123: over budget\nfix: hug task ask abc123\n","exit_code":3},{"output":"title\nnext: hug task take abc123\n","exit_code":0}]`, false},
		{"b plain refusal with exit code", `{"output":"over budget: stop and ask\nfix: hug task ask abc123 x\n","exit_code":1}`, true},
		{"c grep 1 beside note ok", `[{"output":"","exit_code":1},{"output":"noted abc123\nnext: hug task show abc123\n","exit_code":0}]`, false},
		{"d refused done whose output piped, code 0", `{"output":"abc123: over budget: stop and ask\nfix: hug task ask abc123 x\n","exit_code":0}`, true},
	} {
		if c.name[0] == 'a' && !refusedIDs(c.text)["abc123"] {
			t.Errorf("a: refusedIDs does not drop the refused take")
		}
		if got := refused(c.text); got != c.want {
			t.Errorf("%s: refused = %v, want %v: %s", c.name, got, c.want, c.text)
		}
	}
}
