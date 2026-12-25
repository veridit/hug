// Package names is hug's list of member names: one easy word each, a creature (real
// or mythical) that can act, that survives speech-to-text, for hug team run to hand out (2z2kdh).
//
// The words come from the SESSION_NAMES of jcode
// (crates/jcode-core/src/id.rs, https://github.com/1jehuang/jcode, commit
// 28ac5e60), screened for hug: one lowercase word, at most three syllables,
// no app, harness, model or member name, no two that sound alike. The
// icons and the rest of jcode are not copied.
//
// jcode is licensed under the MIT License:
//
//	Copyright (c) 2025 Jeremy Huang
//
//	Permission is hereby granted, free of charge, to any person obtaining a
//	copy of this software and associated documentation files (the
//	"Software"), to deal in the Software without restriction, including
//	without limitation the rights to use, copy, modify, merge, publish,
//	distribute, sublicense, and/or sell copies of the Software, and to
//	permit persons to whom the Software is furnished to do so, subject to
//	the following conditions:
//
//	The above copyright notice and this permission notice shall be included
//	in all copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS
//	OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
//	MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
//	IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY
//	CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
//	TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
//	SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
package names

import (
	"fmt"
	"math/rand"
	"time"
)

// List is every name hug may give a member. A name is never changed by a
// digit: when all are held Pick refuses.
var List = []string{
	"owl", "crab", "badger", "fox", "cat", "chipmunk", "cricket", "dove", "eagle",
	"fish", "giraffe", "ladybug", "mosquito",
	"shrimp", "buffalo", "butterfly", "bear", "deer", "duck",
	"frog", "goat", "lion", "wolf", "horse", "koala", "llama", "mouse",
	"otter", "panda", "peacock", "penguin", "shark", "sheep", "sloth",
	"snail", "snake", "spider", "squid", "swan", "whale", "turtle",
	"rabbit", "parrot", "jaguar", "lizard", "monkey", "gorilla", "camel",
	"elephant", "rhino", "hippo", "kangaroo", "hedgehog", "raccoon",
	"flamingo", "dolphin", "octopus", "zebra", "guppy",
	"nautilus", "unicorn", "dragon", "griffin", "phoenix", "sphinx", "kraken", "yeti", "hydra", "pegasus", "minotaur", "golem", "robot", "droid", "wren", "finch", "heron", "kite", "robin", "tern", "raven",
}

// Pick returns a name from List for a new member, chosen with rnd. held are
// names never given: a live member's, an unfinished task's assignee, and the
// board's own (coordinator, people). last is the day each name was last used
// on the board (a name not in it was never used). Among the rest, a name last
// used before cut comes first (random among them), then the one used longest
// ago (random among those of the same day). Pick refuses only when every name
// is held.
func Pick(held map[string]bool, last map[string]time.Time, cut time.Time, rnd *rand.Rand) (string, error) {
	var best []string
	var bestDay time.Time
	for _, n := range List {
		if held[n] {
			continue
		}
		day := last[n]
		if day.Before(cut) {
			day = time.Time{} // unused for the whole window: all of these tie
		}
		if best == nil || day.Before(bestDay) {
			best, bestDay = []string{n}, day
		} else if day.Equal(bestDay) {
			best = append(best, n)
		}
	}
	if len(best) == 0 {
		return "", fmt.Errorf("hug team: all %d member names are held by a live member or an unfinished task\nfix: hug team run ROLE --name NAME (a name of your own that no task uses)", len(List))
	}
	return best[rnd.Intn(len(best))], nil
}

// Alike says a and b are one edit apart (or the same): too close to tell
// apart by ear (je6dqa, Jørgen). An insertion, a deletion or a changed letter.
func Alike(a, b string) bool {
	if a == b {
		return true
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) == len(b) {
		return a[i+1:] == b[i+1:]
	}
	return a[i:] == b[i+1:]
}

// PickNear is Pick that also sets aside the names Alike to a held one, so a
// plain session never gets a name that sounds like a live member's; when that
// leaves none, the pick is Pick's.
func PickNear(held map[string]bool, last map[string]time.Time, cut time.Time, rnd *rand.Rand) (string, error) {
	near := map[string]bool{}
	for n := range held {
		near[n] = true
	}
	for _, n := range List {
		for h := range held {
			if Alike(n, h) {
				near[n] = true
				break
			}
		}
	}
	if n, err := Pick(near, last, cut, rnd); err == nil {
		return n, nil
	}
	return Pick(held, last, cut, rnd)
}
