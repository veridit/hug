// Package gitbin names the git executable hug starts (bzyt7r).
package gitbin

// Path is the git to start: "git" until the Mac stub is passed over.
func Path() string { return "git" }

// pick is Path's decision with its inputs named, for the tests.
func pick(goos, found, dev string, executable func(string) bool) string { return "git" }
