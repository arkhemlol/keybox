package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// captureStdout redirects os.Stdout to a pipe, runs fn, and returns what was
// printed.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = old

	buf := make([]byte, 1<<16)
	n, _ := r.Read(buf)
	_ = r.Close()
	return string(buf[:n])
}

// runSubprocess re-execs the test binary targeting TestHelperProcess.
// It returns the process exit code and combined output.
func runSubprocess(t *testing.T, cmd string, args ...string) (int, string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe, "-test.run=^TestHelperProcess$")
	c.Env = append(os.Environ(),
		"GO_TEST_SUBPROCESS=1",
		"GO_TEST_CMD="+cmd,
		"GO_TEST_ARGS="+strings.Join(args, "\x1f"),
	)
	out, err := c.CombinedOutput()
	if e, ok := err.(*exec.ExitError); ok {
		return e.ExitCode(), string(out)
	}
	if err != nil {
		t.Fatalf("subprocess error: %v\noutput: %s", err, out)
	}
	return 0, string(out)
}

// TestHelperProcess is the entry-point re-executed by runSubprocess.
// It is NOT a real test — it dispatches to the command under test and lets
// os.Exit propagate naturally.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_TEST_SUBPROCESS") != "1" {
		return
	}
	raw := os.Getenv("GO_TEST_ARGS")
	var args []string
	if raw != "" {
		args = strings.Split(raw, "\x1f")
	}

	switch os.Getenv("GO_TEST_CMD") {
	case "serve":
		cmdServe(args)
	case "set":
		cmdSet(args)
	case "get":
		cmdGet(args)
	case "unlink":
		cmdUnlink(args)
	case "move":
		cmdMove(args)
	case "list":
		cmdList(args)
	case "info":
		cmdInfo(args)
	case "renew":
		cmdRenew(args)
	case "lock":
		cmdLock(args)
	case "unlock":
		cmdUnlock(args)
	case "retire":
		cmdRetire(args)
	case "unknown":
		// Simulate main dispatch for an unknown command.
		os.Args = []string{"keybox", "bogus"}
		main()
	default:
		t.Fatalf("unknown GO_TEST_CMD: %s", os.Getenv("GO_TEST_CMD"))
	}
}

// ---------------------------------------------------------------------------
// printVersion / printUsage
// ---------------------------------------------------------------------------

func TestPrintVersion(t *testing.T) {
	out := captureStdout(t, printVersion)
	if !strings.Contains(out, "keybox") {
		t.Fatalf("printVersion output missing 'keybox': %q", out)
	}
}

func TestPrintUsage(t *testing.T) {
	out := captureStdout(t, printUsage)
	if !strings.Contains(out, "Commands:") {
		t.Fatalf("printUsage output missing 'Commands:': %q", out)
	}
}

// ---------------------------------------------------------------------------
// unknown command (subprocess — expects exit 1)
// ---------------------------------------------------------------------------

func TestUnknownCommand(t *testing.T) {
	code, out := runSubprocess(t, "unknown")
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; output: %s", code, out)
	}
	if !strings.Contains(out, "unknown command") {
		t.Fatalf("expected 'unknown command' in output: %s", out)
	}
}

// ---------------------------------------------------------------------------
// serve
// ---------------------------------------------------------------------------

func TestServeHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdServe(nil) })
	if !strings.Contains(out, "TODO: serve") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestServeRejectsArgs(t *testing.T) {
	code, _ := runSubprocess(t, "serve", "extra")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// set
// ---------------------------------------------------------------------------

func TestSetHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdSet([]string{"myapp", "mykey"}) })
	if !strings.Contains(out, "TODO: set") || !strings.Contains(out, "app=myapp") || !strings.Contains(out, "key=mykey") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestSetFromFile(t *testing.T) {
	out := captureStdout(t, func() { cmdSet([]string{"--from-file", "/tmp/secret", "app1", "key1"}) })
	if !strings.Contains(out, `from-file="/tmp/secret"`) {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestSetRequiresTwo(t *testing.T) {
	code, _ := runSubprocess(t, "set", "app")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// get
// ---------------------------------------------------------------------------

func TestGetHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdGet([]string{"app", "key"}) })
	if !strings.Contains(out, "TODO: get") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestGetRequiresTwo(t *testing.T) {
	code, _ := runSubprocess(t, "get", "onlyone")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// unlink
// ---------------------------------------------------------------------------

func TestUnlinkHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdUnlink([]string{"app", "key"}) })
	if !strings.Contains(out, "TODO: unlink") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestUnlinkRequiresTwo(t *testing.T) {
	code, _ := runSubprocess(t, "unlink", "app")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// move
// ---------------------------------------------------------------------------

func TestMoveHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdMove([]string{"src", "dst", "key"}) })
	if !strings.Contains(out, "TODO: move") || !strings.Contains(out, "exclude=false") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestMoveExcludeFlag(t *testing.T) {
	out := captureStdout(t, func() { cmdMove([]string{"-e", "src", "dst", "key"}) })
	if !strings.Contains(out, "exclude=true") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestMoveRequiresThree(t *testing.T) {
	code, _ := runSubprocess(t, "move", "src", "dst")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// list
// ---------------------------------------------------------------------------

func TestListHappyNoArg(t *testing.T) {
	out := captureStdout(t, func() { cmdList(nil) })
	if !strings.Contains(out, "TODO: list") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestListHappyWithApp(t *testing.T) {
	out := captureStdout(t, func() { cmdList([]string{"myapp"}) })
	if !strings.Contains(out, `app="myapp"`) {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestListRejectsTwoArgs(t *testing.T) {
	code, _ := runSubprocess(t, "list", "a", "b")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// info
// ---------------------------------------------------------------------------

func TestInfoHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdInfo([]string{"app", "key"}) })
	if !strings.Contains(out, "TODO: info") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestInfoRequiresTwo(t *testing.T) {
	code, _ := runSubprocess(t, "info", "app")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// renew
// ---------------------------------------------------------------------------

func TestRenewHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdRenew([]string{"--ttl", "1h", "app", "key"}) })
	if !strings.Contains(out, "TODO: renew") || !strings.Contains(out, "ttl=1h0m0s") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRenewRequiresTTLPositive(t *testing.T) {
	code, _ := runSubprocess(t, "renew", "--ttl", "0s", "app", "key")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRenewRequiresTwoPositional(t *testing.T) {
	code, _ := runSubprocess(t, "renew", "--ttl", "1h", "app")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// lock
// ---------------------------------------------------------------------------

func TestLockHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdLock(nil) })
	if !strings.Contains(out, "TODO: lock") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestLockRejectsArgs(t *testing.T) {
	code, _ := runSubprocess(t, "lock", "extra")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// unlock
// ---------------------------------------------------------------------------

func TestUnlockHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdUnlock(nil) })
	if !strings.Contains(out, "TODO: unlock") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestUnlockRejectsArgs(t *testing.T) {
	code, _ := runSubprocess(t, "unlock", "extra")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// retire
// ---------------------------------------------------------------------------

func TestRetireHappy(t *testing.T) {
	out := captureStdout(t, func() { cmdRetire([]string{"myapp"}) })
	if !strings.Contains(out, "TODO: retire") || !strings.Contains(out, "app=myapp") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRetireRequiresOne(t *testing.T) {
	code, _ := runSubprocess(t, "retire")
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
