package log

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Run the panic in a subprocess so a genuine background-goroutine failure
// exercises the runtime's crash sink without terminating the test runner.
func TestCrashLogCapturesBackgroundPanic(t *testing.T) {
	if os.Getenv("UNITERM_TEST_CRASH_CHILD") == "1" {
		if err := Init(); err != nil {
			t.Fatal(err)
		}
		go func() { panic("uniterm background panic evidence") }()
		select {}
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	homeDir := t.TempDir()
	crashPath := filepath.Join(homeDir, ".uniterm", "crash.log")
	if err := os.MkdirAll(filepath.Dir(crashPath), 0700); err != nil {
		t.Fatal(err)
	}
	const previous = "previous crash evidence\n"
	if err := os.WriteFile(crashPath, []byte(previous), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "-test.run=^TestCrashLogCapturesBackgroundPanic$")
	cmd.Env = append(os.Environ(), "UNITERM_TEST_CRASH_CHILD=1", "HOME="+homeDir, "USERPROFILE="+homeDir)
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("panic subprocess timed out: %s", output)
	}
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 {
		t.Fatalf("want fatal exit 2, got %v: %s", err, output)
	}
	data, err := os.ReadFile(crashPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{previous, "=== uniTerm started ", "panic: uniterm background panic evidence", "TestCrashLogCapturesBackgroundPanic.func"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("crash log missing %q: %s", want, data)
		}
	}
	info, err := os.Stat(crashPath)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Errorf("crash log permits group/other access: %v", info.Mode())
	}
}
