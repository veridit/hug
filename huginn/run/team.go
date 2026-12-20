package run

import (
	"os"

	"github.com/veridit/hug/huginn/internal/team"
)

func init() {
	// 9dks0z: hug team run tells the coordinator in-process, as the member.
	team.Tell = func(name, dir, text string) error {
		_, err := msgEnv().SendAsMember(name, dir, "board@coordinator", text)
		return err
	}
}

// TeamMain is hug team (2sc95z): args are those after "team".
func TeamMain(args []string, version string) int {
	return team.Main(args, version, os.Stdout, os.Stderr)
}
