package task

import "errors"

// QuestionRef names open questions of one task: question N, or every open
// question to the person when N is 0 (s789h7).
type QuestionRef struct {
	ID string
	N  int
}

// OrderQuestions permutes the open questions refs name, all to to, among
// the places those questions hold now; nobody else's question moves. With
// top they go before every other open question to to (s789h7).
func (s *Store) OrderQuestions(to string, refs []QuestionRef, top bool) (Result, error) {
	return Result{}, errors.New("s789h7: ordering questions is not built yet")
}
