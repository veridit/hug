package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/internal/gitquiet"
)

// ajfy9q check 2, end to end: a real pig -p run with hug's PiG extension
// (pig/hug) against a scripted model. Two user messages, each answered with
// a tool call and then text: four model requests. hug's recall reaches the
// model once per user message: the kettle note with the first message, the
// toner note with the second, and the turn after a tool call carries no new
// block. hug mem hook pig runs twice, never per tool call. Runs where pig is
// installed (Jørgen's machine); CI has no pig and skips it, and the
// extension's logic is tested in muninn/pigrecall.
func TestPigRecallOncePerUserMessage(t *testing.T) {
	pig, err := exec.LookPath("pig")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("pig is not installed")
	}
	ext, err := filepath.Abs(filepath.Join("..", "..", "pig", "hug"))
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	if real, err := filepath.EvalSymlinks(base); err == nil {
		base = real
	}
	bin := filepath.Join(base, "bin")
	os.MkdirAll(bin, 0o755)
	buildHug(t, filepath.Join(bin, "hug"), "0.0.0-pig")
	home, work, pigHome := filepath.Join(base, "home"), filepath.Join(base, "work"), filepath.Join(base, "pig")
	for _, d := range []string{home, work, filepath.Join(pigHome, "agent")} {
		os.MkdirAll(d, 0o755)
	}
	hugHome := filepath.Join(base, "mem")
	env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + home, "USERPROFILE=" + home,
		"HUG_HOME=" + hugHome, "HUG_NO_EMBED=1", "HUG_SYNC=off", "JCODE_HOME=" + filepath.Join(home, "no-jcode"),
		"PIG_HOME=" + pigHome, "GOMAXPROCS=2", "GOFLAGS=-p=2", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
	env = append(env, gitquiet.Env()...)
	for _, k := range []string{"GOCACHE", "GOMODCACHE", "GOPATH", "TMPDIR"} {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	for _, fact := range []string{"Synthetic fact: the Oslo office kettle boils at ninety degrees.", "Synthetic fact: the Bergen office printer takes toner cartridge TN-42."} {
		c := exec.Command(filepath.Join(bin, "hug"), "mem", "remember", fact)
		c.Dir, c.Env = work, env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("remember: %v\n%s", err, out)
		}
	}

	var mu sync.Mutex
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var req struct {
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		json.Unmarshal(b, &req)
		mu.Lock()
		requests = append(requests, string(b))
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		chunk := func(delta map[string]any, finish any) {
			c, _ := json.Marshal(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 0, "model": "m",
				"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}})
			fmt.Fprintf(w, "data: %s\n\n", c)
		}
		if n := len(req.Messages); n > 0 && req.Messages[n-1].Role == "tool" {
			chunk(map[string]any{"role": "assistant", "content": "DONE"}, nil)
			chunk(map[string]any{}, "stop")
		} else {
			args, _ := json.Marshal(map[string]string{"command": "echo hi"})
			chunk(map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": "call1", "type": "function",
				"function": map[string]any{"name": "bash", "arguments": string(args)}}}}, nil)
			chunk(map[string]any{}, "tool_calls")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	models, _ := json.Marshal(map[string]any{"providers": map[string]any{"fake": map[string]any{"baseUrl": srv.URL + "/v1", "api": "openai-completions", "apiKey": "x",
		"models": []any{map[string]any{"id": "m", "name": "m", "contextWindow": 100000, "maxTokens": 1000, "input": []string{"text"}}}}}})
	os.WriteFile(filepath.Join(pigHome, "agent", "models.json"), models, 0o600)

	cmd := exec.Command(pig, "-p", "--model", "fake/m", "--no-session", "-ne", "--no-mcp", "-nc", "-ns", "-np", "-e", ext,
		"What do we know about the Oslo office kettle?", "Which toner does the Bergen office printer take?")
	cmd.Dir, cmd.Env = work, env
	done := make(chan struct{})
	var out []byte
	go func() { out, err = cmd.CombinedOutput(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Minute):
		cmd.Process.Kill()
		<-done
		t.Fatalf("pig -p did not finish in 5 minutes\n%s", out)
	}
	if err != nil {
		t.Fatalf("pig -p: %v\n%s", err, out)
	}
	mu.Lock()
	defer mu.Unlock()
	const marker = "-- AI memory (muninn):"
	if len(requests) != 4 {
		t.Fatalf("%d model requests, want 4 (two user messages, each a tool call then text)\npig: %s", len(requests), out)
	}
	for i, want := range []struct {
		blocks int
		has    string
	}{{1, "kettle boils at ninety"}, {1, "kettle boils at ninety"}, {2, "toner cartridge TN-42"}, {2, "toner cartridge TN-42"}} {
		if n := strings.Count(requests[i], marker); n != want.blocks || !strings.Contains(requests[i], want.has) {
			t.Errorf("model request %d: %d recall blocks, %q there %v; want %d blocks with it\n%s", i+1, n, want.has, strings.Contains(requests[i], want.has), want.blocks, lastMessages(requests[i]))
		}
	}
	log, _ := os.ReadFile(filepath.Join(hugHome, "data", "hook.log"))
	// The first run also logs the name hug gave the session (je6dqa).
	if n := strings.Count(string(log), ": msg="); n != 2 {
		t.Errorf("hug mem hook pig ran %d times, want 2 (once per user message)\nhook.log:\n%s", n, log)
	}
}

// lastMessages is a request's messages after the system prompt, short.
func lastMessages(body string) string {
	var req struct {
		Messages []map[string]any `json:"messages"`
	}
	json.Unmarshal([]byte(body), &req)
	var b strings.Builder
	for _, m := range req.Messages {
		if m["role"] == "system" {
			continue
		}
		c, _ := json.Marshal(m["content"])
		s := string(c)
		if len(s) > 160 {
			s = s[:160] + "..."
		}
		fmt.Fprintf(&b, "  %v: %s\n", m["role"], s)
	}
	return b.String()
}
