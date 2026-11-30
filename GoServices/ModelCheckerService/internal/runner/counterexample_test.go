package runner

import "testing"

func TestParseInitialViolation(t *testing.T) {
	output := `Error: Invariant Property1 is violated by the initial state:
approved = FALSE

Finished in 00s`

	result := ParseCounterexample(output)
	if result == nil {
		t.Fatal("expected counterexample")
	}
	if len(result.Steps) != 1 {
		t.Fatal("expected one step")
	}
	step := result.Steps[0]
	if step.Number != 0 {
		t.Fatal("expected initial step")
	}
	if step.State["approved"] != false {
		t.Fatal("expected approved = false")
	}
	if step.Transition != "" {
		t.Fatal("initial state must not have a transition")
	}
}

func TestParseRegularCounterexample(t *testing.T) {
	output := `State 1: <Initial predicate>
/\ status = "Start"
/\ file_valid = FALSE

State 2: <Upload line 10>
/\ status = "Uploaded"
/\ file_valid = FALSE

State 3: <SkipValidation line 20>
/\ status = "Completed"
/\ file_valid = FALSE

Finished in 00s`

	result := ParseCounterexample(output)
	if result == nil {
		t.Fatal("expected counterexample")
	}
	if len(result.Steps) != 3 {
		t.Fatal("expected three steps")
	}
	if result.Steps[1].Transition != "Upload" {
		t.Fatal("expected Upload transition")
	}
	if result.Steps[2].Transition != "SkipValidation" {
		t.Fatal("expected SkipValidation transition")
	}
	if result.Steps[2].State["status"] != "Completed" {
		t.Fatal("expected Completed state")
	}
}

func TestParseWithoutCounterexample(t *testing.T) {
	output := "Model checking completed. No error has been found."
	if ParseCounterexample(output) != nil {
		t.Fatal("unexpected counterexample")
	}
}
