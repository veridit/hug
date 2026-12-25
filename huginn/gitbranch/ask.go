package gitbranch

// Ask runs git in dir and returns its trimmed output.
func Ask(dir string, args ...string) (string, error) {
	return (&Repository{Dir: dir}).runAt(dir, args...)
}
