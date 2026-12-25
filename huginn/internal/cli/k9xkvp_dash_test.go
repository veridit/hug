package cli

import (
	"slices"
	"strings"
	"testing"
)

// k9xkvp 3: a free-text argument or flag that is exactly "-" in a command
// that does not read stdin is refused in one place, whatever it is called,
// and nothing is saved. dashTable has every command: its args with a "-" in
// a text slot, or none when the command has no free text.
var dashTable = map[string][]string{
	"new":    {"new", "-", "--goal", "g"},
	"done":   {"done", "{id}", "--reflect", "-", "--as", "sheep"},
	"strike": {"strike", "{id}", "1", "--reason", "-", "--as", "sheep"},
	"review": {"review", "{id}", "--by", "-", "--as", "sheep"},
	"drop":   {"drop", "{id}", "-"},
	"set":    {"set", "{id}", "--goal", "-"},
	"take":   {"take", "{id}", "--reason", "-", "--as", "sheep"},
	"search": {"search", "-"},
	"dep":    {"dep", "{id}", "--add", "-"},
	// the commands that read stdin: "-" is theirs
	"answer":  nil,
	"ask":     nil,
	"check":   nil,
	"design":  nil,
	"note":    nil,
	"request": nil,
	"resolve": nil,
	"wait":    nil,
	// no free text: a "-" is not a text argument of theirs
	"setup":       nil,
	"init":        nil,
	"ls":          nil,
	"show":        nil,
	"edit":        nil,
	"move":        nil,
	"promote":     nil,
	"resume":      nil,
	"requests":    nil,
	"coordinator": nil,
	"memory":      nil,
	"plan":        nil,
	"next":        nil,
	"rebalance":   nil,
	"types":       nil,
	"states":      nil,
	"people":      nil,
	"tags":        nil,
	"models":      nil,
	"lint":        nil,
	"sync":        nil,
	"deduce":      nil,
	"land":        nil,
	"import":      nil,
	"board":       nil,
	"tui":         nil,
	"mcp":         nil,
	"install":     nil,
	"uninstall":   nil,
	"upgrade":     nil,
	"attach":      nil,
	"defects":     nil,
	"detach":      nil,
	"file":        nil,
	"reflections": nil,
	"help":        nil,
}

func TestEveryCommandIsInTheDashTable(t *testing.T) {
	t.Parallel()
	for _, c := range Commands {
		if _, ok := dashTable[c]; !ok {
			t.Errorf("hug task %s is not in dashTable (k9xkvp_dash_test.go): add one free-text argument with a \"-\", or nil when it has no free text", c)
		}
	}
	for c := range dashTable {
		if !slices.Contains(Commands, c) {
			t.Errorf("dashTable has %q, which is no command", c)
		}
	}
	for _, c := range readsStdin {
		if dashTable[c] != nil {
			t.Errorf("%s reads stdin but has a refusal row", c)
		}
	}
}

func TestDashInACommandThatDoesNotReadStdinIsRefusedAndSavesNothing(t *testing.T) {
	t.Parallel()
	for cmd, args := range dashTable {
		if args == nil {
			continue
		}
		a := boardApp(t)
		id := newTicket(t, a, "Dash")
		execute(t, a, "take", id, "--as", "sheep", "--model", "m")
		before := taskFile(t, a, id)
		args = slices.Clone(args)
		for i := range args {
			if args[i] == "{id}" {
				args[i] = id
			}
		}
		a.In = strings.NewReader("TEXT FROM STDIN\n")
		code, out := runText(a, args...)
		if code != 2 || !strings.Contains(out, "hug task "+cmd+" does not read - from stdin") || !strings.Contains(out, "fix: ") {
			t.Errorf("hug task %v: exit %d, want the refusal with a fix:\n%s", args, code, out)
		}
		if after := taskFile(t, a, id); after != before {
			t.Errorf("hug task %s changed the task although it refused:\n%s", cmd, after)
		}
	}
}

// The flags of the commands that read stdin: a "-" there is refused too; only
// the text argument and note's --handover read stdin. Built from
// allowedFlags, so a flag added later is covered by itself.
func TestDashAsAFlagValueOfAStdinCommandIsRefused(t *testing.T) {
	t.Parallel()
	for _, cmd := range readsStdin {
		for _, flag := range strings.Fields(allowedFlags[cmd]) {
			if slices.Contains(boolFlags, flag) || cmd == "note" && flag == "handover" {
				continue
			}
			a := boardApp(t)
			id := newTicket(t, a, "Dash")
			before := taskFile(t, a, id)
			a.In = strings.NewReader("TEXT FROM STDIN\n")
			code, out := runText(a, cmd, id, "--"+flag, "-")
			if code != 2 || !strings.Contains(out, "hug task "+cmd+" does not read - from stdin") || !strings.Contains(out, "fix: ") {
				t.Errorf("hug task %s %s --%s -: exit %d, want the refusal:\n%s", cmd, id, flag, code, out)
			}
			if after := taskFile(t, a, id); after != before {
				t.Errorf("hug task %s --%s - changed the task", cmd, flag)
			}
		}
	}
}

func TestHandoverDashReadsStdinAndRefusesEmpty(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Hand")
	execute(t, a, "take", id, "--as", "sheep", "--model", "m")
	before := taskFile(t, a, id)
	a.In = strings.NewReader(" \n")
	if code, out := runText(a, "note", id, "--handover", "-", "--as", "sheep"); code != 2 || !strings.Contains(out, "fix: ") {
		t.Errorf("empty stdin: exit %d\n%s", code, out)
	}
	if after := taskFile(t, a, id); after != before {
		t.Errorf("a refused handover wrote something:\n%s", after)
	}
	a.In = strings.NewReader("state: x `y`\nnext: z\n")
	execute(t, a, "note", id, "--handover", "-", "--as", "sheep")
	if f := taskFile(t, a, id); !strings.Contains(f, "handover: state: x `y`") || strings.Contains(f, "handover: -") {
		t.Errorf("the handover lost its text:\n%s", f)
	}
}
