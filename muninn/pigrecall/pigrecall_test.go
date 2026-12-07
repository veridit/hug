package pigrecall

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

// A copy of this test binary run with PIGRECALL_FAKE_HUG set is a fake hug:
// it writes its args and stdin to that file and prints a block.
func init() {
	if p := os.Getenv("PIGRECALL_FAKE_HUG"); p != "" {
		in, _ := io.ReadAll(os.Stdin)
		b, _ := json.Marshal(map[string]any{"args": os.Args[1:], "stdin": string(in)})
		os.WriteFile(p, b, 0o600)
		os.Stdout.WriteString("-- AI memory (muninn): fake block\n")
		os.Exit(0)
	}
}

// A user's message: the recaller gets its prompt, the session and the
// folder, and the result is Pi's {message} with the block, hidden in the
// transcript.
func TestBeforeAgentStartUserMessage(t *testing.T) {
	var got []Input
	rec := func(_ context.Context, in Input) (string, error) {
		got = append(got, in)
		return "-- AI memory (muninn): the kettle", nil
	}
	res := BeforeAgentStart(context.Background(), map[string]any{"messageType": "user", "prompt": "kettle?"}, "s1", "/w", rec)
	want := map[string]any{"message": map[string]any{"customType": CustomType, "content": "-- AI memory (muninn): the kettle", "display": false}}
	if !reflect.DeepEqual(res, want) {
		t.Fatalf("result %#v\nwant %#v", res, want)
	}
	if len(got) != 1 || got[0] != (Input{SessionID: "s1", Prompt: "kettle?", Cwd: "/w"}) {
		t.Fatalf("recaller called with %#v, want once with s1, kettle?, /w", got)
	}
}

// No block, an error, a custom message (an extension's, not the user's)
// or an empty prompt: no message, and no recall where there is nothing to
// recall for.
func TestBeforeAgentStartNothing(t *testing.T) {
	calls := 0
	for _, tc := range []struct {
		data  map[string]any
		block string
		err   error
		calls int
	}{
		{map[string]any{"messageType": "user", "prompt": "zebra"}, "", nil, 1},
		{map[string]any{"messageType": "user", "prompt": "kettle"}, "x", errors.New("store busy"), 1},
		{map[string]any{"messageType": "custom", "message": map[string]any{"content": "kettle"}}, "x", nil, 0},
		{map[string]any{"messageType": "user", "prompt": "  "}, "x", nil, 0},
	} {
		calls = 0
		res := BeforeAgentStart(context.Background(), tc.data, "s", "/w", func(context.Context, Input) (string, error) {
			calls++
			return tc.block, tc.err
		})
		if res != nil || calls != tc.calls {
			t.Errorf("%v: result %v after %d recalls, want nil after %d", tc.data, res, calls, tc.calls)
		}
	}
}

// Hug runs `BIN mem hook pig` with the Input as JSON on stdin and returns
// what it printed, trimmed.
func TestHugRunsMemHookPig(t *testing.T) {
	rec := t.TempDir() + "/call.json"
	t.Setenv("PIGRECALL_FAKE_HUG", rec)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	block, err := Hug(exe)(context.Background(), Input{SessionID: "s1", Prompt: "kettle?", Cwd: t.TempDir()})
	if err != nil || block != "-- AI memory (muninn): fake block" {
		t.Fatalf("Hug: %q, %v", block, err)
	}
	b, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal("the fake hug never ran:", err)
	}
	var call struct {
		Args  []string `json:"args"`
		Stdin string   `json:"stdin"`
	}
	json.Unmarshal(b, &call)
	if strings.Join(call.Args, " ") != "mem hook pig" {
		t.Fatalf("args %q, want mem hook pig", call.Args)
	}
	var in Input
	if err := json.Unmarshal([]byte(call.Stdin), &in); err != nil || in.SessionID != "s1" || in.Prompt != "kettle?" {
		t.Fatalf("stdin %q", call.Stdin)
	}
}
