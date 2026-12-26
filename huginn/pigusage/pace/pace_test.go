package pace

import (
	"math"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

func win(used, elapsed float64, length time.Duration) Window {
	left := time.Duration(float64(length) * (1 - elapsed/100))
	return Window{Used: used, Reset: now.Add(left), Length: length}
}

func TestJudge(t *testing.T) {
	week := 7 * 24 * time.Hour
	for _, c := range []struct {
		name          string
		used, elapsed float64
		length        time.Duration
		want          Verdict
	}{
		{"80% used at 80% time is ok", 80, 80, week, OnPace},
		{"20% used at 80% time is too little", 20, 80, week, Under},
		{"80% used at 20% time is too fast", 80, 20, week, Over},
		{"90% used with 10 minutes left is fine", 90, 100 - 100*10.0/300, 5 * time.Hour, OnPace},
		{"nothing used late", 0, 80, week, Under},
		{"small use at the start is not judged", 2, 1, week, Early},
		{"big use at the start is", 30, 1, week, Over},
		{"all used", 100, 50, week, Reached},
	} {
		if got := Judge(win(c.used, c.elapsed, c.length), now); got.Verdict != c.want {
			t.Errorf("%s: got %v (%+v)", c.name, got.Verdict, got)
		}
	}
	if Judge(Window{Length: week}, now).Verdict != Idle {
		t.Error("no reset time should be idle")
	}
}

func TestNumbers(t *testing.T) {
	r := Judge(win(80, 20, 100*time.Hour), now)
	// 80% in 20h is 4%/h, so the last 20% lasts 5h of the 80h left.
	if math.Abs(r.RunsOut.Hours()-5) > 0.01 || math.Abs(r.Left.Hours()-80) > 0.01 {
		t.Errorf("runs out %v, left %v", r.RunsOut, r.Left)
	}
	r = Judge(win(20, 80, 100*time.Hour), now)
	// 0.25%/h so far; 80% over the 20h left is 4%/h.
	if math.Abs(r.Projected-25) > 0.01 || math.Abs(r.Faster-16) > 0.01 {
		t.Errorf("projected %v faster %v", r.Projected, r.Faster)
	}
}

func TestBurn(t *testing.T) {
	s := []Sample{{now, 10}, {now.Add(24 * time.Hour), 6}, {now.Add(36 * time.Hour), 50}, {now.Add(48 * time.Hour), 48}}
	if b, ok := Burn(s); !ok || b != 3 {
		t.Errorf("burn %v %v", b, ok)
	}
	if _, ok := Burn(s[:1]); ok {
		t.Error("one sample is not a rate")
	}
}
