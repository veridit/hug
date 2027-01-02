package mcp

import (
	"context"
	"reflect"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// s789h7: task_update action order sets the order of the open questions
// to a person, as hug task ask order does (ids: ID#N, in the order wanted;
// top puts them before every other), and ask takes top.
func TestUpdateOrderRunsAskOrder(t *testing.T) {
	ctx := context.Background()
	r := &recorder{}
	ct, st := sdk.NewInMemoryTransports()
	ss, e := New(r).Connect(ctx, st, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer ss.Close()
	cs, e := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer cs.Close()
	for _, tc := range []struct {
		in   map[string]any
		want []string
	}{
		{map[string]any{"action": "order", "id": "aaaaaa", "to": "jhf", "ids": []any{"bbbbbb#2", "aaaaaa#1"}}, []string{"ask", "order", "--to", "jhf", "bbbbbb#2", "aaaaaa#1"}},
		{map[string]any{"action": "order", "id": "aaaaaa", "to": "jhf", "top": true, "ids": []any{"aaaaaa#1"}}, []string{"ask", "order", "--to", "jhf", "--top", "aaaaaa#1"}},
		{map[string]any{"action": "ask", "id": "aaaaaa", "to": "jhf", "top": true, "text": "quick one?"}, []string{"ask", "aaaaaa", "quick one?", "--to", "jhf", "--top"}},
		{map[string]any{"action": "ask", "id": "aaaaaa", "to": "jhf", "check": 2, "after_release": true, "text": "Does it work?"}, []string{"ask", "aaaaaa", "Does it work?", "--to", "jhf", "--check", "2", "--after-release"}},
	} {
		r.args = nil
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: "update", Arguments: tc.in})
		if e != nil {
			t.Fatal(e)
		}
		if out.IsError || !reflect.DeepEqual(r.args, tc.want) {
			t.Errorf("update %v: error %v, ran %v, want %v", tc.in, out.IsError, r.args, tc.want)
		}
	}
}
