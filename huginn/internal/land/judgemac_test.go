package land

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/ghrun"
)

// judgeMacCases reads testdata/judgemac.tsv, the table scripts/test-land.sh
// also reads: the same rule in Go (judgeMac) and in shell (ci_green, awqd2c).
func judgeMacCases(t *testing.T) [][6]string {
	f, err := os.Open("testdata/judgemac.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out [][6]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "#") || strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		c := strings.Split(sc.Text(), "\t")
		if len(c) != 5 && len(c) != 6 {
			t.Fatalf("judgemac.tsv: want 5 or 6 columns, got %d: %q", len(c), sc.Text())
		}
		row := [6]string{c[0], c[1], c[2], c[3], c[4]}
		if len(c) == 6 {
			row[5] = c[5]
		}
		out = append(out, row)
	}
	if len(out) < 10 {
		t.Fatalf("judgemac.tsv has %d cases; want at least 10", len(out))
	}
	return out
}

func TestJudgeMacTable(t *testing.T) {
	for _, c := range judgeMacCases(t) {
		if c[5] == "shell" {
			continue // an absent job by name: only scripts/lib-land.sh can judge it (mgph0a)
		}
		t.Run(c[0], func(t *testing.T) {
			var v ghrun.Run
			for _, spec := range strings.Split(c[1], "|") {
				p := strings.Split(spec, "@")
				n, err := strconv.Atoi(p[2])
				if err != nil {
					t.Fatalf("bad steps in %q", spec)
				}
				j := ghrun.Job{Name: p[0], Conclusion: p[1], Steps: make([]ghrun.Step, n)}
				v.Jobs = append(v.Jobs, j)
			}
			red, covered, pending := judgeMac(v)
			var names []string
			for _, r := range red {
				names = append(names, r[:strings.Index(r, "=")])
			}
			if got := strings.Join(names, "|"); got != c[2] {
				t.Errorf("red = %q, want %q", got, c[2])
			}
			if got := strings.Join(covered, "|"); got != c[3] {
				t.Errorf("covered = %q, want %q", got, c[3])
			}
			if got := strconv.FormatBool(pending); got != c[4] {
				t.Errorf("pending = %s, want %s", got, c[4])
			}
		})
	}
}
