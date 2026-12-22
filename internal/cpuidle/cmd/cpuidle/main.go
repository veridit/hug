// Command cpuidle prints the idle CPU share in percent, one number; scripts/pretest reads it.
package main

import (
	"fmt"
	"os"

	"github.com/veridit/hug/internal/cpuidle"
)

func main() {
	v, err := cpuidle.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cpuidle: %v\nfix: HUG_CPU_IDLE=N scripts/pretest   (N = idle percent, to override the reading)\n", err)
		os.Exit(1)
	}
	fmt.Printf("%.1f\n", v)
}
