package piginbox

// STUBS (red commit): the behaviour comes in the next commit.

func LiveRoles(out []byte) map[string]string { return nil }

func MarkSelf(lines []string, style func(string) string) []string { return lines }

func TypedInput(source, text string) string { return "" }

func LastInputLines(text string, width, height int) []string { return nil }

func PanelRowsWithInput(rows []Row, self, role string, width, height int, input string) []string {
	return PanelRows(rows, self, role, width)
}

func (p *PanelState) LastInput() string { return "" }

func LastInputFromSession(path string) string { return "" }
