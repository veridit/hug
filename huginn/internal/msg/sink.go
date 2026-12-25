package msg

import "strconv"

// sink takes the commits that follow a message being filed (its delivered or
// waiting receipt). A send to one writes each at once; a send to several
// (p3jy2y) collects them, and flush files them in one commit per office.
type sink struct {
	batch  bool
	order  []string
	items  map[string]*sinkItem
	afters []func()
}

type sinkItem struct {
	o        Office
	files    map[string][]byte
	subjects []string
}

func officeKey(o Office) string { return string(o.Level) + "|" + o.GitDir }

// add files files in o now, or keeps them for flush.
func (s *sink) add(o Office, subject string, files map[string][]byte) error {
	if !s.batch {
		return o.add(subject, files)
	}
	if s.items == nil {
		s.items = map[string]*sinkItem{}
	}
	k := officeKey(o)
	it := s.items[k]
	if it == nil {
		it = &sinkItem{o: o, files: map[string][]byte{}}
		s.items[k] = it
		s.order = append(s.order, k)
	}
	for p, b := range files {
		it.files[p] = b
	}
	it.subjects = append(it.subjects, subject)
	return nil
}

// after runs f now, or after flush (it may depend on what flush filed).
func (s *sink) after(f func()) {
	if !s.batch {
		f()
		return
	}
	s.afters = append(s.afters, f)
}

// flush files what was kept, one commit per office, then runs the afters.
func (s *sink) flush() error {
	var first error
	for _, k := range s.order {
		it := s.items[k]
		subject := it.subjects[0]
		if len(it.subjects) > 1 {
			subject = "hug msg: " + strconv.Itoa(len(it.subjects)) + " receipts of one send"
		}
		if err := it.o.add(subject, it.files); err != nil && first == nil {
			first = err
		}
	}
	s.order, s.items = nil, nil
	for _, f := range s.afters {
		f()
	}
	s.afters = nil
	return first
}

// flushed returns r; a single send has nothing kept.
func (s *sink) flushed(r Reply) Reply { return r }
