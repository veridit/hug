package harness

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The daemon that owns a session (1n8qd7). Several jcode daemons can run
// on one machine (Jørgen's: 54786 at ~/.jcode/runtime/jcode.sock and 95335
// at $TMPDIR/jcode.sock), and every one of them answers done to
// notify_session for any session whose interrupt queue it can make
// (jcode-app-core server/client_actions.rs handle_notify_session): a done
// from a daemon that does not run the session queues the message where
// nobody reads it. So when jcode says which daemon owns a session, only
// that daemon is asked, on a socket the kernel says it listens on.

// OwnerPID is the pid of the jcode daemon that owns session sid in home:
// <home>/active_pids/<sid> (jcode-storage active_pids.rs
// register_active_pid), else the session file's last_pid. 0 when jcode
// recorded none, or on a system where hug cannot find a daemon's sockets
// (ownerSupported): then every socket is tried, as before 1n8qd7.
func OwnerPID(home, sid string) int {
	if !ownerSupported {
		return 0
	}
	if pid := ownerFromActive(filepath.Join(home, "active_pids", sid)); pid > 0 {
		return pid
	}
	return lastPID(filepath.Join(home, "sessions", sid+".json"))
}

// ownerFromActive is the pid in an active_pids file, 0 when it has none.
func ownerFromActive(file string) int {
	b, err := os.ReadFile(file)
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 0 {
		return 0
	}
	return pid
}

var lastPIDField = regexp.MustCompile(`"last_pid":\s*(\d+)`)

// lastPID reads last_pid from the end of a session file: jcode writes it
// after the messages (crab's 146 MB file has it 5 KB from the end), so
// the last 64 KB hold it without reading the transcript.
func lastPID(file string) int {
	f, err := os.Open(file)
	if err != nil {
		return 0
	}
	defer f.Close()
	const tail = 64 << 10
	if fi, err := f.Stat(); err == nil && fi.Size() > tail {
		f.Seek(fi.Size()-tail, io.SeekStart)
	}
	b, _ := io.ReadAll(io.LimitReader(f, tail))
	ms := lastPIDField.FindAllSubmatch(b, -1)
	if len(ms) == 0 {
		return 0
	}
	pid, _ := strconv.Atoi(string(ms[len(ms)-1][1]))
	return pid
}

// OwnerSockets are the sockets daemon pid listens on, of candidates and of
// the ones its own command line and environment name (jcode's socket_path:
// --socket, JCODE_SOCKET, then runtime_dir()/jcode.sock with
// JCODE_RUNTIME_DIR, XDG_RUNTIME_DIR and, on macOS, TMPDIR), each proven
// by the kernel: the peer of a connection to it is pid.
func OwnerSockets(pid int, candidates []string) []string {
	args, env := procArgsEnv(pid)
	var own []string
	for i, a := range args {
		if a == "--socket" && i+1 < len(args) {
			own = append(own, args[i+1])
		} else if v, ok := strings.CutPrefix(a, "--socket="); ok {
			own = append(own, v)
		}
	}
	if v := env["JCODE_SOCKET"]; v != "" {
		own = append(own, v)
	}
	for _, k := range []string{"JCODE_RUNTIME_DIR", "XDG_RUNTIME_DIR", "TMPDIR"} {
		if d := env[k]; d != "" {
			own = append(own, filepath.Join(d, "jcode.sock"))
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, p := range append(own, candidates...) {
		if p == "" {
			continue
		}
		p = filepath.Clean(p)
		if seen[p] {
			continue
		}
		seen[p] = true
		if peerPID(p) == pid {
			out = append(out, p)
		}
	}
	return out
}

// envMap reads NAME=VALUE strings.
func envMap(kvs []string) map[string]string {
	m := map[string]string{}
	for _, kv := range kvs {
		if k, v, ok := strings.Cut(kv, "="); ok && k != "" {
			m[k] = v
		}
	}
	return m
}
