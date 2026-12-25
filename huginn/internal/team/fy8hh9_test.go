package team

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fy8hh9: the texts hug ships name the owner of the board they are composed
// for, filled from hug.toml [people], never a person built into hug.
func repoWithPeople(t *testing.T, r *rig, toml string) {
	t.Helper()
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	os.WriteFile(filepath.Join(repo, "hug.toml"), []byte(toml), 0o644)
	r.c.Cwd = repo
}

func TestBuiltInTextsNameTheBoardsOwner(t *testing.T) {
	const co = "[board]\ncoordinator = \"otter\"\n"
	for _, tc := range []struct{ name, toml, want string }{
		{"one person with a long name", co + "[people.mia]\nname = \"Mia Holt\"\nemail = [\"mia@example.org\"]\n", "talks to Mia Holt, who owns the board"},
		{"one person, short name only", co + "[people.mia]\nemail = [\"mia@example.org\"]\n", "talks to mia, who owns the board"},
		{"two people", co + "[people.mia]\nname = \"Mia Holt\"\n[people.sam]\nname = \"Sam Roe\"\n", "talks to Mia Holt and Sam Roe, who own the board"},
		{"none", co, "talks to the owner, who owns the board"},
		{"no hug.toml", "", "talks to the owner, who owns the board"},
	} {
		r := newRig(t)
		repoWithPeople(t, r, tc.toml)
		for _, role := range []string{"engineer", "architect", "mechanic"} {
			common, text, err := r.c.texts(role)
			if err != nil {
				t.Fatal(err)
			}
			all := common + text
			for _, bad := range []string{"Jørgen", "jhf", "{owner}", "{Owner}"} {
				if strings.Contains(all, bad) {
					t.Errorf("%s, %s: the composed text holds %q", tc.name, role, bad)
				}
			}
			if !strings.Contains(common, tc.want) {
				t.Errorf("%s, %s: common lacks %q:\n%s", tc.name, role, tc.want, common)
			}
		}
	}
}

// A shipped text never names a person of hug's own board.
func TestShippedTextsNameNoPerson(t *testing.T) {
	names := []string{"Jørgen", "jhf", "Fjeld", "jorgen"}
	for name, text := range map[string]string{"common": defaultCommon, "engineer": defaultText("engineer"), "architect": defaultText("architect"), "mechanic": defaultText("mechanic")} {
		for _, n := range names {
			if strings.Contains(text, n) {
				t.Errorf("the shipped %s text names %q: use {owner} or 'the owner'", name, n)
			}
		}
	}
}
