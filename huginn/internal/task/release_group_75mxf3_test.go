package task

import (
	"reflect"
	"strings"
	"testing"
)

// releaseDoc is a task file: state, done_release (may be empty), Notes and,
// when asked, one open question to jhf.
func releaseDoc(id, state, doneRelease, notes string, asked bool) []byte {
	fm := "---\nid: \"" + id + "\"\ntitle: \"T " + id + "\"\nstate: \"" + state + "\"\n"
	if state == "doing" {
		fm += "stage: \"active\"\n"
	}
	if doneRelease != "" {
		fm += "done_release: \"" + doneRelease + "\"\n"
	}
	fm += "type: \"feature\"\npriority: \"high\"\nlabels: []\nassignee: [\"robin\"]\ncreated: \"2026-12-23\"\nupdated: \"2026-12-23\"\n---\n\n"
	body := "## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [ ] Jørgen confirms\n\n## Notes\n" + notes + "\n"
	if asked {
		body += "## " + QuestionsSection + "\n" + questionHeadAt("2026-12-23T10:00", 1, "crab", "jhf", 1, "") + "\n  does it work?\n\n"
	}
	return []byte(fm + body + "## History\n- 2026-12-23T09:00 todo/ready -> doing/active (take)\n")
}

// 75mxf3 check 7: a task is in every release its done_release or a
// "shipped in" note names, read from the file alone; the newest is the last
// note's (done_release first when no note names it).
func TestReleasesOfTaskFromFile(t *testing.T) {
	cases := []struct {
		name, state, done, notes string
		want                     []string
	}{
		{"open, shipped once", "doing", "", "shipped in v1 (aaaaaaa)\n", []string{"v1"}},
		{"open, shipped in two", "doing", "", "shipped in v1 (aaaaaaa)\nshipped in v2 (bbbbbbb)\n", []string{"v1", "v2"}},
		{"done in v1, shipped again in v2", "done", "v1", "shipped in v1 (aaaaaaa)\nshipped in v2 (bbbbbbb)\n", []string{"v1", "v2"}},
		{"done_release without a note", "done", "v1", "", []string{"v1"}},
		{"done_release and a later note only", "done", "v1", "shipped in v2 (bbbbbbb)\n", []string{"v1", "v2"}},
		{"the same tag twice", "doing", "", "shipped in v1 (aaaaaaa)\nshipped in v1 (bbbbbbb)\n", []string{"v1"}},
		{"not shipped", "doing", "", "landed aaaaaaa on main 2026-12-23: x\n", nil},
	}
	for _, c := range cases {
		d := Parse("0k.rel001.t.md", releaseDoc("rel001", c.state, c.done, c.notes, false))
		if !reflect.DeepEqual(d.Task.Releases, c.want) {
			t.Errorf("%s: Releases = %v, want %v", c.name, d.Task.Releases, c.want)
		}
	}
}

// 75mxf3 check 7 (crab change 1): a task in two releases is a member of
// both, its open question counts only under the newest; a done one is a
// member of its done_release release too. The groups list newest first.
func TestReleaseGroupsMembership(t *testing.T) {
	open := Parse("0k.opn001.t.md", releaseDoc("opn001", "doing", "", "shipped in v0.9.0 (aaaaaaa)\nshipped in v0.10.0 (bbbbbbb)\n", true)).Task
	done := Parse("0k.don001.t.md", releaseDoc("don001", "done", "v0.9.0", "shipped in v0.9.0 (aaaaaaa)\n", false)).Task
	none := Parse("0k.non001.t.md", releaseDoc("non001", "doing", "", "", true)).Task
	gs := ReleaseGroups([]Task{none, done, open})
	var tags []string
	members := map[string][]string{}
	for _, g := range gs {
		tags = append(tags, g.Tag)
		for _, m := range g.Members {
			members[g.Tag] = append(members[g.Tag], m.ID)
		}
	}
	if want := []string{"v0.10.0", "v0.9.0"}; !reflect.DeepEqual(tags, want) {
		t.Fatalf("tags = %v, want %v (newest first, numeric)", tags, want)
	}
	if got := strings.Join(members["v0.9.0"], ","); got != "don001,opn001" && got != "opn001,don001" {
		t.Errorf("v0.9.0 members = %q, want both tasks", got)
	}
	if got := strings.Join(members["v0.10.0"], ","); got != "opn001" {
		t.Errorf("v0.10.0 members = %q, want opn001", got)
	}
	if n := len(ReleaseAsked(open, "v0.10.0")); n != 1 {
		t.Errorf("open question under the newest release: %d, want 1", n)
	}
	if n := len(ReleaseAsked(open, "v0.9.0")); n != 0 {
		t.Errorf("open question under the older release: %d, want 0 (shown once)", n)
	}
	if n := len(ReleaseAsked(none, "v0.10.0")); n != 0 {
		t.Errorf("a task in no release is asked under none: %d", n)
	}
}
