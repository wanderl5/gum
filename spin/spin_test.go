package spin

import (
	"bytes"
	"sync"
	"testing"
)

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
