package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// 0r39a5 check 3: the MCP group argument (list, next, search, new) and
// update's move_group / mv are refused with a fix naming the tag flag;
// nothing reaches hug.
func TestMCPGroupRefusedWithTagFix(t *testing.T) {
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
	for _, c := range []struct {
		tool string
		args map[string]any
		fix  string
	}{
		{"list", map[string]any{"group": "later"}, "--label later"},
		{"next", map[string]any{"group": "later"}, "--label later"},
		{"search", map[string]any{"query": "x", "group": "later"}, "--label later"},
		{"new", map[string]any{"title": "T", "group": "later"}, "--label later"},
		{"update", map[string]any{"id": "abc123", "action": "move_group", "group": "later"}, "hug task set abc123 --tag later"},
		{"update", map[string]any{"id": "abc123", "action": "mv", "group": "later"}, "hug task set abc123 --tag later"},
	} {
		r.args = nil
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: c.tool, Arguments: c.args})
		if e != nil {
			t.Fatal(e)
		}
		b, _ := json.Marshal(out)
		if !out.IsError || !strings.Contains(string(b), "groups are tags now") || !strings.Contains(string(b), c.fix) || r.args != nil {
			t.Fatalf("%s %v: error %v, args %v\n%s", c.tool, c.args, out.IsError, r.args, b)
		}
	}
}
