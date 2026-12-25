package cli

import (
	"strings"
	"testing"
)

// denseQuestion is what the picture of 88zt0k showed: one line over 400
// characters with the options inside the sentence, no Markdown.
var denseQuestion = "Should the nightly run on the Mac or on yarlung? " + strings.Repeat("The Mac is always on but shared with the owner's own work, and yarlung is quiet but its timer fails when nobody logs in. ", 3) +
	"(a) the Mac, because it is always on, (b) yarlung, because it is quiet. I recommend (b) once the timer has a login."

// 88zt0k check 1: a dense question to a person is refused, nothing is
// saved, the text names the rule, and the last line is the fix: the
// heredoc command. The example above it, pasted whole, is taken and saved.
func TestDenseQuestionToAPersonIsRefusedWithTheHeredocFix(t *testing.T) {
	t.Parallel()
	a, id := personBoard(t)
	before := taskFile(t, a, id)
	code, out := runText(a, "ask", id, "--to", "jhf", denseQuestion, "--as", "rabbit")
	if code != 2 {
		t.Fatalf("a dense question to jhf: exit %d, want 2\n%s", code, out)
	}
	if after := taskFile(t, a, id); after != before {
		t.Fatalf("the refused ask wrote the task:\n%s", after)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	last := lines[len(lines)-1]
	wantLast := "fix: lay it out as above and ask with: hug task ask " + id + " --to jhf - <<'Q'"
	if last != wantLast {
		t.Fatalf("last line:\n%s\nwant:\n%s\nfull output:\n%s", last, wantLast, out)
	}
	if !strings.Contains(out, "400") {
		t.Fatalf("the refusal does not name the limit:\n%s", out)
	}
	// The example: from the line that opens the heredoc to its Q.
	opens := "hug task ask " + id + " --to jhf - <<'Q'"
	var body []string
	in := false
	for _, l := range lines[:len(lines)-1] {
		switch {
		case !in && l == opens:
			in = true
		case in && l == "Q":
			in = false
			l = "\x00done"
		case in:
			body = append(body, l)
		}
		if l == "\x00done" {
			break
		}
	}
	if len(body) == 0 {
		t.Fatalf("no example %q ... Q above the fix:\n%s", opens, out)
	}
	example := strings.Join(body, "\n") + "\n"
	for _, want := range []string{"```", "- **(a)** ", "- **(b)** "} {
		if !strings.Contains(example, want) {
			t.Errorf("the example lacks %q:\n%s", want, example)
		}
	}
	a.In = strings.NewReader(example)
	if code, out := runText(a, "ask", id, "--to", "jhf", "-", "--as", "rabbit"); code != 0 {
		t.Fatalf("the example pasted whole is refused: exit %d\n%s", code, out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, "  - **(a)** ") || !strings.Contains(f, `stage: "asked"`) {
		t.Fatalf("the example was not saved as written:\n%s", f)
	}
}

// 88zt0k check 2: the same question laid out, by heredoc, is saved as
// written: backticks, dollar signs, bold and list lines kept. To an agent
// the dense one is taken, as before. A line over 400 inside a code block
// is no dense block.
func TestLaidOutQuestionIsSavedAsWrittenAndAgentsAreNotRefused(t *testing.T) {
	t.Parallel()
	a, id := personBoard(t)
	laid := "Which runner starts the nightly?\n\n```\ncron: 30 21 * * * $HOME/bin/nightly `date`\n```\n\n- **(a)** the Mac, always on\n- **(b)** yarlung, quiet\n\nI recommend **(b)**: `$(hostname)` is stable there.\n"
	a.In = strings.NewReader(laid)
	execute(t, a, "ask", id, "--to", "jhf", "-", "--as", "rabbit")
	f := taskFile(t, a, id)
	for _, l := range strings.Split(strings.TrimRight(laid, "\n"), "\n") {
		if l != "" && !strings.Contains(f, "  "+l+"\n") {
			t.Errorf("the file lacks the line %q as written:\n%s", l, f)
		}
	}
	execute(t, a, "resume", id)
	// A long line inside a code block is not a dense paragraph.
	a.In = strings.NewReader("What does this print?\n\n```\n" + strings.Repeat("x", 500) + "\n```\n")
	execute(t, a, "ask", id, "--to", "jhf", "-", "--as", "rabbit")
	execute(t, a, "resume", id)
	// To an agent: taken, however dense.
	execute(t, a, "ask", id, "--to", "rabbit", denseQuestion, "--as", "rabbit")
	if f := taskFile(t, a, id); !strings.Contains(f, `asked_for: "rabbit"`) {
		t.Fatalf("the dense question to an agent was not taken:\n%s", f)
	}
}

// 88zt0k: design --for a person is held to the same rule, reads "-" from
// stdin, and its refusal ends in the design command.
func TestDenseDesignQuestionToAPersonIsRefused(t *testing.T) {
	t.Parallel()
	a, _ := personBoard(t)
	id := execute(t, a, "new", "Design me", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one")["task"].(Reply)["id"].(string)
	code, out := runText(a, "design", id, denseQuestion, "--for", "jhf", "--as", "rabbit")
	want := "fix: lay it out as above and ask with: hug task design " + id + " --for jhf - <<'Q'\n"
	if code != 2 || !strings.HasSuffix(out, want) {
		t.Fatalf("design --for jhf, dense: exit %d, want 2 ending in %q:\n%s", code, want, out)
	}
	a.In = strings.NewReader("Which layout?\n\n- **(a)** one\n- **(b)** two\n")
	if code, out := runText(a, "design", id, "-", "--for", "jhf", "--as", "rabbit"); code != 0 {
		t.Fatalf("design --for jhf - on stdin: exit %d\n%s", code, out)
	}
}

// 88zt0k review 1: the fix's opening command keeps what the asker gave
// (--check, --show, --after, --top for ask; --show for design), in the
// refusal's last line and in the example above it.
func TestDenseRefusalKeepsTheFlagsTheAskerGave(t *testing.T) {
	t.Parallel()
	a, id := personBoard(t)
	code, out := runText(a, "ask", id, "--to", "jhf", "--check", "3", "--show", "pic.png", "--after", "2099-01-01", "--top", denseQuestion, "--as", "rabbit")
	opens := "hug task ask " + id + " --to jhf --check 3 --show pic.png --after 2099-01-01 --top - <<'Q'"
	if code != 2 || !strings.HasSuffix(out, "fix: lay it out as above and ask with: "+opens+"\n") || strings.Count(out, opens) != 2 {
		t.Fatalf("exit %d, want 2 with %q in the example and the fix:\n%s", code, opens, out)
	}
	d := execute(t, a, "new", "Design me", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one")["task"].(Reply)["id"].(string)
	_, out = runText(a, "design", d, denseQuestion, "--for", "jhf", "--show", "my pic.png", "--as", "rabbit")
	if want := "hug task design " + d + " --for jhf --show 'my pic.png' - <<'Q'"; strings.Count(out, want) != 2 {
		t.Fatalf("design: want %q twice:\n%s", want, out)
	}
}

// 88zt0k review 4: ~~~ is a fence too: a long line in it is code.
func TestTildeFenceIsCodeToo(t *testing.T) {
	t.Parallel()
	if n, _ := denseLine("What?\n\n~~~\n" + strings.Repeat("x", 500) + "\n~~~\n"); n != 0 {
		t.Fatalf("a long line inside ~~~ is dense (%d)", n)
	}
	if n, _ := denseLine("What?\n\n~~~\ncode\n~~~\n" + strings.Repeat("x", 500)); n == 0 {
		t.Fatal("a long line after the ~~~ block is not dense")
	}
}

// 88zt0k review (last item): design ID - without --for never saves a bare
// dash: it reads stdin, and an empty stdin is refused.
func TestDesignDashWithoutForReadsStdin(t *testing.T) {
	t.Parallel()
	a, _ := personBoard(t)
	d := execute(t, a, "new", "Design me", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one")["task"].(Reply)["id"].(string)
	a.In = strings.NewReader("")
	code, out := runText(a, "design", d, "-", "--as", "rabbit")
	if f := taskFile(t, a, d); code == 0 || strings.Contains(f, "design_question: \"-\"") {
		t.Fatalf("empty stdin: exit %d\n%s\n%s", code, out, f)
	}
	a.In = strings.NewReader("Which layout?\n")
	runText(a, "design", d, "-", "--as", "rabbit")
	if f := taskFile(t, a, d); strings.Contains(f, "design_question: \"-\"") {
		t.Fatalf("a bare dash was saved:\n%s", f)
	}
}
