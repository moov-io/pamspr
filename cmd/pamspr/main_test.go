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

func TestCLIValidateChecksPayments(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.spr")
	if out, code := runCLI(t, "-create", "ach", "-output", path); code != 0 {
		t.Fatalf("create exit code = %d: %s", code, out)
	}
	if out, code := runCLI(t, "-validate", "-input", path); code != 0 {
		t.Fatalf("validate exit code = %d: %s", code, out)
	}

	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(original), "\n"), "\n")

	tests := []struct {
		name  string
		start int
		value string
	}{
		{name: "bad routing check digit", start: 186, value: "021000022"},
		{name: "short routing number", start: 186, value: "12345    "},
		{name: "invalid transaction code", start: 212, value: "99"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changed := append([]string(nil), lines...)
			// Change both payments so that the routing number order stays valid.
			for _, i := range []int{2, 3} {
				l := changed[i]
				changed[i] = l[:tt.start] + tt.value + l[tt.start+len(tt.value):]
			}
			bad := filepath.Join(t.TempDir(), "bad.spr")
			if err := os.WriteFile(bad, []byte(strings.Join(changed, "\n")+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			out, code := runCLI(t, "-validate", "-input", bad)
			if code == 0 {
				t.Errorf("validate exit code = 0, want non-zero; output: %s", out)
			}
			if !strings.Contains(out, "Payment validation failed") {
				t.Errorf("output = %q, want a payment validation failure", out)
			}
		})
	}
}

func TestCLIValidateAllowsBlankTIN(t *testing.T) {
	for _, kind := range []string{"ach", "check"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "sample.spr")
			if out, code := runCLI(t, "-create", kind, "-output", path); code != 0 {
				t.Fatalf("create exit code = %d: %s", code, out)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
			for i, l := range lines {
				// Blank the TIN field of each payment record.
				switch {
				case strings.HasPrefix(l, "02"):
					lines[i] = l[:378] + "         " + l[387:]
				case strings.HasPrefix(l, "12"):
					lines[i] = l[:638] + "         " + l[647:]
				}
			}
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, code := runCLI(t, "-validate", "-input", path); code != 0 {
				t.Errorf("validate exit code = %d, want 0 for a blank TIN; output: %s", code, out)
			}
		})
	}
}
