package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// Opt-in: runs an installed Codex against a loopback server with an empty home,
// so it needs no account and sends nothing out. New Codex versions add context
// and tools by default; this shows whether wake still leaves them out.
func TestWakeCodexWire(t *testing.T) {
	exe := os.Getenv("AGENT_AT_WIRE_CODEX")
	if exe == "" {
		t.Skip("set AGENT_AT_WIRE_CODEX to an installed native Codex executable")
	}
	var mu sync.Mutex
	var bodies [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/responses") {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		for _, event := range []string{
			`{"type":"response.created","response":{"id":"r"}}`,
			`{"type":"response.output_item.done","item":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}}`,
			`{"type":"response.completed","response":{"id":"r","usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}}`,
		} {
			io.WriteString(w, "data: "+event+"\n\n")
		}
	}))
	defer server.Close()
	o, err := parseOptions([]string{"--wake", "--agent", "codex", "--agent-path", exe, "--at", time.Now().Add(time.Minute).Format("2006-01-02T15:04:05"), "--model", os.Getenv("AGENT_AT_WIRE_MODEL")}, time.Now(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	cmd, cleanup, err := prepareWake(o)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	last := len(cmd.Args) - 2
	args := append([]string{}, cmd.Args[1:last]...)
	for _, setting := range []string{"model_provider='wire'", "model_providers.wire.name='wire'", "model_providers.wire.base_url='" + server.URL + "/v1'", "model_providers.wire.wire_api='responses'"} {
		args = append(args, "-c", setting)
	}
	run := exec.Command(cmd.Path, append(args, cmd.Args[last:]...)...)
	run.Dir, run.Stdin = cmd.Dir, cmd.Stdin
	run.Env = append(cmd.Environ(), "CODEX_HOME="+t.TempDir())
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("codex: %v\n%s", err, out)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 {
		t.Fatalf("Codex sent %d model requests, want 1", len(bodies))
	}
	var request struct {
		Input []struct {
			Role    string `json:"role"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			Tools json.RawMessage `json:"tools"`
		} `json:"input"`
	}
	if err := json.Unmarshal(bodies[0], &request); err != nil {
		t.Fatal(err)
	}
	t.Logf("request body: %d bytes", len(bodies[0]))
	for _, item := range request.Input {
		var text strings.Builder
		for _, part := range item.Content {
			text.WriteString(part.Text)
		}
		t.Logf("%s: %d text bytes, %d tool bytes: %.80q", item.Role, text.Len(), len(item.Tools), text.String())
	}
	for _, unwanted := range []string{"spawn_agent", "multi_agent", "view_image", "image_gen", "<environment_context>", "<permissions instructions>", "<skills_instructions>", "AGENTS.md", "{ exec_command("} {
		if strings.Contains(string(bodies[0]), unwanted) {
			t.Errorf("wake request still carries %s", unwanted)
		}
	}
}
