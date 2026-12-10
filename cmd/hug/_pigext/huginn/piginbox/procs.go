package piginbox

// A Proc is what the system says of a running process: its parent and
// when it started (opaque text, compared only for equality). The start
// tells a process from another that later took its pid (0971dm).
type Proc struct {
	PPID  int
	Start string
}

// Procs lists every running process by pid, in one pass (/proc on Linux,
// one ps elsewhere); nil when it cannot. Tests replace it.
var Procs = systemProcs

// ProcOf is what the system says of process pid alone (one ps -p, or one
// /proc file): cheap enough for every hug tool call. Tests replace it.
var ProcOf = systemProcOf
