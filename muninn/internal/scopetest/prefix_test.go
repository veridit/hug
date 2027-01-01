package scopetest

import "testing"

// Two random short ids may begin alike ("y8z3" in CI run 53176972239): Prefix
// then grows until it names one memory.
func TestPrefixNamesOneMemoryWhenTwoIdsBeginAlike(t *testing.T) {
	f := New(t)
	a, b := f.Units["Alpha"], f.Units["Beta"]
	for _, x := range []struct {
		sid string
		id  int64
	}{{"y8z3aa", a.ID}, {"y8z3bb", b.ID}} {
		if _, err := f.App.DB.Exec(`UPDATE units SET sid=? WHERE id=?`, x.sid, x.id); err != nil {
			t.Fatal(err)
		}
	}
	if got := f.Prefix("y8z3aa"); got != "y8z3a" {
		t.Errorf("Prefix = %q, want y8z3a", got)
	}
	if u, err := f.App.DB.Resolve(f.Prefix("y8z3bb")); err != nil || u.ID != b.ID {
		t.Errorf("the prefix of y8z3bb gives %v, %v; want Beta", u.ID, err)
	}
	if _, err := f.App.DB.Resolve("y8z3"); err == nil {
		t.Error("y8z3 names two memories and was resolved")
	}
}
