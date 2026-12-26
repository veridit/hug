package land

import (
	"fmt"
	"testing"

	"github.com/veridit/hug/huginn/internal/ghrun"
)

// 3qqbwm: planMac is the question asked before each macOS shard.
func macJobFor(k int, state string) ghrun.Job {
	j := ghrun.Job{Name: fmt.Sprintf("test (macos %d/3)", k)}
	switch state {
	case "queued":
	case "running":
		j.Steps = []ghrun.Step{{Name: "Test", Status: "in_progress"}}
	case "green":
		j.Conclusion = "success"
		j.Steps = []ghrun.Step{{Name: "Test", Conclusion: "success"}}
	case "red":
		j.Conclusion = "failure"
		j.Steps = []ghrun.Step{{Name: "Test", Conclusion: "failure"}}
	case "nomachine":
		j.Conclusion = "cancelled"
	}
	return j
}

func TestPlanMac(t *testing.T) {
	cases := []struct {
		name   string
		states [3]string
		ran    []int
		next   int
		act    macAct
	}{
		{"all queued: the lowest", [3]string{"queued", "queued", "queued"}, nil, 1, macRun1},
		{"one queued, two green on GitHub", [3]string{"green", "queued", "green"}, nil, 2, macRun1},
		{"no machine for one: it is run here", [3]string{"green", "green", "nomachine"}, nil, 3, macRun1},
		{"started shards are left to GitHub: wait", [3]string{"running", "green", "running"}, nil, 0, macWait},
		{"a queued shard comes before waiting for a running one", [3]string{"running", "queued", "green"}, nil, 2, macRun1},
		{"every job green on GitHub: nothing to run", [3]string{"green", "green", "green"}, nil, 0, macDone},
		{"run here counts, queued or not", [3]string{"queued", "green", "queued"}, []int{1, 3}, 0, macDone},
		{"run here, the other still running: wait", [3]string{"queued", "running", "queued"}, []int{1, 3}, 0, macWait},
		{"a job that failed on GitHub: stop", [3]string{"queued", "red", "green"}, nil, 0, macStop},
		{"a failed job stops before a queued shard is run", [3]string{"queued", "red", "queued"}, nil, 0, macStop},
		{"a failed job whose shard was run here does not stop it", [3]string{"red", "green", "green"}, []int{1}, 0, macDone},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var v ghrun.Run
			for i, s := range c.states {
				v.Jobs = append(v.Jobs, macJobFor(i+1, s))
			}
			ran := map[int]bool{}
			for _, k := range c.ran {
				ran[k] = true
			}
			next, act := planMac(v, func(k int) bool { return ran[k] })
			if next != c.next || act != c.act {
				t.Fatalf("planMac = (%d, %d), want (%d, %d)", next, act, c.next, c.act)
			}
		})
	}
	// No macOS job listed yet (the run has just been made): wait, run nothing.
	if next, act := planMac(ghrun.Run{Jobs: []ghrun.Job{{Name: "lint"}}}, func(int) bool { return false }); next != 0 || act != macWait {
		t.Fatalf("a run with no macOS job: planMac = (%d, %d), want wait", next, act)
	}
}
