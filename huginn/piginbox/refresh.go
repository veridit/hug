package piginbox

import (
	"regexp"
	"strings"
)

// What a finished tool call asks of the widget (takvrv).
type Refresh int

const (
	RefreshNone Refresh = iota // nothing changed: no redraw, no hug call
	RefreshTask                // the task may have changed: read the rows again
)

// RefreshPolicy decides at each finished tool call whether the widget is
// redrawn (takvrv): a call that may have changed the task reads the rows
// again, anything else asks hug nothing. (The widget used to redraw an old
// context use too; it holds none now, y63jfs.)
type RefreshPolicy struct{}

// taskWrite matches hug task commands that write a task, in a bash command.
var taskWrite = regexp.MustCompile(`\bhug\s+task\s+(take|set|check|strike|note|done|drop|wait|resume|new|dep|detach|design|review|ask|answer|request|resolve|release|promote|move)\b`)

// AfterTool is the answer for the tool_result event data.
func (p *RefreshPolicy) AfterTool(data map[string]any) Refresh {
	if writesTask(data) {
		return RefreshTask
	}
	return RefreshNone
}

// writesTask is true for hug's MCP task tools that write (task_take,
// task_update, task_done, task_new) and for a bash command that runs one of
// taskWrite. The call's arguments are under input (as in tool_call), args or
// arguments.
func writesTask(data map[string]any) bool {
	tool, _ := data["toolName"].(string)
	tool = strings.ToLower(tool)
	if i := strings.LastIndex(tool, "__"); i >= 0 {
		tool = tool[i+2:]
	}
	switch tool {
	case "task_take", "task_update", "task_done", "task_new":
		return true
	case "bash":
		for _, k := range []string{"input", "args", "arguments"} {
			if in, ok := data[k].(map[string]any); ok {
				if cmd, _ := in["command"].(string); taskWrite.MatchString(cmd) {
					return true
				}
			}
		}
	}
	return false
}
