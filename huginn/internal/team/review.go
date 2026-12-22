package team

import "time"

// s6cvz0: a review that waits on a member's answer is sent to it again
// every 2 h, 3 times at most (task.ReviewRemindEvery, ReviewRemindMax).
// hug team run is alive as long as the member's pig is, so its watcher is
// the wake: once per ReviewPoll it asks hug whether a review waiting on the
// member is due. The count and the 2 h are on the task, not here.
const ReviewPoll = time.Minute

// ReviewResend sends again the reviews waiting on member name that are due,
// from the member's folder dir, and returns one line for each. hug sets it
// (huginn/run/team.go); nil: nothing is sent.
var ReviewResend func(name, dir string) ([]string, error)

func (w *watcher) reviewStep() {
	c := w.c
	now := c.now()
	if !w.lastReview.IsZero() && now.Sub(w.lastReview) < ReviewPoll {
		return
	}
	w.lastReview = now
	if ReviewResend == nil {
		return
	}
	sent, err := ReviewResend(c.Name, c.Cwd)
	if err != nil {
		w.tell("hug team run: could not send " + c.Name + "'s waiting review again: " + err.Error() + "\nfix: hug task requests")
	}
	for _, s := range sent {
		if c.Out != nil {
			c.Out.Write([]byte("hug team run: sent again: " + s + "\n"))
		}
	}
}
