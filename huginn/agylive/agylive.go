// Package agylive is how hug reaches a live Antigravity conversation
// (sqrsna; agy CLI, IDE and app, 1.5.25). It depends only on the standard
// library, so hug task (huginn) and hug mem's hook (muninn) share it.
//
// What agy gives whom (probed on agy 1.5.25, sqrsna design note): a shell
// the agent runs (run_command) gets ANTIGRAVITY_CONVERSATION_ID,
// ANTIGRAVITY_LS_ADDRESS (host:port of the conversation's Language Server),
// ANTIGRAVITY_CSRF_TOKEN and ANTIGRAVITY_AGENTAPI_EXE; a hook process gets
// ANTIGRAVITY_CONVERSATION_ID only, and hug mcp none. So a hug command run
// in an agy shell binds the conversation to its server, and the hook binds
// names to it. Under base (<hug data dir>/antigravity), folders 0700, files
// 0600:
//
//	live/<conversationId>.json      the Binding (holds the CSRF token)
//	inbox/<conversationId>/ITEM.json what hug handed to it, until received
//	hinted/<conversationId>         the bind hint was said (once)
//
// The token is in live/ and in the environment of the one agentapi
// process hug starts, nowhere else.
package agylive

import (
	"context"
	"errors"
	"time"
)

// Binding is one Antigravity conversation as hug knows it.
type Binding struct {
	Conversation string    `json:"conversationId"`
	Names        []string  `json:"names,omitempty"`
	LSAddress    string    `json:"lsAddress,omitempty"`
	CSRFToken    string    `json:"csrfToken,omitempty"`
	AgentAPI     string    `json:"agentapiExe,omitempty"`
	AppDataDir   string    `json:"appDataDir,omitempty"`
	Updated      time.Time `json:"updatedAt"`
}

// Bound reports whether hug knows b's Language Server.
func (b Binding) Bound() bool { return b.LSAddress != "" && b.CSRFToken != "" }

// ValidID reports whether conv can be a conversation id hug keeps a file
// for: letters, digits and '-', 1 to 128 of them (agy's are UUIDs).
func ValidID(conv string) bool { return false }

// FromEnv is the conversation and its server as an agy shell's
// environment says (getenv), ok when all three of
// ANTIGRAVITY_CONVERSATION_ID, _LS_ADDRESS and _CSRF_TOKEN are set and the
// id is valid.
func FromEnv(getenv func(string) string) (b Binding, ok bool) { return Binding{}, false }

// Bind records b (its server, when set) and adds names to it, keeping the
// names already there.
func Bind(base string, b Binding, names ...string) error { return errors.New("not built") }

// Load is conv's binding.
func Load(base, conv string) (Binding, bool) { return Binding{}, false }

// Named are the conversations bound to name, the newest first.
func Named(base, name string) []Binding { return nil }

// Unbind forgets conv's server (it is gone: refused) or, with all, the
// whole conversation (not found, or archived).
func Unbind(base, conv string, all bool) {}

// Liveness is what the conversation's Language Server said.
type Liveness struct {
	Live     bool
	RunState string // RUN_STATE_IDLE, RUN_STATE_RUNNING, ...
	Reason   string // why not live, for a receipt; never holds the token
	Gone     bool   // the server or conversation is gone: forget it
	All      bool   // with Gone: the conversation itself (not found, archived)
}

// Check asks b's Language Server for its conversation
// (ConversationService/GetConversation): live when it answers 200 for the
// same id, not archived.
func Check(ctx context.Context, b Binding, timeout time.Duration) Liveness {
	return Liveness{Reason: "not built"}
}

// Send hands message to b's conversation through `agy agentapi
// send-message`, with the server and token in that process's environment
// only. nil once agy says it sent it to that id.
func Send(ctx context.Context, b Binding, title, message string) error {
	return errors.New("not built")
}

// Deliver hands message to the newest live conversation bound to name:
// found is false when none is bound to name. A conversation is live only
// when its server answers for it (Check) before the send. item is staged
// in its inbox as file first and taken out again when the send fails.
func Deliver(ctx context.Context, base, name, file, message string, item any) (found bool, conv, via, reason string) {
	return false, "", "", ""
}

// InboxDir is conv's inbox.
func InboxDir(base, conv string) string { return "" }

// Stage writes item into conv's inbox as file.json.
func Stage(base, conv, file string, item any) error { return errors.New("not built") }

// Hinted reports whether conv was told how to bind, and marks it told.
func Hinted(base, conv string) bool { return false }

// TranscriptHas reports which tokens a step agy wrote to the conversation
// holds: SYSTEM_MESSAGE or USER_INPUT, never the model's own words
// (PLANNER_RESPONSE) or a tool's output (GENERIC). It reads the tail of
// the transcript (transcriptPath in a hook's payload).
func TranscriptHas(path string, tokens []string) map[string]bool { return map[string]bool{} }
