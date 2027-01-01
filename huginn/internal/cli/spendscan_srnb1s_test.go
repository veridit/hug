package cli

import "testing"

// srnb1s: hug team run asks hug task ls every 30 s; on a board whose holder
// has a budget, ls read every PiG session log (2 s of processor) to decide a
// refusal it can never make: a read-only command is never stopped (show reads
// them for the spending it prints, and is not here). A write
// still reads them.
func TestReadOnlyCommandsDoNotReadThePiGLogsForTheBudgetGate(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	a.spendScans = 0
	for _, args := range [][]string{{"ls", "--state", "doing", "--mine", "--as", "tester", "--jsonl"}, {"ls", "--jsonl"}, {"requests"}, {"search", "First"}} {
		runText(a, args...)
		if a.spendScans != 0 {
			t.Fatalf("hug task %v read the PiG logs %d times for the budget gate; a read is never stopped", args, a.spendScans)
		}
	}
	execute(t, a, "note", one, "a write by the holder")
	if a.spendScans == 0 {
		t.Fatalf("a write by a holder with a budget read no PiG log: the gate no longer measures the spending")
	}
}
