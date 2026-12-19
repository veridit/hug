package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// zybbxp: the markdown renderer fills each line. muesli/reflow did not count a
// hyphen toward the line (third_party/reflow), so glamour's second wrap
// at the true width dropped a last word alone: 'Run' and 'the' on kkj0mn.
const zybbxpPurpose = "A dispatched branch run builds every image itself (docker compose up -d --build, 10-12 min) where master's runs pull prebuilt images (30 s); with timeout-minutes: 30 the job had no margin left. Run 45426056166 on feat/units-on-map (z2qt08) passed the SQL suite and live-database tests, then hit the limit 11 s into its last step and showed as cancelled."

func TestRenderMarkdownFillsLines(t *testing.T) {
	for _, width := range []int{100, 160} {
		lines := strings.Split(renderMarkdown(zybbxpPurpose, width, true, termenv.Ascii), "\n")
		if len(lines) < 2 {
			t.Fatalf("width %d: %d lines, want a wrapped paragraph", width, len(lines))
		}
		for i, l := range lines {
			l = strings.TrimRight(l, " ")
			if w := ansi.StringWidth(l); w > width-2 {
				t.Errorf("width %d: line %d is %d wide, over %d: %q", width, i, w, width-2, l)
			}
			if i+1 == len(lines) {
				break
			}
			next := strings.Fields(lines[i+1])
			if len(next) > 0 && ansi.StringWidth(l)+1+ansi.StringWidth(next[0]) <= width-2 {
				t.Errorf("width %d: line %d %q leaves room for %q from the next line", width, i, l, next[0])
			}
		}
	}
}
