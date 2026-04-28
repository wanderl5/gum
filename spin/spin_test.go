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

type testResult struct {
	stdout string
	stderr string
	output string
}

func runCommandWithSpinState(command []string) (*testResult, error) {
	state := &spinState{}

	if len(command) == 0 {
		return nil, fmt.Errorf("command is empty")
	}

	var args []string
	if len(command) > 1 {
		args = command[1:]
	}

	cmd := exec.Command(command[0], args...)

	cmd.Stdout = io.MultiWriter(&state.bothbuf, &state.outbuf)
	cmd.Stderr = io.MultiWriter(&state.bothbuf, &state.errbuf)

	err := cmd.Run()
	if err != nil {
		return nil, err
	}

	return &testResult{
		stdout: state.outbuf.String(),
		stderr: state.errbuf.String(),
		output: state.bothbuf.String(),
	}, nil
}

func TestConcurrentCommandExecutionIsolation(t *testing.T) {
	var wg sync.WaitGroup
	numInstances := 10
	results := make([]*testResult, numInstances)
	errors := make([]error, numInstances)
	expectedOutputs := make([]string, numInstances)

	for i := 0; i < numInstances; i++ {
		expectedOutputs[i] = fmt.Sprintf("Instance-%d-output", i)
	}

	for i := 0; i < numInstances; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			var cmd []string
			if isWindows() {
				cmd = []string{"cmd", "/c", "echo", expectedOutputs[index]}
			} else {
				cmd = []string{"echo", expectedOutputs[index]}
			}

			result, err := runCommandWithSpinState(cmd)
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

		if !bytes.Contains([]byte(results[i].stdout), []byte(expectedOutputs[i])) {
			t.Errorf("Instance %d: stdout does not contain expected output. Expected to contain %q, got %q",
				i, expectedOutputs[i], results[i].stdout)
		}

		if !bytes.Contains([]byte(results[i].output), []byte(expectedOutputs[i])) {
			t.Errorf("Instance %d: output does not contain expected output. Expected to contain %q, got %q",
				i, expectedOutputs[i], results[i].output)
		}

		for j := 0; j < numInstances; j++ {
			if i != j {
				otherExpected := expectedOutputs[j]
				if bytes.Contains([]byte(results[i].stdout), []byte(otherExpected)) {
					t.Errorf("Instance %d stdout contains Instance %d's output. Instance %d stdout: %q, Instance %d expected: %q",
						i, j, i, results[i].stdout, j, otherExpected)
				}
				if bytes.Contains([]byte(results[i].stderr), []byte(otherExpected)) {
					t.Errorf("Instance %d stderr contains Instance %d's output. Instance %d stderr: %q, Instance %d expected: %q",
						i, j, i, results[i].stderr, j, otherExpected)
				}
				if bytes.Contains([]byte(results[i].output), []byte(otherExpected)) {
					t.Errorf("Instance %d output contains Instance %d's output. Instance %d output: %q, Instance %d expected: %q",
						i, j, i, results[i].output, j, otherExpected)
				}
			}
		}
	}
}

func TestSpinStateIsolation(t *testing.T) {
	var wg sync.WaitGroup
	numInstances := 10
	results := make([]string, numInstances)

	for i := 0; i < numInstances; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			state := &spinState{}
			expectedOutput := "Instance " + string(rune('A'+index))

			for j := 0; j < 100; j++ {
				state.bothbuf.WriteString(expectedOutput)
				state.outbuf.WriteString(expectedOutput)
				state.errbuf.WriteString(expectedOutput)
			}

			results[index] = state.outbuf.String()
		}(i)
	}

	wg.Wait()

	for i := 0; i < numInstances; i++ {
		expected := "Instance " + string(rune('A'+i))
		expectedRepeat := ""
		for j := 0; j < 100; j++ {
			expectedRepeat += expected
		}

		if results[i] != expectedRepeat {
			t.Errorf("Instance %d: expected output to be %q, but got %q", i, expectedRepeat, results[i])
		}

		for j := 0; j < numInstances; j++ {
			if i != j {
				otherExpected := "Instance " + string(rune('A'+j))
				if bytes.Contains([]byte(results[i]), []byte(otherExpected)) {
					t.Errorf("Instance %d output contains Instance %d's output: %q", i, j, results[i])
				}
			}
		}
	}
}

func TestModelStateInitialization(t *testing.T) {
	m := model{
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

func TestMultipleModelsHaveIndependentStates(t *testing.T) {
	m1 := model{state: &spinState{}}
	m2 := model{state: &spinState{}}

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

func TestStdoutStderrSeparation(t *testing.T) {
	state := &spinState{}

	var cmd *exec.Cmd
	if isWindows() {
		cmd = exec.Command("cmd", "/c", "echo stdout-message && echo stderr-message 1>&2")
	} else {
		cmd = exec.Command("sh", "-c", "echo stdout-message; echo stderr-message >&2")
	}

	cmd.Stdout = io.MultiWriter(&state.bothbuf, &state.outbuf)
	cmd.Stderr = io.MultiWriter(&state.bothbuf, &state.errbuf)

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Command execution failed: %v", err)
	}

	if !bytes.Contains([]byte(state.outbuf.String()), []byte("stdout-message")) {
		t.Errorf("stdout does not contain 'stdout-message'. stdout: %q", state.outbuf.String())
	}

	if !bytes.Contains([]byte(state.errbuf.String()), []byte("stderr-message")) {
		t.Errorf("stderr does not contain 'stderr-message'. stderr: %q", state.errbuf.String())
	}

	if !bytes.Contains([]byte(state.bothbuf.String()), []byte("stdout-message")) {
		t.Errorf("bothbuf does not contain 'stdout-message'. bothbuf: %q", state.bothbuf.String())
	}

	if !bytes.Contains([]byte(state.bothbuf.String()), []byte("stderr-message")) {
		t.Errorf("bothbuf does not contain 'stderr-message'. bothbuf: %q", state.bothbuf.String())
	}
}
