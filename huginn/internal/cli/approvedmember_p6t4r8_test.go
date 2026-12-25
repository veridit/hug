package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// p6t4r8: the one decision, from the task and the board, read three ways:
// MemberLanding (the delivered text), done's refusal and the next: line.
func TestMemberApprovalSaysWhoLands(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	execute(t, f.a, "coordinator", "crab")
	x, _ := f.task("Approved", "x.txt", "x\n")
	w := "w" + x
	s, err := f.a.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.s.Get(x)
	if err != nil {
		t.Fatal(err)
	}
	if got := task.MemberLanding(d, s.r.Dir, w); got != "crab" {
		t.Fatalf("MemberLanding for the member %s = %q, want crab", w, got)
	}
	if got := task.MemberLanding(d, s.r.Dir, "crab"); got != "" {
		t.Fatalf("MemberLanding for the coordinator = %q, want \"\" (it lands it itself)", got)
	}
	if got := task.MemberLanding(d, s.r.Dir, "bystander"); got != "" {
		t.Fatalf("MemberLanding for one who does not hold the task = %q, want \"\"", got)
	}
	// done by the member: refused, and the fix is true for it.
	code, out := runText(f.a, "done", x, "--as", w)
	if code == 0 || !strings.Contains(out, "crab lands it; nothing is left for you on this task") || !strings.Contains(out, "fix: hug task next") || strings.Contains(out, "hug land") {
		t.Fatalf("member's done: exit %d, want a refusal naming crab with fix: hug task next and no hug land\n%s", code, out)
	}
	// the member's next: line on a write names neither done nor land.
	if r := execute(t, f.a, "note", x, "waiting", "--as", w); r["next"] != "hug task next" {
		t.Fatalf("member's next after the approval = %q, want hug task next", r["next"])
	}
}

// The coordinator, a board without one, and an approval already on main
// keep today's text.
func TestCoordinatorApprovalStillSaysHugLand(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	execute(t, f.a, "coordinator", "crab")
	x, _ := f.task("Approved", "x.txt", "x\n")
	code, out := runText(f.a, "done", x, "--as", "crab")
	if code == 0 || !strings.Contains(out, "fix: hug land "+x) {
		t.Fatalf("coordinator's done: exit %d, want 'fix: hug land %s'\n%s", code, x, out)
	}
	// A board without a coordinator: the member's refusal is today's.
	g := newLandFix(t, "")
	y, _ := g.task("Approved", "y.txt", "y\n")
	if code, out := runText(g.a, "done", y, "--as", "w"+y); code == 0 || !strings.Contains(out, "fix: hug land "+y) {
		t.Fatalf("no coordinator, member's done: exit %d, want 'fix: hug land %s'\n%s", code, y, out)
	}
	// Once on main, the member's done closes it.
	if code, out := g.land(y); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	z, _ := f.task("Landed", "z.txt", "z\n")
	if code, out := f.land(z); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	s, err := f.a.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.s.Get(z)
	if err != nil {
		t.Fatal(err)
	}
	if got := task.MemberLanding(d, s.r.Dir, "w"+z); got != "" {
		t.Fatalf("MemberLanding after the land = %q, want \"\"", got)
	}
}
