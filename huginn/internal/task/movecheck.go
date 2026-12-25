package task

// MoveCheck moves acceptance check n of ref to place to (sz4vk6). expect is
// the start of check n's text as the caller saw it; the move is refused when
// check n reads otherwise now.
func (s *Store) MoveCheck(ref string, n, to int, expect string) (Result, error) {
	return Result{}, &Error{Kind: "not-built", ID: ref, Fix: "hug task show " + ref}
}
