package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestConvertToJSONNotImplemented(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "in.spr")
	output := filepath.Join(dir, "out.json")
	if err := os.WriteFile(input, []byte("placeholder"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	err := convertToJSON(input, output)
	if err == nil {
		t.Fatal("convertToJSON() error = nil, want not implemented")
	}
	if !strings.Contains(err.Error(), "not implemented") {
		t.Errorf("convertToJSON() error = %q, want it to contain %q", err.Error(), "not implemented")
	}
	if _, statErr := os.Stat(output); !os.IsNotExist(statErr) {
		t.Errorf("convertToJSON() wrote %s, want no output file", output)
	}
}

var cliBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "pamspr-cli-test")
	if err != nil {
		panic(err)
	}
	name := "pamspr"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	cliBinary = filepath.Join(dir, name)
	if out, err := exec.Command("go", "build", "-o", cliBinary, ".").CombinedOutput(); err != nil {
		panic(fmt.Sprintf("building CLI: %v: %s", err, out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func runCLI(t *testing.T, args ...string) (string, int) {
	t.Helper()
	out, err := exec.Command(cliBinary, args...).CombinedOutput()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("running CLI: %v", err)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

func TestCLINoArgumentsExitsNonZero(t *testing.T) {
	out, code := runCLI(t)
	if code == 0 {
		t.Errorf("exit code = 0, want non-zero; output: %s", out)
	}
	if !strings.Contains(out, "Usage of") {
		t.Errorf("output = %q, want usage", out)
	}
}

func TestCLIInfoTrimsPadding(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.spr")
	if out, code := runCLI(t, "-create", "ach", "-output", path); code != 0 {
		t.Fatalf("create exit code = %d: %s", code, out)
	}

	out, code := runCLI(t, "-info", "-input", path)
	if code != 0 {
		t.Fatalf("info exit code = %d; output: %s", code, out)
	}
	for _, line := range strings.Split(out, "\n") {
		if line != strings.TrimRight(line, " ") {
			t.Errorf("line has trailing spaces: %q", line)
		}
	}
	if !strings.Contains(out, "Payee=JOHN SAMPLE\n") {
		t.Errorf("output = %q, want trimmed payee name", out)
	}
}
