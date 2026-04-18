package client

import (
	"bytes"
	"os/exec"
)

// Executor defines an interface to run commands
type Executor interface {
	Execute(command string, args []string) (output string, errOut string, exitCode int)
}

// ShellExecutor executes shell commands directly
type ShellExecutor struct{}

func NewShellExecutor() *ShellExecutor {
	return &ShellExecutor{}
}

func (e *ShellExecutor) Execute(command string, args []string) (string, string, int) {
	cmd := exec.Command(command, args...)
	
	var outbuf, errbuf bytes.Buffer
	cmd.Stdout = &outbuf
	cmd.Stderr = &errbuf
	
	err := cmd.Run()
	
	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		} else {
			exitCode = -1
			errbuf.WriteString("\n" + err.Error())
		}
	}
	
	return outbuf.String(), errbuf.String(), exitCode
}
