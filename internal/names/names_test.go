package names

import (
	"math/rand"
	"regexp"
	"strings"
	"testing"
	"time"
)

var word = regexp.MustCompile(`^[a-z]+$`)

// syllables counts vowel groups, with a silent final e: a heuristic that is
// exact enough to catch a four-syllable name.
func syllables(w string) int {
	n, prev := 0, false
	for _, r := range w {
		v := strings.ContainsRune("aeiouy", r)
		if v && !prev {
			n++
		}
		prev = v
	}
	if strings.HasSuffix(w, "e") && !strings.HasSuffix(w, "le") && n > 1 {
		n--
	}
	return n
}

func TestEveryNameIsOneEasyWord(t *testing.T) {
	if len(List) < 60 {
		t.Fatalf("only %d names; the board needs room for 30 days of members", len(List))
	}
	for _, n := range List {
		if !word.MatchString(n) {
			t.Errorf("%q: not one lowercase word with no digit, space or hyphen", n)
		}
		if s := syllables(n); s > 3 {
			t.Errorf("%q: %d syllables, at most 3", n, s)
		}
	}
}

func TestNoAppHarnessModelOrMemberNames(t *testing.T) {
	banned := []string{"pig", "pi", "jcode", "hug", "huginn", "muninn", "claude", "codex", "gemini", "bug", "bird", "sauropod", "maple", "harbor", "rose", "cactus", "mushroom"}
	in := map[string]bool{}
	for _, n := range List {
		in[n] = true
	}
	for _, b := range banned {
		if in[b] {
			t.Errorf("%q must not be a member name", b)
		}
	}
}

func TestNoTwoNamesSoundAlike(t *testing.T) {
	seen := map[string]string{}
	for _, n := range List {
		if o, ok := seen[n]; ok {
			t.Errorf("%q listed twice (%s)", n, o)
		}
		seen[n] = n
	}
	// Alike by ending: two names that share their last three letters
	// (monkey/turkey, skunk/chipmunk, cat/bat) are heard as one.
	end := map[string]string{}
	for _, n := range List {
		e := n
		if len(e) > 3 {
			e = e[len(e)-3:]
		}
		if o, ok := end[e]; ok {
			t.Errorf("%q and %q end alike (%q)", o, n, e)
		}
		end[e] = n
	}
}

func TestPickSkipsHeldAndNeverSuffixes(t *testing.T) {
	held := map[string]bool{}
	for _, n := range List[:len(List)-1] {
		held[n] = true
	}
	now := time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)
	got, err := Pick(held, nil, now, rand.New(rand.NewSource(1)))
	if err != nil || got != List[len(List)-1] {
		t.Fatalf("Pick with one name free = %q, %v; want %q", got, err, List[len(List)-1])
	}
	for i := int64(0); i < 50; i++ {
		got, err := Pick(map[string]bool{"otter": true}, nil, now, rand.New(rand.NewSource(i)))
		if err != nil || got == "otter" {
			t.Fatalf("Pick = %q, %v; must not return a held name", got, err)
		}
	}
}

func TestPickWhenAllHeldRefusesWithFix(t *testing.T) {
	held := map[string]bool{}
	for _, n := range List {
		held[n] = true
	}
	got, err := Pick(held, nil, time.Now(), rand.New(rand.NewSource(1)))
	if err == nil {
		t.Fatalf("Pick = %q with every name held; want an error, never a digit suffix", got)
	}
	if !strings.Contains(err.Error(), "\nfix: ") || !strings.Contains(err.Error(), "held by a live member or an unfinished task") {
		t.Errorf("error %q has no fix: line or does not say every name is held", err)
	}
}

// je6dqa (crab): a plain session's name is not within one edit of a live name.
func TestAlike(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"owl", "owls", true}, {"tern", "term", true}, {"kite", "kit", true}, {"fox", "fox", true}, {"owl", "wolf", false}, {"heron", "robin", false}, {"cat", "bat", true}} {
		if got := Alike(c.a, c.b); got != c.want {
			t.Errorf("Alike(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestPickNearSetsAsideSoundAlikes(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	// Every name but "kite" and "kit"-like ones is held: kite's neighbours are none on the list, so only
	// a name one edit from a held name is set aside.
	held := map[string]bool{"kite": true}
	for i := 0; i < 200; i++ {
		got, err := PickNear(held, nil, time.Time{}, rnd)
		if err != nil || got == "" || got == "kite" || Alike(got, "kite") {
			t.Fatalf("PickNear with kite held = %q, %v", got, err)
		}
	}
	// When setting them aside leaves none, the pick still works: only the
	// names alike to a held one remain.
	all := map[string]bool{}
	for _, n := range List {
		all[n] = true
	}
	delete(all, "tern")
	all["term"] = true // not on the list: no effect
	if got, err := PickNear(all, nil, time.Time{}, rnd); err != nil || got != "tern" {
		t.Fatalf("the last free name is %q, %v, want tern", got, err)
	}
	// Refuses only when every name is held.
	all["tern"] = true
	if _, err := PickNear(all, nil, time.Time{}, rnd); err == nil {
		t.Fatal("every name held: want a refusal")
	}
}

// The same seed picks the same name: a session's id gives its name back.
func TestPickNearIsDeterministicPerSeed(t *testing.T) {
	a, _ := PickNear(map[string]bool{}, nil, time.Time{}, rand.New(rand.NewSource(42)))
	b, _ := PickNear(map[string]bool{}, nil, time.Time{}, rand.New(rand.NewSource(42)))
	if a == "" || a != b {
		t.Fatalf("seed 42 picked %q then %q", a, b)
	}
}
