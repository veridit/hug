// Package agytest fakes the two parts of Antigravity hug talks to
// (sqrsna), as agy 1.5.25 answered the probes in the design note: the
// conversation's Language Server (ConversationService/GetConversation)
// and `agy agentapi send-message`. Tests only.
package agytest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// LS is a Language Server as far as hug asks it: POST
// /product.v1.ConversationService/GetConversation with the CSRF token in
// x-antigravity-csrf-token; 401 without it or with another, 404 for an id
// it does not have, else the Conversation with its runState and
// annotations.archived.
type LS struct {
	srv   *httptest.Server
	token string
	mu    sync.Mutex
	convs map[string]conv
	Asked int
}

type conv struct {
	run      string
	archived bool
}

// NewLS starts a Language Server whose CSRF token is token.
func NewLS(t testing.TB, token string) *LS {
	t.Helper()
	ls := &LS{token: token, convs: map[string]conv{}}
	ls.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ls.mu.Lock()
		defer ls.mu.Unlock()
		ls.Asked++
		if r.URL.Path != "/product.v1.ConversationService/GetConversation" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Connect-Protocol-Version") != "1" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		if r.Header.Get("x-antigravity-csrf-token") != ls.token {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"code":"unauthenticated","message":"unauthenticated: invalid CSRF token"}`)
			return
		}
		var req struct {
			ID string `json:"conversationId"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		c, ok := ls.convs[req.ID]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"code":"not_found","message":"not_found: conversation `+req.ID+` not found"}`)
			return
		}
		ann := map[string]any{}
		if c.archived {
			ann["archived"] = true
		}
		json.NewEncoder(w).Encode(map[string]any{"id": req.ID, "annotations": ann, "state": map[string]any{"runState": c.run}})
	}))
	t.Cleanup(ls.srv.Close)
	return ls
}

// Addr is the server's host:port, as ANTIGRAVITY_LS_ADDRESS gives it.
func (ls *LS) Addr() string { return strings.TrimPrefix(ls.srv.URL, "http://") }

// Set makes conversation id exist with run state run.
func (ls *LS) Set(id, run string, archived bool) {
	ls.mu.Lock()
	ls.convs[id] = conv{run, archived}
	ls.mu.Unlock()
}

// Close stops the server: its port refuses.
func (ls *LS) Close() { ls.srv.Close() }

// ForgetConv makes the server not have conversation id (404).
func ForgetConv(ls *LS, id string) {
	ls.mu.Lock()
	delete(ls.convs, id)
	ls.mu.Unlock()
}

// AgentAPI writes a fake agy whose `agentapi send-message [--flags] ID
// CONTENT` answers as agy 1.5.25 does: exit 0 always; with token in its
// environment {"response":{"sendMessage":{"recipientId":ID,...}}} (also
// for an id no server has, as the real one), else {"response":{},"error":
// "... missing CSRF token"}. Each call goes to log, one line: the
// arguments, "|token=yes|no" (never the token) and "|ls=" the address;
// the content's newlines become spaces. When sent is not nil, each sent
// content is appended to that file as one JSON string per line.
func AgentAPI(t testing.TB, token string) (exe, log, sent string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake agentapi is a shell script")
	}
	dir := t.TempDir()
	exe, log, sent = filepath.Join(dir, "agy"), filepath.Join(dir, "calls.log"), filepath.Join(dir, "sent.txt")
	script := `#!/bin/sh
log='` + log + `'
sent='` + sent + `'
if [ "$ANTIGRAVITY_CSRF_TOKEN" = '` + token + `' ]; then tok=yes; else tok=no; fi
printf '%s|token=%s|ls=%s\n' "$(printf '%s ' "$@" | tr '\n' ' ' | sed 's/ $//')" "$tok" "$ANTIGRAVITY_LS_ADDRESS" >> "$log"
if [ "$1" != agentapi ] || [ "$2" != send-message ]; then echo '{"response":{},"error":"unknown"}'; exit 0; fi
shift 2
while [ "${1#--}" != "$1" ]; do shift; done
if [ "$tok" = no ]; then echo '{"response":{},"error":"rpc error: code = Unauthenticated desc = unauthenticated: missing CSRF token"}'; exit 0; fi
printf '%s\n----\n' "$2" >> "$sent"
printf '{"response":{"sendMessage":{"recipientId":"%s","content":"x"}}}\n' "$1"
`
	if err := os.WriteFile(exe, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe, log, sent
}

// Calls are the logged agentapi calls.
func Calls(log string) []string {
	b, _ := os.ReadFile(log)
	s := strings.TrimSpace(string(b))
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// Sent are the contents agentapi sent.
func Sent(sent string) []string {
	b, _ := os.ReadFile(sent)
	var out []string
	for _, m := range strings.Split(string(b), "\n----\n") {
		if strings.TrimSpace(m) != "" {
			out = append(out, m)
		}
	}
	return out
}

// Step is one transcript line as agy writes it (transcript_full.jsonl).
func Step(i int, typ, content string) string {
	b, _ := json.Marshal(map[string]any{"step_index": i, "source": "SYSTEM", "type": typ, "status": "DONE", "content": content})
	return string(b)
}

// Received appends a SYSTEM_MESSAGE step holding content to transcript,
// as agy does when a sent message reaches the conversation.
func Received(t testing.TB, transcript, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(transcript), 0o700)
	f, err := os.OpenFile(transcript, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.WriteString(Step(0, "SYSTEM_MESSAGE", "<SYSTEM_MESSAGE>\n[Message] sender=system content="+content+"\n</SYSTEM_MESSAGE>") + "\n")
}
