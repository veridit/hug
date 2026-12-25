package run

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/msg"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/datadir"
)

// msgEnv is hug msg's view of this machine: the user's home (the global
// post office), every jcode home (DiscoverJcode, as delivery finds
// sessions), hug's Antigravity and PiG state, this process and its
// parents.
func msgEnv() msg.Env {
	home, _ := os.UserHomeDir()
	var extra []string
	if h := os.Getenv("JCODE_HOME"); h != "" {
		extra = append(extra, h)
	}
	var homes []string
	for _, i := range harness.DiscoverJcode(home, extra) {
		homes = append(homes, i.Home)
	}
	cwd, _ := os.Getwd()
	data := datadir.Dir(nil)
	return msg.Env{Home: home, JcodeHomes: homes, Getenv: os.Getenv, Cwd: cwd, PID: os.Getpid(), ParentPID: harness.ParentPID, ProcName: harness.ProcName, Now: time.Now, In: os.Stdin,
		AgentsDir: filepath.Join(data, "agents"), WakeFile: wakeFile(), FreshDir: filepath.Join(data, "team", "fresh"), AgyBase: filepath.Join(data, "antigravity"), PigDirs: piginbox.AgentDirs(os.Getenv),
		Running: harness.PIDRunning, Listener: lsofListener}
}

// lsofListener is the pid listening on addr (host:port), 0 when unknown:
// only for an Antigravity conversation hug's hook has not seen (~0.5 s).
func lsofListener(addr string) int {
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return 0
	}
	port := addr[i+1:]
	if _, err := strconv.Atoi(port); err != nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "lsof", "-nP", "-iTCP:"+port, "-sTCP:LISTEN", "-t").Output()
	if err != nil {
		return 0
	}
	f := strings.Fields(string(out))
	if len(f) != 1 {
		return 0
	}
	pid, _ := strconv.Atoi(f[0])
	return pid
}

// DeliverMsgAgy is hug's hook at an Antigravity conversation's turn: the
// hug msg messages filed to it that no push reached, each once, as the
// text a push would have said (8bmevh). folder is where the hook saw it.
func DeliverMsgAgy(conv, folder string) ([]string, error) {
	return msgEnv().DeliverAgy(conv, folder)
}

// DeliverMsgTeam is hug's hook at a PiG session's turn: the messages filed for
// the team member of that name while it was starting, each once (h98fb0).
func DeliverMsgTeam(session, user, folder string) ([]string, error) {
	return msgEnv().DeliverTeam(session, user, folder)
}

// DeliverMsgHolder is hug's hook at a turn of a jcode, Antigravity, Claude Code
// or Codex session (harness h): what was filed for the board's holder of that
// session's name while it had no session here, each message once (wftee6).
func DeliverMsgHolder(h, session, user, folder string) ([]string, error) {
	return msgEnv().DeliverHolder(h, session, user, folder)
}

// MsgMain runs hug msg ARGS (hug message is the same).
func MsgMain(args []string) int {
	FireDueWakes()
	return msg.Main(msgEnv(), args, os.Stdout, os.Stderr)
}

// SendMsg is hug land's message to its caller about task taskID, sent as
// "hug land" (1tym83): the caller's session need not be running hug msg.
func SendMsg(to, taskID, text string) error {
	cwd, _ := os.Getwd()
	err := msgEnv().SendLand(cwd, to, taskID, text)
	if me, ok := err.(*msg.Error); ok {
		return errors.New(strings.TrimSpace(me.Error()))
	}
	return err
}

// MsgHelp is hug msg's help.
const MsgHelp = msg.Help

// RegisterMsgMCP adds msg_send, msg_inbox, msg_read, msg_reply, msg_who
// and msg_name to s.
func RegisterMsgMCP(s *sdk.Server) { msg.Register(s, msgEnv()) }

// MsgInstructions describe the msg_* tools.
const MsgInstructions = msg.Instructions

// msgAgents is cli.Agents over hug msg (grw097): hug task take finds the
// Antigravity or PiG agent running it, and names it. The environment is
// read only when a take asks (DiscoverJcode is not free).
type msgAgents struct{ env func() msg.Env }

func (m msgAgents) Caller(ctx context.Context) (cli.Agent, bool, error) {
	tool, args, _ := cli.MCPCallOf(ctx)
	h, id, name, ok, err := m.env().AgentCaller(tool, args)
	if me, isMsg := err.(*msg.Error); isMsg {
		return cli.Agent{}, false, &cli.OperationError{Problem: me.Problem, Fix: me.Fix}
	}
	return cli.Agent{Harness: h, ID: id, Name: name}, ok, err
}

func (m msgAgents) Name(_ context.Context, a cli.Agent, nick string) error {
	_, err := m.env().NameAgent(a.Harness, a.ID, nick)
	if me, ok := err.(*msg.Error); ok {
		return &cli.OperationError{Problem: me.Problem, Fix: me.Fix}
	}
	return err
}

// Agents is hug task's view of Antigravity and PiG agents.
func Agents() cli.Agents { return msgAgents{msgEnv} }

// NameAgent names Antigravity conversation or PiG session id nick (hug's
// hook, for a HUG_USER set at its start), refused when another live
// agent holds it.
func NameAgent(harnessName, id, nick string) error {
	_, err := msgEnv().NameAgent(harnessName, id, nick)
	return err
}

// EnsureAgentName names the Antigravity conversation or PiG session id at its
// first contact when it has no name (je6dqa): its name, and the line that
// tells it ("" when it already had one). cwd is its folder.
func EnsureAgentName(harnessName, id, cwd string) (name, told string, err error) {
	return msgEnv().EnsureAgentName(harnessName, id, cwd)
}

// EnsureAgentSession records the Claude Code or Codex session id (its process
// pid above this hook; 0: the nearest codex above) and names it when it has no
// name (ykxvxk): its name and the line that tells it ("" when it had one).
func EnsureAgentSession(harnessName, id string, pid int, cwd string) (name, told string, err error) {
	return msgEnv().EnsureAgentSession(harnessName, id, pid, cwd)
}

// CoordinatorAt is the coordinator of the board of the repository at cwd.
func CoordinatorAt(cwd string) string { return msg.CoordinatorOf(cwd) }

// NameAgentIn is NameAgent for a hook that knows the session's folder.
func NameAgentIn(harnessName, id, nick, cwd string) error {
	_, err := msgEnv().NameAgentIn(harnessName, id, nick, cwd)
	return err
}

// AgentName is the name Antigravity conversation or PiG session id
// chose, "" for none.
func AgentName(harnessName, id string) string { return msgEnv().AgentName(harnessName, id) }

// AgentsDir is where hug keeps agent names.
func AgentsDir() string { return filepath.Join(datadir.Dir(nil), "agents") }

// wakeFile is the machine-local list of pending wakes (qsv5yk).
func wakeFile() string { return filepath.Join(datadir.Dir(nil), "wakes.json") }

// FireDueWakes fires the wakes that have come due, if any: a stat and a
// small read when nothing is pending; git and the full environment only
// when something is due. The mcp, the team run and hug msg/task calls use it.
func FireDueWakes() {
	if msg.WakesDue(wakeFile(), time.Now()) {
		msgEnv().FireDue()
	}
}

// WakeLoop is the mcp's timer (qsv5yk): every 30 s it fires what is due
// for any repository on this machine, however idle the session is.
func WakeLoop(ctx context.Context) {
	FireDueWakes()
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	msg.RunWakes(ctx, t.C, msg.Env{WakeFile: wakeFile(), Now: time.Now}, msgEnv)
}
