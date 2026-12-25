package board

import (
	"os"
	"path/filepath"

	"github.com/veridit/hug/huginn/internal/task"
)

// OlderInstructions are the instruction files of the repository at root
// (AGENTS.md, CLAUDE.md) whose '## Tasks: hug' section is a text an earlier
// hug shipped (4gzfyc): two small file reads, no git. A section equal to
// today's, or edited by the project, is not older.
func OlderInstructions(root string) []string {
	var out []string
	for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		if sec, ok := task.SectionOf(string(b)); ok && task.OlderSection(sec) {
			out = append(out, name)
		}
	}
	return out
}
