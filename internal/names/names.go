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
)

// List is every name hug may give a member. A name is never changed by a
// digit: when all are in use Pick refuses.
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

// Pick returns a name from List that is not in taken, chosen with rnd.
func Pick(taken map[string]bool, rnd *rand.Rand) (string, error) {
	var free []string
	for _, n := range List {
		if !taken[n] {
			free = append(free, n)
		}
	}
	if len(free) == 0 {
		return "", fmt.Errorf("hug team: all %d member names are in use on this board\nfix: hug team run ROLE --name NAME (a name of your own that no task uses)", len(List))
	}
	return free[rnd.Intn(len(free))], nil
}
