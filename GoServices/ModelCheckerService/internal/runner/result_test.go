package runner

import (
	"errors"
	"testing"
)

func TestInterpretTimeout(t *testing.T) {
	result := Result{
		Error: errors.New("TIMEOUT"),
	}
	response := InterpretResult(result, "Property1", "invariant")
	if response.Status != "TIMEOUT" {
		t.Fatalf("expected TIMEOUT, got %s", response.Status)
	}
	if response.Counterexample != nil || response.Witness != nil {
		t.Fatal("unexpected trace")
	}
}

func TestInterpretEngineError(t *testing.T) {
	result := Result{
		Error: errors.New("exit status 1"),
	}
	response := InterpretResult(result, "Property1", "invariant")
	if response.Status != "ENGINE_ERROR" {
		t.Fatalf("expected ENGINE_ERROR, got %s", response.Status)
	}
	if response.Error != "exit status 1" {
		t.Fatal("incorrect error message")
	}
}

func TestInterpretUnexpectedOutput(t *testing.T) {
	result := Result{
		Output: "Unknown TLC output",
	}
	response := InterpretResult(result, "Property1", "invariant")
	if response.Status != "ENGINE_ERROR" {
		t.Fatalf("expected ENGINE_ERROR, got %s", response.Status)
	}
}

func TestInterpretSuccessfulResult(t *testing.T) {
	result := Result{
		Output: "Model checking completed. No error has been found.",
	}
	response := InterpretResult(result, "Property1", "invariant")
	if response.Status != "PROPERTY_HOLDS" {
		t.Fatalf("expected PROPERTY_HOLDS, got %s", response.Status)
	}
}

func TestInterpretUnreachable(t *testing.T) {
	result := Result{
		Output: "Model checking completed. No error has been found.",
	}
	response := InterpretResult(result, "Property1", "reachable")
	if response.Status != "PROPERTY_VIOLATED" {
		t.Fatalf("expected PROPERTY_VIOLATED, got %s", response.Status)
	}
}
