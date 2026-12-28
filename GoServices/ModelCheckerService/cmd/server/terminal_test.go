package main

import (
	"modelchecker/internal/compiler"
	"strings"
	"testing"
)

func TestTerminalStateCompilation(t *testing.T) {
	const source = `{"Definitions":[{"VariableName":"Phase","VariableType":"Enum","EnumValues":["Running","Done"]}],
 "InitialStates":[{"ReferencedVariableName":"Phase","Value":{"EnumValue":"Running"}}],
 "Properties":[{"PropertyType":"DeadlockFree"}],
 "TerminalStates":[{"VariableName":"Phase","EnumValue":"Done"}]}`
	m, err := decodeModel(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	code, err := compiler.Compile(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, `Next ==
    \/ (Phase = "Done" /\ UNCHANGED vars)`) || strings.Contains(code, `Phase = "Running" /\ UNCHANGED`) {
		t.Fatal(code)
	}
	m.TerminalStates[0].EnumValue = "Unknown"
	if _, err := compiler.Compile(m); err == nil {
		t.Fatal("undeclared terminal value accepted")
	}
	m.TerminalStates[0].EnumValue = "Done"
	m.TerminalStates[0].VariableName = "Other"
	if _, err := compiler.Compile(m); err == nil {
		t.Fatal("unknown terminal variable accepted")
	}
	m.TerminalStates = nil
	code, err = compiler.Compile(m)
	if err != nil || !strings.Contains(code, "Next ==\n    FALSE") {
		t.Fatal(code, err)
	}
}
