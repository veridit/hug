package piglog

import (
	"encoding/json"
	"testing"
)

func TestFinchTouchForms(t *testing.T) {
	for _, c := range []struct{ name, key, cmd string }{
		{"a if", "command", "if hug task take abc123 --model m; then echo ok; fi"},
		{"b here-string", "command", "grep x <<< foo\nhug task done abc123"},
		{"c time", "command", `time hug task note abc123 "x"`},
		{"d nice", "command", "nice -n 19 hug task note abc123 x"},
		{"e brace", "command", "{ hug task note abc123 x; }"},
		{"f bang", "command", `! hug task check abc123 1 "evidence"`},
		{"g finch's form", "command", `cd /p && HUG_USER=finch hug task note abc123 "$(cat f)" 2>&1 | tail -3`},
		{"h do", "command", "for i in 1; do hug task note abc123 x; done"},
		{"i path", "command", "/opt/homebrew/bin/hug task note abc123 x"},
		{"j apostrophe", "command", `echo "it's" ; hug task note abc123 'x'`},
		{"k shift", "command", "x=$((1<<4))\nhug task done abc123"},
		{"l export", "command", "cd /p && export HUG_USER=finch; hug task note abc123 x"},
		{"m codemode bash", "code", `const r = await tools.bash({command: "cd /p && HUG_USER=finch hug task note abc123 'x'"}); return r.output`},
		{"n then", "command", "if true; then hug task note abc123 x; fi"},
	} {
		args, _ := json.Marshal(map[string]any{c.key: c.cmd})
		name := "bash"
		if c.key == "code" {
			name = "codemode"
		}
		got := touches(block{Type: "toolCall", Name: name, Arguments: args})
		if len(got) != 1 || got[0] != "abc123" {
			t.Errorf("%s: touches = %v, want [abc123]: %q", c.name, got, c.cmd)
		}
	}
}

// S3: a refused take beside a note that worked moves to the note; another
// program's JSON error line is not hug refusing.
func TestFinchRefusedBesideSuccess(t *testing.T) {
	l := newLog(t, "s1")
	l.bash(use(1, 1, 1, 1, 1), "hug task take aaaaaa --model m", "next: hug task show aaaaaa")
	l.bash(use(1, 1, 1, 1, 2), "hug task take bbbbbb --model m; hug task note cccccc x",
		"not taking bbbbbb: one ticket in doing at a time\nfix: hug task done aaaaaa\nnoted cccccc\nnext: hug task show cccccc")
	l.think(use(1, 1, 1, 1, 4))
	l.bash(use(1, 1, 1, 1, 8), "hug task note dddddd x; curl api", "next: hug task show dddddd\n{\"error\":\"rate limited\"}")
	l.think(use(1, 1, 1, 1, 16))
	s := l.read(t)
	if got := sumCost(Of(s, "cccccc")); got != 4+8 {
		t.Errorf("cccccc = $%v, want $12 (the note worked beside the refused take)", got)
	}
	if len(Of(s, "bbbbbb")) != 0 {
		t.Errorf("the refused take bbbbbb got spend")
	}
	if got := sumCost(Of(s, "dddddd")); got != 16 {
		t.Errorf("dddddd = $%v, want $16 (another program's JSON error is not a refusal)", got)
	}
}

// Z4, Z5: here-doc bodies and comments are hidden; a newline ends a comment.
func TestHereDocsAndComments(t *testing.T) {
	for _, c := range []struct {
		cmd  string
		want int
	}{
		{"cat > f <<EOF\nhug task done abc123\nEOF", 0},
		{"cat > f <<'EOF'\nhug task done abc123\nEOF\nhug task note abc123 x", 1},
		{"true # see\nhug task done abc123", 1},
		{"true #; hug task done abc123", 0},
	} {
		args, _ := json.Marshal(map[string]any{"command": c.cmd})
		if got := touches(block{Type: "toolCall", Name: "bash", Arguments: args}); len(got) != c.want {
			t.Errorf("%q: touches = %v, want %d", c.cmd, got, c.want)
		}
	}
}
