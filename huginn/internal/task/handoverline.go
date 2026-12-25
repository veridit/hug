package task

// NoteHandover is Note that also leaves the History line "handover by BY".
func (s *Store) NoteHandover(ref, text, by string) (Result, error) { return Result{}, nil }

// MarkHandoverRead leaves the History line "handover read by BY".
func (s *Store) MarkHandoverRead(ref, by string) (Result, error) { return Result{}, nil }

// UnreadHandover is the task with the newest handover by coordinator that no read line follows.
func UnreadHandover(root, coordinator string) (id string, ok bool, err error) { return "", false, nil }
