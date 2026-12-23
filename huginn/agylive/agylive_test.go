package agylive

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agylive/agytest"
)

const conv = "2a281348-e49c-428c-95d3-eb47f934860d"

// sqrsna check 2 / mutant (c): a conversationId that is a path is never a
// file name: ValidID refuses it, FromEnv does not bind it, Bind writes
// nothing for it, inside base or outside.
func TestConversationIDIsNeverAPath(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "data", "antigravity")
	for _, bad := range []string{"", ".", "..", "../x", "../../x", "a/b", `a\b`, `..\x`, "x/../../y", "a b", strings.Repeat("a", 129), "a\x00b"} {
		if ValidID(bad) {
			t.Fatalf("ValidID(%q) = true", bad)
		}
		env := map[string]string{"ANTIGRAVITY_CONVERSATION_ID": bad, "ANTIGRAVITY_LS_ADDRESS": "127.0.0.1:1", "ANTIGRAVITY_CSRF_TOKEN": "t"}
		if _, ok := FromEnv(func(k string) string { return env[k] }); ok {
			t.Fatalf("FromEnv bound conversationId %q", bad)
		}
		if err := Bind(base, Binding{Conversation: bad, LSAddress: "127.0.0.1:1", CSRFToken: "t"}, "wolf"); err == nil {
			t.Fatalf("Bind(%q) took it", bad)
		}
		if err := Stage(base, bad, "x", map[string]string{"a": "b"}); err == nil {
			t.Fatalf("Stage(%q) took it", bad)
		}
		HintedRun(base, bad, 1)
		Unbind(base, bad, true)
	}
	// Nothing was written anywhere under root.
	filepath.Walk(root, func(p string, fi os.FileInfo, _ error) error {
		if fi != nil && !fi.IsDir() {
			t.Fatalf("a refused id wrote %s", p)
		}
		return nil
	})
	for _, good := range []string{conv, "c-1", "A9"} {
		if !ValidID(good) {
			t.Fatalf("ValidID(%q) = false", good)
		}
	}
}

// sqrsna check 2: the binding (with the CSRF token) is 0600 in a 0700
// folder; names add up; Named finds it; FromEnv reads an agy shell.
func TestBindingIsPrivateAndNamed(t *testing.T) {
	base := filepath.Join(t.TempDir(), "antigravity")
	env := map[string]string{"ANTIGRAVITY_CONVERSATION_ID": conv, "ANTIGRAVITY_LS_ADDRESS": "localhost:53945", "ANTIGRAVITY_CSRF_TOKEN": "tok-1", "ANTIGRAVITY_AGENTAPI_EXE": "/x/agy", "ANTIGRAVITY_APP_DATA_DIR": "/x/app"}
	b, ok := FromEnv(func(k string) string { return env[k] })
	if !ok || b.Conversation != conv || b.LSAddress != "localhost:53945" || b.CSRFToken != "tok-1" || b.AgentAPI != "/x/agy" || !b.Bound() {
		t.Fatalf("FromEnv: %+v %v", b, ok)
	}
	if _, ok := FromEnv(func(k string) string {
		if k == "ANTIGRAVITY_CSRF_TOKEN" {
			return ""
		}
		return env[k]
	}); ok {
		t.Fatal("FromEnv without a token bound it")
	}
	if err := Bind(base, Binding{Conversation: conv}, "wolf"); err != nil {
		t.Fatal(err)
	}
	if got, _ := Load(base, conv); got.Bound() || len(got.Names) != 1 {
		t.Fatalf("a name-only binding: %+v", got)
	}
	if err := Bind(base, b, "Wolf", "crab"); err != nil {
		t.Fatal(err)
	}
	got, ok := Load(base, conv)
	if !ok || !got.Bound() || strings.Join(got.Names, ",") != "wolf,crab" {
		t.Fatalf("after binding the server: %+v", got)
	}
	if n := Named(base, "WOLF"); len(n) != 1 || n[0].Conversation != conv {
		t.Fatalf("Named(WOLF) = %+v", n)
	}
	if n := Named(base, "fox"); len(n) != 0 {
		t.Fatalf("Named(fox) = %+v", n)
	}
	if runtime.GOOS != "windows" {
		var files int
		filepath.Walk(base, func(p string, fi os.FileInfo, _ error) error {
			switch {
			case fi.IsDir() && fi.Mode().Perm() != 0o700:
				t.Fatalf("%s is %v, want 0700", p, fi.Mode().Perm())
			case !fi.IsDir() && fi.Mode().Perm() != 0o600:
				t.Fatalf("%s is %v, want 0600", p, fi.Mode().Perm())
			case !fi.IsDir():
				files++
			}
			return nil
		})
		if files != 1 {
			t.Fatalf("%d files under %s, want the one binding", files, base)
		}
	}
	// Refused: the server is forgotten, the names stay.
	Unbind(base, conv, false)
	if got, ok := Load(base, conv); !ok || got.Bound() || len(got.Names) != 2 {
		t.Fatalf("after Unbind(server): %+v %v", got, ok)
	}
	Unbind(base, conv, true)
	if _, ok := Load(base, conv); ok {
		t.Fatal("Unbind(all) left the binding")
	}
}

// sqrsna check 3 (hug's side): liveness is the server answering
// GetConversation for that id, not archived; each other answer says why,
// and never with the token.
func TestCheckIsTheServerAnswering(t *testing.T) {
	ls := agytest.NewLS(t, "tok-live")
	ls.Set(conv, "RUN_STATE_IDLE", false)
	ls.Set("busy-1", "RUN_STATE_RUNNING", false)
	ls.Set("arch-1", "RUN_STATE_IDLE", true)
	ctx := context.Background()
	b := Binding{Conversation: conv, LSAddress: ls.Addr(), CSRFToken: "tok-live"}
	if l := Check(ctx, b, 2*time.Second); !l.Live || l.RunState != "RUN_STATE_IDLE" || l.Gone {
		t.Fatalf("idle: %+v", l)
	}
	b.Conversation = "busy-1"
	if l := Check(ctx, b, 2*time.Second); !l.Live || l.RunState != "RUN_STATE_RUNNING" {
		t.Fatalf("running: %+v", l)
	}
	for _, c := range []struct {
		name string
		b    Binding
		all  bool
		why  string
	}{
		{"archived", Binding{Conversation: "arch-1", LSAddress: ls.Addr(), CSRFToken: "tok-live"}, true, "archived"},
		{"not found", Binding{Conversation: "gone-1", LSAddress: ls.Addr(), CSRFToken: "tok-live"}, true, "not found"},
		{"stale token", Binding{Conversation: conv, LSAddress: ls.Addr(), CSRFToken: "tok-old"}, false, "token"},
		{"refused", Binding{Conversation: conv, LSAddress: "127.0.0.1:1", CSRFToken: "tok-live"}, false, "refused"},
	} {
		l := Check(ctx, c.b, 2*time.Second)
		if l.Live || l.Reason == "" || !strings.Contains(l.Reason, c.why) {
			t.Fatalf("%s: %+v, want not live saying %q", c.name, l, c.why)
		}
		if strings.Contains(l.Reason, "tok-") {
			t.Fatalf("%s: the reason holds the token: %q", c.name, l.Reason)
		}
		if c.all && (!l.Gone || !l.All) {
			t.Fatalf("%s: %+v, want the conversation forgotten (Gone, All)", c.name, l)
		}
	}
	if l := Check(ctx, Binding{Conversation: conv}, time.Second); l.Live || !strings.Contains(l.Reason, "not bound") {
		t.Fatalf("no server bound: %+v", l)
	}
}

// sqrsna check 3 / mutant (a): Deliver sends only after the server says
// the conversation is there. agentapi "sends" to any id (agy 1.5.25 does),
// so a send alone proves nothing: not found, archived, refused and a
// stale token are each not delivered, agentapi is not run, and the staged
// item is taken out again. A live one is sent once, the token in
// agentapi's env, never in its arguments.
func TestDeliverOnlyToALiveConversation(t *testing.T) {
	ls := agytest.NewLS(t, "tok-live")
	exe, log, _ := agytest.AgentAPI(t, "tok-live")
	base := filepath.Join(t.TempDir(), "antigravity")
	ctx := context.Background()
	item := map[string]any{"task": "abc123", "kind": "request", "n": 1}
	bind := func(c, token string) {
		t.Helper()
		if err := Bind(base, Binding{Conversation: c, LSAddress: ls.Addr(), CSRFToken: token, AgentAPI: exe}, "wolf"); err != nil {
			t.Fatal(err)
		}
	}
	if found, _, _, _ := Deliver(ctx, base, "wolf", "abc123-request-1", "hello [tok1]", item, anywhere); found {
		t.Fatal("found a conversation for wolf with none bound")
	}
	for _, c := range []struct {
		name, conv, token string
		archived, add     bool
		why               string
	}{
		{"not found", "c-404", "tok-live", false, false, "not found"},
		{"archived", "c-arch", "tok-live", true, true, "archived"},
		{"stale token", "c-tok", "tok-old", false, true, "token"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, b := range Named(base, "wolf") {
				Unbind(base, b.Conversation, true)
			}
			if c.add {
				ls.Set(c.conv, "RUN_STATE_IDLE", c.archived)
			}
			bind(c.conv, c.token)
			found, got, _, reason := Deliver(ctx, base, "wolf", "abc123-request-1", "hello [tok1]", item, anywhere)
			if !found || got != "" || !strings.Contains(reason, c.why) || !strings.Contains(reason, c.conv) {
				t.Fatalf("Deliver: found=%v conv=%q reason=%q, want not delivered naming %s and %q", found, got, reason, c.conv, c.why)
			}
			if n := agytest.Calls(log); len(n) != 0 {
				t.Fatalf("agentapi ran for a conversation the server did not answer for: %q", n)
			}
			if ents, _ := os.ReadDir(InboxDir(base, c.conv)); len(ents) != 0 {
				t.Fatalf("the inbox kept %d items after a failed delivery", len(ents))
			}
		})
	}
	// Live, idle.
	for _, b := range Named(base, "wolf") {
		Unbind(base, b.Conversation, true)
	}
	ls.Set(conv, "RUN_STATE_IDLE", false)
	bind(conv, "tok-live")
	found, got, via, reason := Deliver(ctx, base, "wolf", "abc123-request-1", "hello [tok1]", item, anywhere)
	if !found || got != conv || reason != "" || !strings.Contains(via, ls.Addr()) || !strings.Contains(via, "RUN_STATE_IDLE") {
		t.Fatalf("live: found=%v conv=%q via=%q reason=%q", found, got, via, reason)
	}
	cs := agytest.Calls(log)
	if len(cs) != 1 || !strings.HasPrefix(cs[0], "agentapi send-message ") || !strings.Contains(cs[0], conv+" hello [tok1]|token=yes|ls="+ls.Addr()) {
		t.Fatalf("agentapi calls: %q", cs)
	}
	if strings.Contains(cs[0], "tok-live") {
		t.Fatalf("the token was in agentapi's arguments: %q", cs[0])
	}
	if ents, _ := os.ReadDir(InboxDir(base, conv)); len(ents) != 1 {
		t.Fatalf("the delivered item is not in the conversation's inbox (%d files)", len(ents))
	}
	// Gone: refused forgets the server, keeps the conversation's names.
	ls.Close()
	found, _, _, reason = Deliver(ctx, base, "wolf", "abc123-request-2", "again [tok2]", item, anywhere)
	if !found || !strings.Contains(reason, "refused") {
		t.Fatalf("server gone: found=%v reason=%q", found, reason)
	}
	if b, ok := Load(base, conv); !ok || b.Bound() || len(b.Names) == 0 {
		t.Fatalf("after refused: %+v %v, want names kept and the server forgotten", b, ok)
	}
	if n := agytest.Calls(log); len(n) != 1 {
		t.Fatalf("agentapi ran again for a server that refused: %q", n)
	}
}

// agentapi's own error (it exits 0) is a failed send.
func TestSendReadsAgentAPIsError(t *testing.T) {
	exe, _, _ := agytest.AgentAPI(t, "tok-right")
	err := Send(context.Background(), Binding{Conversation: conv, LSAddress: "127.0.0.1:9", CSRFToken: "tok-wrong", AgentAPI: exe}, "hug", "m")
	if err == nil || !strings.Contains(err.Error(), "CSRF") || strings.Contains(err.Error(), "tok-") {
		t.Fatalf("Send with a wrong token: %v, want agentapi's error without the token", err)
	}
	if err := Send(context.Background(), Binding{Conversation: conv, LSAddress: "127.0.0.1:9", CSRFToken: "tok-right", AgentAPI: exe}, "hug", "m"); err != nil {
		t.Fatalf("Send: %v", err)
	}
}

// sqrsna check 4: a token counts when a step agy wrote to the conversation
// (SYSTEM_MESSAGE: a sent message; USER_INPUT) holds it, never the
// model's words (PLANNER_RESPONSE) or a tool's output (GENERIC) quoting it.
func TestTranscriptHasOnlyMessagesToTheConversation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "transcript_full.jsonl")
	step := agytest.Step
	lines := []string{
		step(0, "USER_INPUT", "<USER_REQUEST>do it [hug abc request 2 u1]</USER_REQUEST>"),
		step(1, "PLANNER_RESPONSE", "I will quote [hug abc request 1 p1] and [hug abc answer 1 g1]"),
		step(2, "GENERIC", "Command output: [hug abc answer 1 g1]"),
		step(3, "SYSTEM_MESSAGE", "<SYSTEM_MESSAGE>\n[Message] timestamp=2026-12-08T04:59:15Z sender=system priority=MESSAGE_PRIORITY_HIGH content=hug: jhf wrote request 3 [hug abc request 3 s1]\n</SYSTEM_MESSAGE>"),
	}
	os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
	got := TranscriptHas(p, []string{"hug abc request 1 p1", "hug abc answer 1 g1", "hug abc request 2 u1", "hug abc request 3 s1", "hug abc request 9 none"})
	want := map[string]bool{"hug abc request 2 u1": true, "hug abc request 3 s1": true}
	if len(got) != len(want) {
		t.Fatalf("TranscriptHas = %v, want %v", got, want)
	}
	for k := range want {
		if !got[k] {
			t.Fatalf("TranscriptHas = %v, want %v", got, want)
		}
	}
	if m := TranscriptHas(filepath.Join(t.TempDir(), "none.jsonl"), []string{"x"}); len(m) != 0 {
		t.Fatalf("a missing transcript: %v", m)
	}
}

// The bind hint is said once per conversation and agy run (8bmevh).
func TestHintedOncePerRun(t *testing.T) {
	base := filepath.Join(t.TempDir(), "antigravity")
	if HintedRun(base, conv, 100) {
		t.Fatal("first HintedRun said already told")
	}
	if !HintedRun(base, conv, 100) {
		t.Fatal("second HintedRun, same run, said not told")
	}
	if HintedRun(base, conv, 200) {
		t.Fatal("a new agy run counted as told")
	}
	if !HintedRun(base, conv, 200) {
		t.Fatal("the new run, asked again, said not told")
	}
	if HintedRun(base, "other-1", 200) {
		t.Fatal("another conversation counted as told")
	}
}

// fakeAgy writes an agy whose agentapi prints answer (exit 0), as a
// misbehaving or erroring agy would.
func fakeAgy(t *testing.T, answer string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake agentapi is a shell script")
	}
	exe := filepath.Join(t.TempDir(), "agy")
	script := "#!/bin/sh\ncat <<'JSON'\n" + answer + "\nJSON\n"
	if err := os.WriteFile(exe, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

// crab's review (mutant scrub): an error from the server or from agentapi
// that echoes the CSRF token reaches the reason and the receipt as
// "[token]", never as the token.
func TestErrorsNeverCarryTheToken(t *testing.T) {
	const tok = "tok-echoed-7f3a"
	exe := fakeAgy(t, `{"response":{},"error":"rpc error: invalid CSRF token `+tok+` for this server"}`)
	err := Send(context.Background(), Binding{Conversation: conv, LSAddress: "127.0.0.1:9", CSRFToken: tok, AgentAPI: exe}, "hug", "m")
	if err == nil || strings.Contains(err.Error(), tok) || !strings.Contains(err.Error(), "[token]") {
		t.Fatalf("Send: %v, want agentapi's error with [token] in place of the token", err)
	}
	// A server that hangs up mid-answer: the client error names the
	// request, which never holds the token; scrub still runs on it.
	if s := scrub("x "+tok+" y", tok); s != "x [token] y" {
		t.Fatalf("scrub: %q", s)
	}
	base := filepath.Join(t.TempDir(), "antigravity")
	ls := agytest.NewLS(t, tok)
	ls.Set(conv, "RUN_STATE_IDLE", false)
	if err := Bind(base, Binding{Conversation: conv, LSAddress: ls.Addr(), CSRFToken: tok, AgentAPI: exe}, "wolf"); err != nil {
		t.Fatal(err)
	}
	found, got, _, reason := Deliver(context.Background(), base, "wolf", "abc123-request-1", "m", map[string]any{"task": "abc123"}, anywhere)
	if !found || got != "" || strings.Contains(reason, tok) || !strings.Contains(reason, "[token]") {
		t.Fatalf("Deliver: found=%v conv=%q reason=%q, want not delivered with [token]", found, got, reason)
	}
}

// crab's review (mutant otherconv): a 200 for another conversation is not
// this one live.
func TestCheckRefusesAnAnswerForAnotherConversation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"id":"someone-else","annotations":{},"state":{"runState":"RUN_STATE_IDLE"}}`)
	}))
	t.Cleanup(srv.Close)
	b := Binding{Conversation: conv, LSAddress: strings.TrimPrefix(srv.URL, "http://"), CSRFToken: "tok"}
	if l := Check(context.Background(), b, 2*time.Second); l.Live || !strings.Contains(l.Reason, "answered for another conversation") {
		t.Fatalf("Check: %+v, want not live: answered for another conversation", l)
	}
}

// crab's review (mutants recipient, stagekept): agentapi saying it sent to
// another recipient is a failed send; Deliver then records nothing as
// delivered and takes the staged item out of the inbox, so no later
// transcript scan can acknowledge what was never sent.
func TestSendToAnotherRecipientIsNotDelivered(t *testing.T) {
	exe := fakeAgy(t, `{"response":{"sendMessage":{"recipientId":"someone-else","content":"x"}}}`)
	err := Send(context.Background(), Binding{Conversation: conv, LSAddress: "127.0.0.1:9", CSRFToken: "tok", AgentAPI: exe}, "hug", "m")
	if err == nil || !strings.Contains(err.Error(), "someone-else") {
		t.Fatalf("Send: %v, want an error naming the other recipient", err)
	}
	base := filepath.Join(t.TempDir(), "antigravity")
	ls := agytest.NewLS(t, "tok")
	ls.Set(conv, "RUN_STATE_IDLE", false)
	if err := Bind(base, Binding{Conversation: conv, LSAddress: ls.Addr(), CSRFToken: "tok", AgentAPI: exe}, "wolf"); err != nil {
		t.Fatal(err)
	}
	found, got, _, reason := Deliver(context.Background(), base, "wolf", "abc123-request-1", "m", map[string]any{"task": "abc123"}, anywhere)
	if !found || got != "" || !strings.Contains(reason, "someone-else") {
		t.Fatalf("Deliver: found=%v conv=%q reason=%q, want not delivered", found, got, reason)
	}
	if ents, _ := os.ReadDir(InboxDir(base, conv)); len(ents) != 0 {
		t.Fatalf("the inbox kept %d staged items after the send failed", len(ents))
	}
	if len(Inbox(base, conv)) != 0 {
		t.Fatal("Inbox lists an item that was never sent")
	}
}

// j2ks7d (crab 16:19Z): a resumed conversation runs in a new agy, whose
// server has a new port; the server hug knows was the quit agy's. When
// the hook sees another agy run the conversation, Seen forgets that
// server (address and token), so hug does not probe a dead port and calls
// the conversation dead; the next hug command in its shell binds the new
// one. Its names stay. The same agy, or the first agy hug's hook sees of a
// conversation a hug command bound, keeps the server.
func TestSeenForgetsTheQuitAgysServer(t *testing.T) {
	base := filepath.Join(t.TempDir(), "antigravity")
	srv := Binding{Conversation: conv, LSAddress: "localhost:55470", CSRFToken: "tok-1", AgentAPI: "/x/agy", AppDataDir: "/x/app"}
	if err := Bind(base, srv, "lynx"); err != nil {
		t.Fatal(err)
	}
	if err := Seen(base, conv, 100, "/x/t1.jsonl", "/repo"); err != nil {
		t.Fatal(err)
	}
	if b, _ := Load(base, conv); b.AgyPID != 100 || b.LSAddress != srv.LSAddress || b.CSRFToken != srv.CSRFToken {
		t.Fatalf("first agy seen of a bound conversation: %+v, want agy 100 and server %s kept", b, srv.LSAddress)
	}
	if err := Seen(base, conv, 100, "/x/t2.jsonl", "/repo2"); err != nil {
		t.Fatal(err)
	}
	if b, _ := Load(base, conv); b.AgyPID != 100 || b.Transcript != "/x/t2.jsonl" || b.LSAddress != srv.LSAddress || b.CSRFToken != srv.CSRFToken {
		t.Fatalf("same agy, new transcript: %+v, want the server kept", b)
	}
	if err := Seen(base, conv, 200, "/x/t2.jsonl", "/repo2"); err != nil {
		t.Fatal(err)
	}
	b, _ := Load(base, conv)
	if b.AgyPID != 200 || b.LSAddress != "" || b.CSRFToken != "" || b.Bound() {
		t.Fatalf("resumed in agy 200: %+v, want agy 200 and no server (localhost:55470 was agy 100's)", b)
	}
	if len(b.Names) != 1 || b.Names[0] != "lynx" {
		t.Errorf("resumed in agy 200: names %v, want [lynx] kept", b.Names)
	}
	// Its next hug command binds the new server, and the same agy keeps it.
	if err := Bind(base, Binding{Conversation: conv, LSAddress: "localhost:62748", CSRFToken: "tok-2"}); err != nil {
		t.Fatal(err)
	}
	if err := Seen(base, conv, 200, "/x/t2.jsonl", "/repo3"); err != nil {
		t.Fatal(err)
	}
	if b, _ := Load(base, conv); b.LSAddress != "localhost:62748" || b.CSRFToken != "tok-2" {
		t.Fatalf("agy 200 after its hug command: %+v, want server localhost:62748 kept", b)
	}
}

// anywhere: every folder is the board's (these tests are about liveness,
// not the repository: 1kgdex's tests are in huginn/internal/cli).
func anywhere(string) bool { return true }
