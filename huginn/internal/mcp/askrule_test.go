package mcp

import (
	"context"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/veridit/hug/huginn/internal/cli"
)

// keqgsn check 1: the description of task_update, the tool that carries the
// ask action, names the command for a question to a person.
func TestTaskUpdateSaysAskRule(t *testing.T) {
	ctx := context.Background()
	ct, st := sdk.NewInMemoryTransports()
	ss, err := New(&recorder{}).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "update" {
			if !strings.Contains(tool.Description, cli.AskRule) {
				t.Fatalf("task_update description does not say %q", cli.AskRule)
			}
			return
		}
	}
	t.Fatal("no update tool")
}
