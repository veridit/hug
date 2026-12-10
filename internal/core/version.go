package core

import (
	"strconv"
	"strings"
)

// Newer says a is a later release than b, both vX.Y.Z (or X.Y.Z); anything
// else (dev builds, odd tags) is not newer, so it never makes a serve exit.
func Newer(a, b string) bool {
	pa, ok1 := parts(a)
	pb, ok2 := parts(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parts(v string) ([3]int, bool) {
	var out [3]int
	f := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(f) != 3 {
		return out, false
	}
	for i, s := range f {
		n, err := strconv.Atoi(s)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
