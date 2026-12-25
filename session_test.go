package main

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const testSession = "01a2ab02-e097-7e31-8af9-d9163ea22635"

func TestCodexSessionComesOnlyFromHeader(t *testing.T) {
	const other = "11111111-2222-7333-8444-555555555555"
	header := "OpenAI Codex v0.179.0\n--------\nworkdir: /work\nsession id: " + testSession + "\n--------\nuser\n"
	noID := "OpenAI Codex v0.179.0\n--------\nworkdir: /work\n--------\nuser\n"
	for _, tc := range []struct{ name, log, want string }{
		{"header", header, testSession},
		{"windows line ends", strings.ReplaceAll(header, "\n", "\r\n"), testSession},
		{"notice before header", "{\"notice\": {}}\n" + header, testSession},
		{"prompt repeats the line", header + "session id: " + other + "\n", testSession},
		{"only the prompt has it", noID + "--------\nsession id: " + other + "\n--------\n", ""},
		{"no header", "error\n--------\nsession id: " + other + "\n--------\n", ""},
		{"not an ID", strings.Replace(header, testSession, "none", 1), ""},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "stderr.log")
			if err := os.WriteFile(path, []byte(tc.log), 0600); err != nil {
				t.Fatal(err)
			}
			if got := codexSession(path); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// executeForResult runs one saved job and returns the raw and decoded result.
func executeForResult(t *testing.T, s jobStore, o options, launch func(persistentJob, io.Writer, io.Writer) (int, string)) (string, jobResult) {
	t.Helper()
	j, err := s.register(o, os.Environ())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.execute(j.ID, o.At, launch); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.root, j.ID, "result.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var result jobResult
	if err = readJSON(path, &result); err != nil {
		t.Fatal(err)
	}
	return string(raw), result
}

// The recorded ID is the one the CLI received or printed, even if it failed.
func TestPersistRecordsSession(t *testing.T) {
	uuid4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	t.Setenv("AGENT_AT_TEST_FAIL", "1")
	for _, tc := range []struct{ name, agent, resume string }{
		{"claude new", "claude", ""},
		{"claude resume", "claude", testSession},
		{"codex new", "codex", ""},
		{"codex resume", "codex", testSession},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, o := testJobStore(t)
			o.Agent, o.Resume = tc.agent, tc.resume
			if tc.resume != "" {
				o.Prompt = "resume"
			}
			var stdout string
			_, result := executeForResult(t, s, o, func(j persistentJob, out, errout io.Writer) (int, string) {
				if tc.agent == "codex" {
					_, _ = io.WriteString(errout, "OpenAI Codex v0.179.0\n--------\nsession id: "+testSession+"\n--------\n")
				}
				code, kind := launchPersistent(j, out, errout)
				raw, err := os.ReadFile(filepath.Join(s.root, j.ID, "stdout.log"))
				if err != nil {
					t.Error(err)
				}
				stdout = string(raw)
				return code, kind
			})
			if result.Kind != "cli_failed" || result.ExitCode != 23 {
				t.Fatalf("%+v", result)
			}
			if tc.name == "claude new" {
				if !uuid4.MatchString(result.SessionID) || !strings.Contains(stdout, `"--session-id","`+result.SessionID+`"`) {
					t.Fatalf("session %q not passed to the CLI: %s", result.SessionID, stdout)
				}
				return
			}
			if result.SessionID != testSession || strings.Contains(stdout, "--session-id") {
				t.Fatalf("session %q, CLI received %s", result.SessionID, stdout)
			}
		})
	}
}

func TestPersistOmitsUnknownSession(t *testing.T) {
	header := "OpenAI Codex v0.179.0\n--------\nsession id: " + testSession + "\n--------\n"
	for _, tc := range []struct {
		name, agent, kind, stderr string
		wake                      bool
	}{
		{"claude never started", "claude", "launch_failed", "", false},
		{"codex without header", "codex", "cli_failed", "error\n", false},
		{"unsaved codex wake", "codex", "cli_success", header, true},
		{"unsaved claude wake", "claude", "cli_success", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, o := testJobStore(t)
			o.Agent = tc.agent
			if tc.wake {
				o.Wake, o.WakeText, o.WakeTimeout, o.AddDirs = true, "ok", 1, nil
				o.Prompt = wakePrompt(o.WakeText)
			}
			raw, _ := executeForResult(t, s, o, func(_ persistentJob, _, errout io.Writer) (int, string) {
				_, _ = io.WriteString(errout, tc.stderr)
				return 1, tc.kind
			})
			if strings.Contains(raw, "session_id") {
				t.Fatal(raw)
			}
		})
	}
}
