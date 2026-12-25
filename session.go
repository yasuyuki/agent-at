package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

var codexSessionLine = regexp.MustCompile(`^session id: ([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})$`)

// Claude's text output never names its session, so agent-at chooses the ID.
// Codex has no such option and prints its own. Wake sessions are not saved.
func assignSession(o options) options {
	if o.Agent == "claude" && !o.Wake && o.Resume == "" {
		o.SessionID = newSessionID()
	}
	return o
}

// newSessionID returns a random (version 4) UUID.
func newSessionID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // Never fails since Go 1.24.
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// launchedSession returns the session of a finished CLI, or "" if unknown.
func launchedSession(o options, stderrPath string) string {
	switch {
	case o.Wake:
		return ""
	case o.Agent == "codex":
		return codexSession(stderrPath)
	case o.Resume != "":
		return o.Resume
	default:
		return o.SessionID
	}
}

// codexSession reads the header that codex exec prints before the conversation:
// a version line, then settings between two "--------" lines. The prompt and
// replies follow it, so text there cannot be taken for the session ID.
func codexSession(stderrPath string) string {
	f, err := os.Open(stderrPath)
	if err != nil {
		return ""
	}
	defer f.Close()
	head, _ := io.ReadAll(io.LimitReader(f, 1<<20))
	previous, inHeader := "", false
	for _, line := range strings.Split(string(head), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "--------" {
			if inHeader {
				return ""
			}
			inHeader = strings.HasPrefix(previous, "OpenAI Codex")
		} else if inHeader {
			if m := codexSessionLine.FindStringSubmatch(line); m != nil {
				return m[1]
			}
		}
		previous = line
	}
	return ""
}
