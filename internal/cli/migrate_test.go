package cli

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeNpx puts an `npx` stub on PATH that records its arguments to a file
// and exits with the given code.
func fakeNpx(t *testing.T, exitCode string) (argsFile string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub not supported on windows")
	}
	dir := t.TempDir()
	argsFile = filepath.Join(dir, "args.txt")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + argsFile + "'\nexit " + exitCode + "\n"
	if err := os.WriteFile(filepath.Join(dir, "npx"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return argsFile
}

func TestRunMigratePassesFlagsThrough(t *testing.T) {
	argsFile := fakeNpx(t, "0")
	if err := runMigrate([]string{"--from", "vapi", "--apply", "--agent-id", "a1"}, os.Stdin, os.Stdout, os.Stderr); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, _ := os.ReadFile(argsFile)
	want := "-y\n@bolna/migrate\n--from\nvapi\n--apply\n--agent-id\na1\n"
	if string(got) != want {
		t.Errorf("npx args = %q, want %q", got, want)
	}
}

func TestRunMigratePropagatesExitCode(t *testing.T) {
	fakeNpx(t, "3")
	err := runMigrate([]string{"--from", "bogus"}, os.Stdin, os.Stdout, os.Stderr)
	var ee *ExitError
	if !errors.As(err, &ee) || ee.Code != 3 {
		t.Fatalf("want ExitError{3}, got %v", err)
	}
}

func TestRunMigrateMissingNpx(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := runMigrate(nil, os.Stdin, os.Stdout, os.Stderr)
	if err == nil || !strings.Contains(err.Error(), "Node.js") {
		t.Fatalf("want a Node.js hint, got %v", err)
	}
}

func TestMigrateCmdDisablesFlagParsing(t *testing.T) {
	cmd := newMigrateCmd(&appCtx{})
	if !cmd.DisableFlagParsing {
		t.Fatal("flags must pass through to @bolna/migrate")
	}
}
