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
)

// 6stht9 check 3, end to end: in a temp HOME, PIG_HOME and HUG_HOME, a
// built hug runs `hug apps install` with the real pig on PATH; pig then
// lists hug's extension, and a real pig -p run (no -e: the extension
// loads from pig's settings) sends hug's recall to the model with the
// user's message. A second hug apps install says ok and runs no pig
// install. Runs where pig is installed; CI has no pig and skips it.
func TestPigExtensionInstalledByAppsRecalls(t *testing.T) {
	pig, err := exec.LookPath("pig")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("pig is not installed")
	}
	base := t.TempDir()
	if real, err := filepath.EvalSymlinks(base); err == nil {
		base = real
	}
	bin := filepath.Join(base, "bin")
	os.MkdirAll(bin, 0o755)
	buildHug(t, filepath.Join(bin, "hug"), "0.0.0-pigext")
	home, work, pigHome := filepath.Join(base, "home"), filepath.Join(base, "work"), filepath.Join(base, "pig")
	for _, d := range []string{home, work, filepath.Join(pigHome, "agent")} {
		os.MkdirAll(d, 0o755)
	}
	hugHome := filepath.Join(base, "mem")
	env := []string{"PATH=" + bin + string(os.PathListSeparator) + filepath.Dir(pig) + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + home, "USERPROFILE=" + home, "HUG_HOME=" + hugHome, "HUG_NO_EMBED=1", "HUG_SYNC=off",
		"JCODE_HOME=" + filepath.Join(home, "no-jcode"), "PIG_HOME=" + pigHome, "PIG_OFFLINE=1",
		"GOMAXPROCS=2", "GOFLAGS=-p=2", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
	for _, k := range []string{"GOCACHE", "GOMODCACHE", "GOPATH", "TMPDIR"} {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	run := func(name string, args ...string) string {
		t.Helper()
		c := exec.Command(name, args...)
		c.Dir, c.Env = work, env
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return string(out)
	}
	hug := filepath.Join(bin, "hug")
	run(hug, "mem", "remember", "Synthetic fact: the Tromsø office coffee machine needs descaling every Friday.")

	out := run(hug, "apps")
	if !strings.Contains(out, "PiG extension    missing") {
		t.Fatalf("hug apps before install:\n%s\nwant PiG extension missing", out)
	}
	out = run(hug, "apps", "install")
	t.Logf("hug apps install:\n%s", out)
	if !strings.Contains(out, "PiG extension    missing") || !strings.Contains(out, "-> installed") {
		t.Fatalf("hug apps install:\n%s\nwant PiG extension installed", out)
	}
	list := run(pig, "list", "-na")
	t.Logf("pig list -na:\n%s", list)
	if !strings.Contains(list, filepath.Join(hugHome, "data", "pig-extension")) {
		t.Fatalf("pig list -na after hug apps install:\n%s\nwant hug's extension under %s", list, filepath.Join(hugHome, "data", "pig-extension"))
	}
	out = run(hug, "apps", "install")
	if !strings.Contains(out, "PiG extension    ok") || strings.Contains(out, "-> installed") {
		t.Fatalf("second hug apps install:\n%s\nwant PiG extension ok, nothing installed", out)
	}

	var mu sync.Mutex
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		requests = append(requests, string(b))
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		for _, c := range []map[string]any{{"role": "assistant", "content": "DONE"}, {}} {
			finish := any(nil)
			if len(c) == 0 {
				finish = "stop"
			}
			j, _ := json.Marshal(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 0, "model": "m",
				"choices": []any{map[string]any{"index": 0, "delta": c, "finish_reason": finish}}})
			fmt.Fprintf(w, "data: %s\n\n", j)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	models, _ := json.Marshal(map[string]any{"providers": map[string]any{"fake": map[string]any{"baseUrl": srv.URL + "/v1", "api": "openai-completions", "apiKey": "x",
		"models": []any{map[string]any{"id": "m", "name": "m", "contextWindow": 100000, "maxTokens": 1000, "input": []string{"text"}}}}}})
	os.WriteFile(filepath.Join(pigHome, "agent", "models.json"), models, 0o600)

	cmd := exec.Command(pig, "-p", "--model", "fake/m", "--no-session", "--no-mcp", "-nc", "-ns", "-np",
		"When does the Tromsø office coffee machine need descaling?")
	cmd.Dir, cmd.Env = work, env
	done := make(chan struct{})
	var pout []byte
	go func() { pout, err = cmd.CombinedOutput(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Minute):
		cmd.Process.Kill()
		<-done
		t.Fatalf("pig -p did not finish in 5 minutes\n%s", pout)
	}
	if err != nil {
		t.Fatalf("pig -p: %v\n%s", err, pout)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("%d model requests, want 1\npig: %s", len(requests), pout)
	}
	t.Logf("model request 1:\n%s", lastMessages(requests[0]))
	const marker = "-- AI memory (muninn):"
	if strings.Count(requests[0], marker) != 1 || !strings.Contains(requests[0], "descaling every Friday") {
		t.Fatalf("model request 1 has no recall block from hug's installed extension:\n%s\npig: %s", lastMessages(requests[0]), pout)
	}
}
