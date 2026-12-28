package service

import (
	"encoding/json"
	"testing"
)

func TestPropertiesUnchanged(t *testing.T) {
	original := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"Invariant","Guard":{"Rpn":[1]}},
			{"PropertyType":"DeadlockFree","Guard":null}
		]
	}`)
	corrected := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"Invariant","Guard":{"Rpn":[1]}},
			{"PropertyType":"DeadlockFree","Guard":null}
		]
	}`)
	if err := ValidateProperties(original, corrected); err != nil {
		t.Fatal(err)
	}
}

func TestPropertiesReordered(t *testing.T) {
	original := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"Invariant","Guard":{"Rpn":[1]}},
			{"PropertyType":"DeadlockFree","Guard":null}
		]
	}`)
	corrected := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"DeadlockFree","Guard":null},
			{"PropertyType":"Invariant","Guard":{"Rpn":[1]}}
		]
	}`)
	if err := ValidateProperties(original, corrected); err != nil {
		t.Fatal(err)
	}
}

func TestPropertyRemoved(t *testing.T) {
	original := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"Invariant","Guard":{"Rpn":[1]}}
		]
	}`)
	corrected := json.RawMessage(`{"Properties":[]}`)
	if err := ValidateProperties(original, corrected); err == nil {
		t.Fatal("removed property was not detected")
	}
}

func TestPropertyChanged(t *testing.T) {
	original := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"Invariant","Guard":{"Rpn":[1]}}
		]
	}`)
	corrected := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"Invariant","Guard":{"Rpn":[2]}}
		]
	}`)
	if err := ValidateProperties(original, corrected); err == nil {
		t.Fatal("changed property was not detected")
	}
}

func TestPropertyAdded(t *testing.T) {
	original := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"DeadlockFree","Guard":null}
		]
	}`)
	corrected := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"DeadlockFree","Guard":null},
			{"PropertyType":"Invariant","Guard":{"Rpn":[1]}}
		]
	}`)
	if err := ValidateProperties(original, corrected); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicatePropertyRemoved(t *testing.T) {
	original := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"DeadlockFree","Guard":null},
			{"PropertyType":"DeadlockFree","Guard":null}
		]
	}`)
	corrected := json.RawMessage(`{
		"Properties":[
			{"PropertyType":"DeadlockFree","Guard":null}
		]
	}`)
	if err := ValidateProperties(original, corrected); err == nil {
		t.Fatal("removed duplicate was not detected")
	}
}

func TestCorrectionCannotHideDeadlock(t *testing.T) {
	original := json.RawMessage(`{"Properties":[{"PropertyType":"DeadlockFree"}]}`)
	changed := json.RawMessage(`{"Properties":[{"PropertyType":"DeadlockFree"}],"TerminalStates":[{"VariableName":"Phase","EnumValue":"Stuck"}]}`)
	if ValidateProperties(original, changed) == nil || ValidateProperties(changed, original) == nil {
		t.Fatal("changed endpoints were accepted")
	}
	if err := ValidateProperties(changed, changed); err != nil {
		t.Fatal(err)
	}
}
