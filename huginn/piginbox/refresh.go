package piginbox

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

// What a finished tool call asks of the widget (takvrv).
type Refresh int

const (
	RefreshNone    Refresh = iota // nothing changed: no redraw, no hug call
	RefreshContext                // only the context use is old: redraw with the rows already read
	RefreshTask                   // the task may have changed: read the rows again
)

// ContextEvery is the oldest the context use on the widget may be in a
// running turn, when a tool call finishes.
const ContextEvery = 30 * time.Second

// RefreshPolicy decides at each finished tool call whether the widget is
// redrawn (takvrv): a call that may have changed the task reads the rows
// again; otherwise only a context use older than ContextEvery is redrawn,
// with the rows already read. Never on every call, and no hug call when
// nothing changed. Used from event handlers, which pig runs one at a time.
type RefreshPolicy struct {
	mu   sync.Mutex
	last time.Time
}

// Drawn records that the widget was drawn at now (load, agent start, agent end).
func (p *RefreshPolicy) Drawn(now time.Time) {
	p.mu.Lock()
	p.last = now
	p.mu.Unlock()
}

// taskWrite matches hug task commands that write a task, in a bash command.
var taskWrite = regexp.MustCompile(`\bhug\s+task\s+(take|set|check|strike|note|done|drop|wait|resume|new|dep|detach|design|review|ask|answer|request|resolve|release|promote|move)\b`)

// AfterTool is the answer for the tool_result event data at now; it counts
// as a draw when it asks for one.
func (p *RefreshPolicy) AfterTool(data map[string]any, now time.Time) Refresh {
	p.mu.Lock()
	defer p.mu.Unlock()
	r := RefreshNone
	switch {
	case writesTask(data):
		r = RefreshTask
	case now.Sub(p.last) >= ContextEvery:
		r = RefreshContext
	}
	if r != RefreshNone {
		p.last = now
	}
	return r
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
