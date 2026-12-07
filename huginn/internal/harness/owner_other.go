//go:build !darwin && !linux

package harness

// Elsewhere (Windows) hug cannot ask the kernel who listens on a socket:
// no owner is known and every socket is tried, as before 1n8qd7.
const ownerSupported = false

func procArgsEnv(int) ([]string, map[string]string) { return nil, nil }

func peerPID(string) int { return 0 }

// PIDRunning is unknown here: true.
func PIDRunning(int) bool { return true }

// ParentPID is unknown here: 0.
func ParentPID(int) int { return 0 }
