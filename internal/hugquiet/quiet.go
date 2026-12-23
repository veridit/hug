// Package hugquiet keeps Bubble Tea from asking the terminal for its
// background colour when the program starts (rkp98x).
//
// Bubble Tea v1 has an init() that calls lipgloss.HasDarkBackground(): it
// writes "ESC ] 11 ; ?" and "ESC [ 6 n" to the terminal and reads the answer,
// in every hug command (hug version too), and waits five seconds on a
// terminal that does not answer. An answer that does not come back in the
// shape termenv expects stays in the input, where the TUI reads it as keys.
//
// Go runs the init of a package once its imports are done, and of the ready
// packages the first in import path order. This module's path sorts before
// "github.com/charmbracelet/bubbletea", and it imports only lipgloss (which
// bubbletea imports too), so its init runs first, after lipgloss and before
// bubbletea's. It tells lipgloss the answer, so that bubbletea's question is
// never asked. The path is why this is its own module (go.mod replace): in
// hug's own module every package sorts after "github.com/charmbracelet".
// TestHugquietInitsBeforeBubbleTea in cmd/hug fails if the order changes.
//
// The answer is a guess: COLORFGBG, else dark. The TUI asks the terminal
// itself once it reads the keyboard, and corrects the guess.
package hugquiet

import (
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func init() {
	lipgloss.SetHasDarkBackground(GuessDark(os.Getenv("COLORFGBG")))
}

// GuessDark is whether the terminal's background is dark as far as
// COLORFGBG ("15;0": foreground;background, an ANSI colour number) says;
// dark when it says nothing.
func GuessDark(colorFGBG string) bool {
	i := strings.LastIndex(colorFGBG, ";")
	if i < 0 {
		return true
	}
	n, err := strconv.Atoi(colorFGBG[i+1:])
	if err != nil || n < 0 || n > 255 {
		return true
	}
	_, _, l := termenv.ConvertToRGB(termenv.ANSIColor(n)).Hsl()
	return l < 0.5
}
