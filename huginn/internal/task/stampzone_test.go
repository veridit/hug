package task

import (
	bstamp "github.com/veridit/hug/internal/stamp"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// ss51aj: a stamp on the board is one moment in every time zone. The writer
// says UTC with a Z to the minute; the one reader (ParseStamp) reads that,
// an offset, and the old zoneless minute in the zone the Mac has now.

var stampText = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d[Z+\-0-9:]*`)

func inZone(t *testing.T, name string) {
	t.Helper()
	t.Setenv("TZ", name)
}

// check 2: written at UTC-4, read at UTC+1 and at UTC, every stamp of the
// file (doing_since, review_since, question, answer, wait, History) is the
// same moment, and the text says so.
func TestStampsWrittenAtOneZoneAreTheSameMomentInEvery(t *testing.T) {
	inZone(t, "America/New_York")
	old := Now
	t.Cleanup(func() { Now = old })
	ny, _ := time.LoadLocation("America/New_York")
	Now = func() time.Time { return time.Date(2027, 1, 1, 14, 34, 0, 0, ny) } // 19:34Z
	s, id := newStore(t)
	if _, e := s.Take(id, "wolf"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(id, Question{What: "which?", For: "jhf"}, "wolf"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Answer(id, "this", "jhf"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Wait(id, "CI run 1", "wolf"); e != nil {
		t.Fatal(e)
	}
	d, e := s.Get(id)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(filepath.Join(s.Root, d.Task.Path))
	stamps := stampText.FindAllString(strings.ReplaceAll(string(b), "created: 2027-01-01", ""), -1)
	if len(stamps) < 6 {
		t.Fatalf("expected doing_since, question, answer, waiting_since and History stamps, found %d in:\n%s", len(stamps), b)
	}
	want := time.Date(2027, 1, 1, 19, 34, 0, 0, time.UTC)
	for _, zone := range []string{"Europe/Oslo", "UTC", "America/New_York"} {
		inZone(t, zone)
		for _, st := range stamps {
			at, ok := ParseStamp(st)
			if !ok || !at.Equal(want) {
				t.Errorf("read in %s, the stamp %q is %v (ok %v), want %v", zone, st, at, ok, want)
			}
		}
	}
	for _, st := range stamps {
		if !strings.HasSuffix(st, "Z") {
			t.Errorf("stamp %q has no Z", st)
		}
	}
}

// check 3: an old stamp without a zone reads as it does today, in the
// zone the reader has.
func TestOldZonelessStampReadsAsToday(t *testing.T) {
	for zone, want := range map[string]time.Time{
		"Europe/Oslo":      time.Date(2027, 1, 1, 19, 34, 0, 0, time.UTC),
		"America/New_York": time.Date(2027, 1, 2, 1, 34, 0, 0, time.UTC),
	} {
		inZone(t, zone)
		at, ok := ParseStamp("2027-01-01T20:34")
		if !ok || !at.Equal(want) {
			t.Errorf("zone %s: %v %v, want %v", zone, at, ok, want)
		}
	}
	inZone(t, "UTC")
	for _, s := range []string{"2027-01-01T19:34Z", "2027-01-01T20:34+01:00", "2027-01-01T19:34:00Z", `"2027-01-01T19:34Z"`} {
		if at, ok := ParseStamp(s); !ok || !at.Equal(time.Date(2027, 1, 1, 19, 34, 0, 0, time.UTC)) {
			t.Errorf("%s: %v %v", s, at, ok)
		}
	}
	if _, ok := ParseStamp("yesterday"); ok {
		t.Error("nonsense read as a stamp")
	}
}

// check 4: a process started in one zone reads the new zone when the Mac's
// changes (the link /etc/localtime, which Go reads once), and writes the
// same stamp either way.
func TestZoneFollowsTheMachineWhileTheProcessRuns(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no /etc/localtime link: Zone is time.Local there (CI run 53209768139)")
	}
	t.Setenv("TZ", "")
	dir := t.TempDir()
	link := filepath.Join(dir, "localtime")
	old := bstamp.LocaltimeLink
	bstamp.LocaltimeLink = link
	t.Cleanup(func() { bstamp.LocaltimeLink = old })
	point := func(zone string) {
		os.Remove(link)
		if e := os.Symlink("/var/db/timezone/zoneinfo/"+zone, link); e != nil {
			t.Fatal(e)
		}
	}
	point("America/New_York")
	if got := Zone().String(); got != "America/New_York" {
		t.Fatalf("zone %q, want America/New_York", got)
	}
	ny := StampLocal("2027-01-01T19:34Z")
	point("Europe/Oslo")
	if got := Zone().String(); got != "Europe/Oslo" {
		t.Fatalf("after the trip the zone is %q, want Europe/Oslo", got)
	}
	if oslo := StampLocal("2027-01-01T19:34Z"); ny != "2027-01-01 14:34" || oslo != "2027-01-01 20:34" {
		t.Fatalf("display at New York %q, at Oslo %q", ny, oslo)
	}
	at := time.Date(2027, 1, 1, 19, 34, 0, 0, time.UTC)
	old2 := Now
	t.Cleanup(func() { Now = old2 })
	Now = func() time.Time { return at }
	if got := stamp(); got != "2027-01-01T19:34Z" {
		t.Fatalf("stamp() = %q", got)
	}
	t.Setenv("TZ", "Asia/Tokyo") // TZ wins over the link
	if got := Zone().String(); got != "Asia/Tokyo" {
		t.Fatalf("TZ did not win: %q", got)
	}
}

// check 6: merging a side from a UTC machine with one from here keeps the
// order of the moments, not of the text: an old zoneless 14:30 in New York
// is 19:30Z, after a Z stamp of 18:30Z an hour earlier.
func TestMergeOrdersByMomentNotByText(t *testing.T) {
	inZone(t, "America/New_York")
	base := "---\nid: abcdef\ntitle: \"t\"\nstate: \"doing\"\ntype: feature\npriority: \"\"\nassignee: []\nlabels: []\nrank: \"h\"\ncreated: 2027-01-01\nupdated: 2027-01-01\n---\n\n## Goal\ng\n\n## Acceptance\n- [ ] one\n\n## Notes\n\n## History\n- 2027-01-01T17:00Z todo -> doing/active (take)\n"
	here := base + "- 2027-01-01T14:30 note from here\n"            // 19:30Z
	utc := base + "- 2027-01-01T18:30Z note from the UTC machine\n" // 18:30Z
	out, kept, err := MergeTask("x/abcdef.md", []byte(base), []byte(here), []byte(utc), MergeSide{Who: "a", At: "2027-01-01T19:40Z", Subject: "s"})
	if err != nil || len(kept) != 0 {
		t.Fatalf("merge: %v %v", err, kept)
	}
	i, j := strings.Index(string(out), "note from the UTC machine"), strings.Index(string(out), "note from here")
	if i < 0 || j < 0 || i > j {
		t.Fatalf("the 18:30Z line must come before the 19:30Z one:\n%s", out)
	}
}

// ruling 3: where two stamps are compared as text, the moments are compared:
// a zoneless and a Z stamp an hour apart (New York, 14:30 = 19:30Z and 18:30Z).
func TestTakenAtOrdersByMomentWithOldAndNewStamps(t *testing.T) {
	inZone(t, "America/New_York")
	hist := func(stamp string) []string {
		return []string{"- " + stamp + " todo -> doing/active (take)"}
	}
	var old, newer Task
	readWaiting(&old, hist("2027-01-01T14:30")) // 19:30Z
	readWaiting(&newer, hist("2027-01-01T18:30Z"))
	if old.TakenAt == "" || newer.TakenAt == "" {
		t.Fatalf("a take line was not read: %q %q", old.TakenAt, newer.TakenAt)
	}
	if !(StampCmp(newer.TakenAt, old.TakenAt) < 0) {
		t.Fatalf("18:30Z must sort before 19:30Z: %q vs %q", newer.TakenAt, old.TakenAt)
	}
}

// ss51aj: a time shown in a line is in the zone of the machine now, not the
// zone the process started in.
func TestHandoverLineShowsTheZoneOfTheMachine(t *testing.T) {
	seen := time.Date(2027, 1, 1, 19, 34, 0, 0, time.UTC)
	for zone, want := range map[string]string{"America/New_York": "14:34", "Europe/Oslo": "20:34"} {
		t.Setenv("TZ", zone)
		if got := (Handover{From: "a", To: "b", Seen: seen}).Line(); !strings.Contains(got, "2027-01-01 "+want+")") {
			t.Errorf("%s: %q lacks %s", zone, got, want)
		}
	}
}

// What the cache keeps must not depend on the zone of the process that parsed
// the file (CI run 53209768139: TestSchemaFingerprint differed between the
// zone here and UTC): readWaiting stores the stamps as written.
func TestReadWaitingDoesNotDependOnTheZone(t *testing.T) {
	read := func(zone string) Task {
		t.Setenv("TZ", zone)
		tk := Task{Created: "2027-01-01"}
		readWaiting(&tk, []string{"- 2027-01-01T14:30 todo -> doing/active (take)", "- 2027-01-02T09:00Z doing -> todo/ready (give back)"})
		return tk
	}
	a, b := read("Europe/Oslo"), read("America/New_York")
	if a.WaitSince != b.WaitSince || a.TakenAt != b.TakenAt || a.TakenWaited != b.TakenWaited {
		t.Errorf("Oslo %q %q %d, New York %q %q %d", a.WaitSince, a.TakenAt, a.TakenWaited, b.WaitSince, b.TakenAt, b.TakenWaited)
	}
}
