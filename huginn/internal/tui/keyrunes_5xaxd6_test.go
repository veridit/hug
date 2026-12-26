package tui

import (
	"io"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// 5xaxd6: bubbletea gives every space key the same package-level slice
// (spaceRunes), and bubbles' textinput sanitizes the runes of a key IN PLACE.
// Two programs in one process that both receive a space therefore write the
// same memory: a DATA RACE report under -race (runeutil.go:65 against :93),
// which turned an unrelated CI run red. Run with -race: this fails before
// Update copies the runes of a key and passes after.

type keyGrab struct{ got chan tea.KeyMsg }

func (keyGrab) Init() tea.Cmd { return nil }
func (g keyGrab) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		g.got <- k
		return g, tea.Quit
	}
	return g, nil
}
func (keyGrab) View() string { return "" }

// spaceFromBubbleTea is a space key as bubbletea's own input reader makes it.
func spaceFromBubbleTea(t *testing.T) tea.KeyMsg {
	t.Helper()
	in, w := io.Pipe()
	g := keyGrab{got: make(chan tea.KeyMsg, 1)}
	p := tea.NewProgram(g, tea.WithInput(in), tea.WithOutput(io.Discard), tea.WithoutRenderer(), tea.WithoutSignals())
	done := make(chan struct{})
	go func() { p.Run(); close(done) }()
	if _, err := w.Write([]byte(" ")); err != nil {
		t.Fatal(err)
	}
	k := <-g.got
	<-done
	w.Close()
	return k
}

func TestTwoProgramsTypingASpaceDoNotShareItsRunes(t *testing.T) {
	a, b := spaceFromBubbleTea(t), spaceFromBubbleTea(t)
	if len(a.Runes) != 1 || len(b.Runes) != 1 || &a.Runes[0] != &b.Runes[0] {
		t.Skip("bubbletea no longer shares the runes of a space key: nothing to guard")
	}
	run := func(done chan<- struct{}) {
		m := fixture(t)
		m = press(m, "/") // the search prompt: a text input
		for i := 0; i < 50; i++ {
			next, _ := m.Update(a) // the shared slice, as the program delivers it
			m = next.(model)
		}
		done <- struct{}{}
	}
	d := make(chan struct{}, 2)
	go run(d)
	go run(d)
	<-d
	<-d
}
