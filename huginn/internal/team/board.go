package team

import "time"

// srnb1s: a member that waits does not read the board again and again. Once
// per beat the watcher asks BoardStamp for a cheap look at the board (no task
// is read, no git started); the passes read the board only when the stamp
// changed since their last read.

// BoardStamp is a short string that changes whenever the board of the
// member's folder dir changes. hug sets it (huginn/run/team.go); nil, or an
// error: the passes read the board on every poll, as before.
var BoardStamp func(name, dir string) (string, error)

// ReviewRecheck is how long the review pass goes without reading an unchanged
// board: a reminder comes due by the clock (task.ReviewRemindEvery), not by a
// write.
const ReviewRecheck = 10 * time.Minute
