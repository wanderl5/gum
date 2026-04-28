package spin

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"sync"
	"testing"
)

func isWindows() bool {
	return runtime.GOOS == "windows"
}

type commandResult struct {
	stdout string
	stderr string
	output string
	status int
}

func executeCommandWithSpinState(m *model) (*commandResult, error) {
	if m == nil || m.state == nil {
		return nil, fmt.Errorf("model or state is nil")
	}

	if len(m.command) == 0 {
		return nil, fmt.Errorf("command is empty")
	}

	var args []string
	if len(m.command) > 1 {
		args = m.command[1:]
	}

	cmd := exec.Command(m.command[0], args...)

	cmd.Stdout = io.MultiWriter(&m.state.bothbuf, &m.state.outbuf)
	cmd.Stderr = io.MultiWriter(&m.state.bothbuf, &m.state.errbuf)

	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return &commandResult{
				stdout: m.state.outbuf.String(),
				stderr: m.state.errbuf.String(),
				output: m.state.bothbuf.String(),
				status: exitErr.ExitCode(),
			}, nil
		}
		return nil, err
	}

	return &commandResult{
		stdout: m.state.outbuf.String(),
		stderr: m.state.errbuf.String(),
		output: m.state.bothbuf.String(),
		status: 0,
	}, nil
}

func createTestModel(command []string) *model {
	return &model{
		command: command,
		state:   &spinState{},
	}
}

func TestConcurrentCommandExecutionWithModelIsolation(t *testing.T) {
	var wg sync.WaitGroup
	numInstances := 10
	results := make([]*commandResult, numInstances)
	errors := make([]error, numInstances)

	stdoutExpected := make([]string, numInstances)
	stderrExpected := make([]string, numInstances)

	for i := 0; i < numInstances; i++ {
		stdoutExpected[i] = fmt.Sprintf("Instance-%d-STDOUT", i)
		stderrExpected[i] = fmt.Sprintf("Instance-%d-STDERR", i)
	}

	for i := 0; i < numInstances; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			var cmd []string
			if isWindows() {
				cmd = []string{
					"cmd", "/c",
					fmt.Sprintf("echo %s && echo %s 1>&2", stdoutExpected[index], stderrExpected[index]),
				}
			} else {
				cmd = []string{
					"sh", "-c",
					fmt.Sprintf("echo '%s'; echo '%s' >&2", stdoutExpected[index], stderrExpected[index]),
				}
			}

			m := createTestModel(cmd)

			result, err := executeCommandWithSpinState(m)
			results[index] = result
			errors[index] = err
		}(i)
	}

	wg.Wait()

	for i := 0; i < numInstances; i++ {
		if errors[i] != nil {
			t.Errorf("Instance %d: command execution failed: %v", i, errors[i])
			continue
		}

		if results[i] == nil {
			t.Errorf("Instance %d: result is nil", i)
			continue
		}

		if !bytes.Contains([]byte(results[i].stdout), []byte(stdoutExpected[i])) {
			t.Errorf("Instance %d: stdout does not contain expected stdout. Expected to contain %q, got %q",
				i, stdoutExpected[i], results[i].stdout)
		}

		if !bytes.Contains([]byte(results[i].stderr), []byte(stderrExpected[i])) {
			t.Errorf("Instance %d: stderr does not contain expected stderr. Expected to contain %q, got %q",
				i, stderrExpected[i], results[i].stderr)
		}

		if !bytes.Contains([]byte(results[i].output), []byte(stdoutExpected[i])) {
			t.Errorf("Instance %d: output does not contain expected stdout. Expected to contain %q, got %q",
				i, stdoutExpected[i], results[i].output)
		}

		if !bytes.Contains([]byte(results[i].output), []byte(stderrExpected[i])) {
			t.Errorf("Instance %d: output does not contain expected stderr. Expected to contain %q, got %q",
				i, stderrExpected[i], results[i].output)
		}

		for j := 0; j < numInstances; j++ {
			if i != j {
				otherStdout := stdoutExpected[j]
				otherStderr := stderrExpected[j]

				if bytes.Contains([]byte(results[i].stdout), []byte(otherStdout)) {
					t.Errorf("Instance %d stdout contains Instance %d's stdout. Instance %d stdout: %q, Instance %d stdout expected: %q",
						i, j, i, results[i].stdout, j, otherStdout)
				}

				if bytes.Contains([]byte(results[i].stdout), []byte(otherStderr)) {
					t.Errorf("Instance %d stdout contains Instance %d's stderr. Instance %d stdout: %q, Instance %d stderr expected: %q",
						i, j, i, results[i].stdout, j, otherStderr)
				}

				if bytes.Contains([]byte(results[i].stderr), []byte(otherStdout)) {
					t.Errorf("Instance %d stderr contains Instance %d's stdout. Instance %d stderr: %q, Instance %d stdout expected: %q",
						i, j, i, results[i].stderr, j, otherStdout)
				}

				if bytes.Contains([]byte(results[i].stderr), []byte(otherStderr)) {
					t.Errorf("Instance %d stderr contains Instance %d's stderr. Instance %d stderr: %q, Instance %d stderr expected: %q",
						i, j, i, results[i].stderr, j, otherStderr)
				}

				if bytes.Contains([]byte(results[i].output), []byte(otherStdout)) {
					t.Errorf("Instance %d output contains Instance %d's stdout. Instance %d output: %q, Instance %d stdout expected: %q",
						i, j, i, results[i].output, j, otherStdout)
				}

				if bytes.Contains([]byte(results[i].output), []byte(otherStderr)) {
					t.Errorf("Instance %d output contains Instance %d's stderr. Instance %d output: %q, Instance %d stderr expected: %q",
						i, j, i, results[i].output, j, otherStderr)
				}
			}
		}
	}
}

func TestModelStatePointerSharing(t *testing.T) {
	originalModel := &model{
		command: []string{"echo", "test"},
		state:   &spinState{},
	}

	modelCopy := *originalModel

	if modelCopy.state != originalModel.state {
		t.Error("Expected modelCopy.state to point to the same spinState as originalModel.state")
	}

	originalModel.state.outbuf.WriteString("Hello from original")

	if modelCopy.state.outbuf.String() != "Hello from original" {
		t.Errorf("Expected modelCopy.state.outbuf to contain 'Hello from original', got '%s'",
			modelCopy.state.outbuf.String())
	}
}

func TestMultipleModelsIndependentStates(t *testing.T) {
	m1 := &model{
		command: []string{"echo", "model1"},
		state:   &spinState{},
	}

	m2 := &model{
		command: []string{"echo", "model2"},
		state:   &spinState{},
	}

	if m1.state == m2.state {
		t.Error("Expected m1.state and m2.state to be different instances")
	}

	m1.state.outbuf.WriteString("Output from m1")
	m2.state.outbuf.WriteString("Output from m2")

	if m1.state.outbuf.String() != "Output from m1" {
		t.Errorf("Expected m1.outbuf to be 'Output from m1', got '%s'", m1.state.outbuf.String())
	}

	if m2.state.outbuf.String() != "Output from m2" {
		t.Errorf("Expected m2.outbuf to be 'Output from m2', got '%s'", m2.state.outbuf.String())
	}
}

func TestSpinStateInitialization(t *testing.T) {
	m := &model{
		state: &spinState{},
	}

	if m.state == nil {
		t.Error("Expected model.state to be initialized, but got nil")
	}

	if m.state.bothbuf.Len() != 0 {
		t.Error("Expected bothbuf to be empty initially")
	}

	if m.state.outbuf.Len() != 0 {
		t.Error("Expected outbuf to be empty initially")
	}

	if m.state.errbuf.Len() != 0 {
		t.Error("Expected errbuf to be empty initially")
	}

	if m.state.executing != nil {
		t.Error("Expected executing to be nil initially")
	}
}

func TestStdoutStderrSeparationInSingleInstance(t *testing.T) {
	m := &model{
		state: &spinState{},
	}

	var cmd *exec.Cmd
	if isWindows() {
		cmd = exec.Command("cmd", "/c", "echo STDOUT-MESSAGE && echo STDERR-MESSAGE 1>&2")
	} else {
		cmd = exec.Command("sh", "-c", "echo 'STDOUT-MESSAGE'; echo 'STDERR-MESSAGE' >&2")
	}

	cmd.Stdout = io.MultiWriter(&m.state.bothbuf, &m.state.outbuf)
	cmd.Stderr = io.MultiWriter(&m.state.bothbuf, &m.state.errbuf)

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Command execution failed: %v", err)
	}

	if !bytes.Contains([]byte(m.state.outbuf.String()), []byte("STDOUT-MESSAGE")) {
		t.Errorf("stdout does not contain 'STDOUT-MESSAGE'. stdout: %q", m.state.outbuf.String())
	}

	if !bytes.Contains([]byte(m.state.errbuf.String()), []byte("STDERR-MESSAGE")) {
		t.Errorf("stderr does not contain 'STDERR-MESSAGE'. stderr: %q", m.state.errbuf.String())
	}

	if !bytes.Contains([]byte(m.state.bothbuf.String()), []byte("STDOUT-MESSAGE")) {
		t.Errorf("bothbuf does not contain 'STDOUT-MESSAGE'. bothbuf: %q", m.state.bothbuf.String())
	}

	if !bytes.Contains([]byte(m.state.bothbuf.String()), []byte("STDERR-MESSAGE")) {
		t.Errorf("bothbuf does not contain 'STDERR-MESSAGE'. bothbuf: %q", m.state.bothbuf.String())
	}
}

func TestConcurrentBufferWritesIsolation(t *testing.T) {
	var wg sync.WaitGroup
	numInstances := 20
	iterations := 100

	results := make([]string, numInstances)

	for i := 0; i < numInstances; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			state := &spinState{}
			marker := fmt.Sprintf("[MARKER-%d]", index)

			for j := 0; j < iterations; j++ {
				state.bothbuf.WriteString(marker)
				state.outbuf.WriteString(marker)
				state.errbuf.WriteString(marker)
			}

			results[index] = state.outbuf.String()
		}(i)
	}

	wg.Wait()

	for i := 0; i < numInstances; i++ {
		expectedMarker := fmt.Sprintf("[MARKER-%d]", i)
		expectedCount := iterations * len(expectedMarker)
		actualCount := len(results[i])

		if actualCount != expectedCount {
			t.Errorf("Instance %d: expected %d characters, got %d", i, expectedCount, actualCount)
		}

		expectedResult := ""
		for j := 0; j < iterations; j++ {
			expectedResult += expectedMarker
		}

		if results[i] != expectedResult {
			t.Errorf("Instance %d: output does not match expected", i)
		}

		for j := 0; j < numInstances; j++ {
			if i != j {
				otherMarker := fmt.Sprintf("[MARKER-%d]", j)
				if bytes.Contains([]byte(results[i]), []byte(otherMarker)) {
					t.Errorf("Instance %d output contains Instance %d's marker", i, j)
				}
			}
		}
	}
}
