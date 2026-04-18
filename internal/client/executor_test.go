package client

import (
	"runtime"
	"strings"
	"testing"
)

func TestShellExecutor(t *testing.T) {
	executor := NewShellExecutor()

	var output, errOutput string
	var code int

	if runtime.GOOS == "windows" {
		output, errOutput, code = executor.Execute("cmd", []string{"/c", "echo", "hello"})
	} else {
		output, errOutput, code = executor.Execute("echo", []string{"hello"})
	}

	if code != 0 {
		t.Errorf("Expected exit code 0, got %d", code)
	}

	if !strings.Contains(output, "hello") {
		t.Errorf("Expected output to contain 'hello', got '%s'", output)
	}

	if errOutput != "" {
		t.Errorf("Expected empty error output, got '%s'", errOutput)
	}
}

func TestShellExecutor_CommandNotFound(t *testing.T) {
	executor := NewShellExecutor()

	_, errOutput, code := executor.Execute("this-command-does-not-exist", []string{})

	if code == 0 {
		t.Errorf("Expected non-zero exit code for invalid command")
	}

	if errOutput == "" {
		t.Errorf("Expected error output, got empty string")
	}
}
