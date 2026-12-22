// Command cpuidle prints the idle CPU share in percent, one number; scripts/pretest reads it.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/veridit/hug/internal/cpuidle"
)

func main() {
	v, err := cpuidle.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cpuidle: %v\n", err)
		if !strings.Contains(err.Error(), "fix:") {
			fmt.Fprintln(os.Stderr, "fix: HUG_CPU_IDLE=N scripts/pretest   (N = idle percent, to override the reading)")
		}
		os.Exit(1)
	}
	fmt.Printf("%.1f\n", v)
}
