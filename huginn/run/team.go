package run

import (
	"os"

	"github.com/veridit/hug/huginn/internal/team"
)

// TeamMain is hug team (2sc95z): args are those after "team".
func TeamMain(args []string, version string) int {
	return team.Main(args, version, os.Stdout, os.Stderr)
}
