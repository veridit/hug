package team

// pg9hn8: one rule for each doing task of the member, once a minute: working,
// live-waiting, or stalled. The hooks are set by hug (huginn/run/team.go);
// nil: nothing is classified.

// DoingRows lists the member's doing tasks as hug task ls --state doing
// --mine --jsonl prints them, from the member's folder dir.
var DoingRows func(name, dir string) ([]byte, error)

// SessionLog is the path of the member's pig session log ("" when unknown).
var SessionLog func() string

// PokeMember sends text to the member's session as the team run.
var PokeMember func(name, dir, text string) error
