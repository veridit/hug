package run

import (
	"os"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/msg"
)

// msgEnv is hug msg's view of this machine: the user's home (the global
// post office), every jcode home (DiscoverJcode, as delivery finds
// sessions), this process and its parents.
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
	return msg.Env{Home: home, JcodeHomes: homes, Getenv: os.Getenv, Cwd: cwd, PID: os.Getpid(), ParentPID: harness.ParentPID, Now: time.Now}
}

// MsgMain runs hug msg ARGS (hug message is the same).
func MsgMain(args []string) int { return msg.Main(msgEnv(), args, os.Stdout, os.Stderr) }

// MsgHelp is hug msg's help.
const MsgHelp = msg.Help

// RegisterMsgMCP adds msg_send, msg_inbox, msg_read, msg_reply and
// msg_who to s.
func RegisterMsgMCP(s *sdk.Server) { msg.Register(s, msgEnv()) }

// MsgInstructions describe the msg_* tools.
const MsgInstructions = msg.Instructions
