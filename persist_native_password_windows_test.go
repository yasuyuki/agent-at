//go:build windows

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"
)

const consolePromptHelper = "AGENT_AT_TEST_CONSOLE_PROMPT"

// The prompt reads a real console, so a helper process gets its own hidden one
// and types into it. The screen must show the prompt and never the password.
func TestLogonPasswordPromptDoesNotEcho(t *testing.T) {
	const secret = "typed Pässword 日本"
	if os.Getenv(consolePromptHelper) == "1" {
		typeIntoConsolePrompt(t, secret)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestLogonPasswordPromptDoesNotEcho$", "-test.v")
	cmd.Env = append(os.Environ(), consolePromptHelper+"=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x10}
	out, err := cmd.CombinedOutput()
	if err != nil || !bytes.Contains(out, []byte("prompt read the typed password")) {
		t.Fatalf("console prompt helper: %v\n%s", err, out)
	}
}

func typeIntoConsolePrompt(t *testing.T, secret string) {
	in, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	screen, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	type keyEvent struct {
		eventType, _              uint16
		down                      int32
		repeat, key, scan, letter uint16
		control                   uint32
	}
	var events []keyEvent
	for _, unit := range utf16.Encode([]rune(secret + "\r")) {
		events = append(events, keyEvent{eventType: 1, down: 1, repeat: 1, letter: unit})
	}
	var written uint32
	if ok, _, err := kernel32.NewProc("WriteConsoleInputW").Call(in.Fd(), uintptr(unsafe.Pointer(&events[0])), uintptr(len(events)), uintptr(unsafe.Pointer(&written))); ok == 0 || int(written) != len(events) {
		t.Fatalf("type into console: %d of %d: %v", written, len(events), err)
	}
	mode := func() (value uint32) {
		if ok, _, err := kernel32.NewProc("GetConsoleMode").Call(in.Fd(), uintptr(unsafe.Pointer(&value))); ok == 0 {
			t.Fatal(err)
		}
		return value
	}
	before := mode()
	stdin, stderr := os.Stdin, os.Stderr
	os.Stdin, os.Stderr = in, screen
	got, err := promptLogonPassword()
	os.Stdin, os.Stderr = stdin, stderr
	if err != nil || got != secret {
		t.Fatalf("prompt returned the typed text: %v, error: %v", got == secret, err)
	}
	if mode() != before {
		t.Fatal("prompt left the console mode changed")
	}
	cells := make([]uint16, 4000)
	var read uint32
	if ok, _, err := kernel32.NewProc("ReadConsoleOutputCharacterW").Call(screen.Fd(), uintptr(unsafe.Pointer(&cells[0])), uintptr(len(cells)), 0, uintptr(unsafe.Pointer(&read))); ok == 0 {
		t.Fatal(err)
	}
	shown := string(utf16.Decode(cells[:read]))
	if !strings.Contains(shown, "Windows password for ") {
		t.Fatal("the prompt is not on the screen, so the echo check proves nothing")
	}
	if strings.Contains(shown, "typed") {
		t.Fatal("the console echoed the password")
	}
	t.Log("prompt read the typed password")
}

// Opt-in, for a disposable account only: CI runs it as a user that never signed
// in, and the test finally changes that account's password.
func TestPersistentPasswordLogonNative(t *testing.T) {
	password := os.Getenv("AGENT_AT_NATIVE_DISPOSABLE_PASSWORD")
	if password == "" {
		t.Skip("set AGENT_AT_NATIVE_DISPOSABLE_PASSWORD in a session of a disposable, signed-out account")
	}
	os.Unsetenv("AGENT_AT_NATIVE_DISPOSABLE_PASSWORD")
	root := nativeRepositoryRoot(t)
	bin := t.TempDir()
	app, fake := filepath.Join(bin, "agent-at.exe"), filepath.Join(bin, "persist-agent.exe")
	nativeGoBuild(t, root, app, ".")
	nativeGoBuild(t, root, fake, "./testdata/persist-agent")
	store, err := openJobStore()
	if err != nil {
		t.Fatal(err)
	}
	store.launcher = app
	restore := readLogonPassword
	defer func() { readLogonPassword = restore }()
	register := func(logon, typed string, due time.Time) (persistentJob, error) {
		readLogonPassword = func() (string, error) { return typed, nil }
		return store.register(options{Persist: true, Headless: true, Logon: logon, Agent: "codex", Executable: fake, CD: t.TempDir(), Prompt: "native fixture", At: due.Truncate(time.Second)}, os.Environ())
	}
	remove := func(id string) {
		if out, err := exec.Command(app, "--remove", id).CombinedOutput(); err != nil {
			t.Errorf("remove %s: %v\n%s", id, err, out)
		}
		if err := store.tasks.Read(taskSpec{ID: id, SID: store.sid}); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("OS task %s after removal: %v", id, err)
		}
	}
	present := func(id, name string) bool {
		found, err := exists(filepath.Join(store.root, id, name))
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	mustRegister := func(logon string, due time.Time) string {
		j, err := register(logon, password, due)
		if err != nil {
			t.Fatalf("register %s: %v", logon, err)
		}
		t.Cleanup(func() { remove(j.ID) })
		return j.ID
	}

	if _, err := register(logonPassword, password+"x", time.Now().Add(time.Minute)); !errors.Is(err, errorLogonFailure) || strings.Contains(err.Error(), password) {
		t.Fatalf("wrong password error matched the refused logon: %v", errors.Is(err, errorLogonFailure))
	}
	if entries, err := os.ReadDir(store.root); err != nil || len(entries) != 0 {
		t.Fatalf("wrong password left %d job directories: %v", len(entries), err)
	}

	due := time.Now().Add(20 * time.Second)
	runs, needsSession := mustRegister(logonPassword, due), mustRegister(logonInteractive, due)
	afterChange := due.Add(20 * time.Second)
	stale := mustRegister(logonPassword, afterChange)
	for _, id := range []string{runs, needsSession, stale} {
		xml, err := runTaskPowerShell(taskRequest{Operation: "read", Name: taskName(taskSpec{ID: id, SID: store.sid})})
		if err != nil {
			t.Fatal(err)
		}
		_, principal, _ := strings.Cut(xml, "<Principals>")
		principal, _, _ = strings.Cut(principal, "</Principals>")
		t.Logf("registered principal: %s", strings.Join(strings.Fields(principal), " "))
	}

	jobDir := filepath.Join(store.root, runs)
	waitNativeResult(t, jobDir)
	var result jobResult
	if err := readJSON(filepath.Join(jobDir, "result.json"), &result); err != nil || result.Kind != "cli_failed" || result.ExitCode != 23 {
		t.Fatalf("signed-out result = %+v, %v", result, err)
	}
	for _, name := range []string{"request.json", "result.json", "stdout.log", "stderr.log"} {
		if data, err := os.ReadFile(filepath.Join(jobDir, name)); err != nil || bytes.Contains(data, []byte(password)) {
			t.Fatalf("%s: contains the password or is unreadable: %v", name, err)
		}
	}
	list, err := exec.Command(app, "--list").CombinedOutput()
	if err != nil || !strings.Contains(string(list), "password logon") {
		t.Fatalf("list: %v\n%s", err, list)
	}

	changePassword(t, password, "Changed-"+password)
	time.Sleep(time.Until(afterChange.Add(15 * time.Second)))
	// The control: without a session the default mode must not have run, or the
	// account was signed in and the password job proved nothing.
	if present(needsSession, "started.json") {
		t.Fatal("an interactive job ran, so this account has a session")
	}
	if present(stale, "started.json") {
		t.Fatal("a job ran after its account password changed")
	}
}

func changePassword(t *testing.T, old, changed string) {
	t.Helper()
	user, err := currentAccountName()
	if err != nil {
		t.Fatal(err)
	}
	_, user, _ = strings.Cut(user, `\`)
	var args [3]*uint16
	for i, value := range []string{user, old, changed} {
		p, err := syscall.UTF16PtrFromString(value)
		if err != nil {
			t.Fatal(err)
		}
		args[i] = p
	}
	if status, _, _ := syscall.NewLazyDLL("netapi32.dll").NewProc("NetUserChangePassword").Call(0, uintptr(unsafe.Pointer(args[0])), uintptr(unsafe.Pointer(args[1])), uintptr(unsafe.Pointer(args[2]))); status != 0 {
		t.Fatalf("change the disposable password: status %d", status)
	}
}

func TestBatchLogonRightNative(t *testing.T) {
	account, password := os.Getenv("AGENT_AT_NATIVE_DENIED_ACCOUNT"), os.Getenv("AGENT_AT_NATIVE_DENIED_PASSWORD")
	if account == "" {
		t.Skip("set AGENT_AT_NATIVE_DENIED_ACCOUNT to an account without the batch logon right")
	}
	if err := verifyBatchLogon(account, password); !errors.Is(err, errorLogonTypeNotGranted) {
		t.Fatalf("account without the right: %v", err)
	}
}
