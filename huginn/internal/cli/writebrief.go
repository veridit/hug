package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// A write says what it changed, not the whole task (7df33r). Jørgen, after
// hug task set bkeg94 --budget 15: the 52 KB task came back whole, with the
// one line that mattered near the end. set, note, check, ask, answer, strike,
// dep and move reply with a short task (briefTask) and one line per change;
// hug task show ID is the whole task.
var briefWrites = map[string]bool{"set": true, "note": true, "check": true, "ask": true,
	"answer": true, "strike": true, "dep": true, "move": true}

// briefKeys are the fields of a task a write's reply keeps: who it is and
// where it stands (review: who reviews it). recordTouch reads id and stage (touch.go). The text of the
// task, its checks, questions and history are left out, so the reply does not
// grow with the task.
var briefKeys = []string{"id", "slug", "title", "state", "type", "priority", "stage", "labels",
	"assignee", "model", "parent", "budget", "progress", "path", "rank", "created", "updated",
	"aliases", "dependencies", "wait_since", "review"}

// briefTask is the short form of a task's JSON.
func briefTask(full Reply) Reply {
	out := Reply{}
	for _, k := range briefKeys {
		if v, ok := full[k]; ok {
			out[k] = v
		}
	}
	return out
}

// isBrief says whether a reply's task is the short form: the full one always
// holds its checks.
func isBrief(t Reply) bool {
	_, full := t["acceptance"]
	return !full
}

// briefWrite shortens the reply of a write to one task and, where the command
// said nothing of what it changed, says it on a line of "wrote".
func briefWrite(reply Reply, cmd string, f flags, r task.Result, noteText string) {
	full, ok := reply["task"].(Reply)
	if !ok || !briefWrites[cmd] || isBrief(full) {
		return
	}
	reply["task"] = briefTask(full)
	if _, has := reply["wrote"]; has {
		return
	}
	if msg, _ := reply["message"].(string); msg != "" {
		return
	}
	if line := wroteLine(cmd, f, r, noteText); line != "" {
		if !r.Changed {
			line = "unchanged: " + line
		}
		reply["wrote"] = []string{line}
	}
}

// wroteLine is what one write changed, for the commands whose own reply does
// not say it (set and check do).
func wroteLine(cmd string, f flags, r task.Result, noteText string) string {
	t := r.Task
	switch cmd {
	case "note":
		if noteText == "" {
			return ""
		}
		return fmt.Sprintf("noted: %s (%d bytes)", clip(oneLineText(noteText), 100), len(noteText))
	case "ask":
		if f.has("withdraw") {
			return "question " + strings.TrimSpace(f.get("withdraw")) + " withdrawn"
		}
		for i := len(t.Questions) - 1; i >= 0; i-- {
			if q := t.Questions[i]; q.Open() {
				return fmt.Sprintf("question %d to %s: %s", q.N, q.To, clip(oneLineText(q.Text), 120))
			}
		}
	case "answer":
		text := ""
		if len(f.args) > 0 {
			text = strings.TrimSpace(f.args[len(f.args)-1])
		}
		for i := len(t.Questions) - 1; i >= 0; i-- {
			if q := t.Questions[i]; q.Answer != nil && strings.TrimSpace(q.Answer.Text) == text {
				return fmt.Sprintf("answered question %d: %s", q.N, clip(oneLineText(q.Answer.Text), 120))
			}
		}
		return "answered: " + clip(oneLineText(text), 120)
	case "strike":
		n, _ := strconv.Atoi(firstOf(f.args, 1))
		item := ""
		if n >= 1 && n <= len(t.Acceptance) {
			item = ": " + clip(oneLineText(t.Acceptance[n-1].Text), 60)
		}
		if f.has("undo") {
			return fmt.Sprintf("restored check %d%s", n, item)
		}
		return fmt.Sprintf("struck check %d%s (not relevant: %s)", n, item, clip(oneLineText(f.get("reason")), 80))
	case "dep":
		var parts []string
		for _, x := range f.values["add"] {
			parts = append(parts, "depends on "+x)
		}
		for _, x := range f.values["remove"] {
			parts = append(parts, "no longer depends on "+x)
		}
		return strings.Join(parts, "; ")
	case "move":
		switch {
		case f.has("top"):
			return "moved " + t.ID + " to the top"
		case f.has("before"):
			return "moved " + t.ID + " before " + f.get("before")
		case f.has("after"):
			return "moved " + t.ID + " after " + f.get("after")
		}
	}
	return ""
}

func firstOf(xs []string, i int) string {
	if i < len(xs) {
		return xs[i]
	}
	return ""
}
