package main

import (
	"os"
	"strings"
	"testing"

	"modelchecker/internal/compiler"
	"modelchecker/internal/runner"
)

func TestTerminalProperty(t *testing.T) {
	const guard = `{"TreeRoot":{"NodeType":"VariableReference","ReferencedVariableName":"Finished"}}`
	const source = `{"Definitions":[{"VariableName":"Finished","VariableType":"Boolean"}],
 "InitialStates":[{"ReferencedVariableName":"Finished","Value":{"BoolValue":true}}],
 "Properties":[{"PropertyType":"ReachableTerminal","Guard":` + guard + `},
 {"PropertyType":"Reachable","Guard":` + guard + `},{"PropertyType":"DeadlockFree"}]}`
	for _, bad := range []string{"null", strings.Replace(guard, "Finished", "Unknown", 1)} {
		m, err := decodeModel(strings.NewReader(strings.Replace(source, guard, bad, 1)))
		if err == nil {
			_, err = compiler.Compile(m)
		}
		if err == nil {
			t.Fatal("invalid terminal guard accepted", bad)
		}
	}
	for _, finished := range []bool{true, false} {
		input := source
		want := "PROPERTY_HOLDS"
		if !finished {
			input = strings.Replace(input, "true", "false", 1)
			want = "PROPERTY_VIOLATED"
		}
		m, err := decodeModel(strings.NewReader(input))
		if err != nil {
			t.Fatal(err)
		}
		code, err := compiler.Compile(m)
		if err != nil || !strings.Contains(code, "UNCHANGED vars") {
			t.Fatal(code, err)
		}
		calls := 0
		result := checkProperties(m.Properties, code, os.Getenv("TLC_JAR_PATH"), func(code, jar, id, kind string) runner.Result {
			calls++
			if jar != "" {
				return runner.Run(code, jar, id, kind)
			}
			if finished && kind == "reachable_terminal" {
				return runner.Result{Output: "Invariant " + id + " is violated"}
			}
			if !finished && kind == "deadlock_free" {
				return runner.Result{Output: "Deadlock reached"}
			}
			return runner.Result{Output: "Model checking completed. No error has been found."}
		})
		if calls != 2 || len(result.Results) != 3 {
			t.Fatal(calls, result)
		}
		for i, r := range result.Results {
			if r.Status != want || r.PropertyID != m.Properties[i].ID || r.PropertyType != m.Properties[i].Type {
				t.Fatal(r)
			}
		}
	}
}

func TestThreeFinalsAndDeadlock(t *testing.T) {
	const source = `{"Definitions":[{"VariableName":"Phase","VariableType":"Enum","EnumValues":["Done","Error","Invalid"]}],
 "InitialStates":[{"ReferencedVariableName":"Phase","Value":{"EnumValue":"Done"}}],
 "Properties":[`
	const property = `{"PropertyType":"ReachableTerminal","Guard":{"TreeRoot":{"NodeType":"Equal",
 "LeftChild":{"NodeType":"VariableReference","ReferencedVariableName":"Phase"},
 "RightChild":{"NodeType":"ConstantValue","Value":{"EnumValue":"VALUE"}}}}},`
	input := source
	for _, v := range []string{"Done", "Error", "Invalid"} {
		input += strings.Replace(property, "VALUE", v, 1)
	}
	input += `{"PropertyType":"DeadlockFree"}]}`
	m, err := decodeModel(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	code, err := compiler.Compile(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(code, "UNCHANGED vars") != 3 {
		t.Fatal(code)
	}
	calls := 0
	response := checkProperties(m.Properties, code, os.Getenv("TLC_JAR_PATH"), func(code, jar, id, kind string) runner.Result {
		calls++
		if jar != "" {
			return runner.Run(code, jar, id, kind)
		}
		if id == "Property1" {
			return runner.Result{Output: "Invariant Property1 is violated"}
		}
		return runner.Result{Output: "Model checking completed. No error has been found."}
	})
	if calls != 4 || len(response.Results) != 4 {
		t.Fatal(calls, response)
	}
	for i, r := range response.Results {
		want := "PROPERTY_VIOLATED"
		if i == 0 || i == 3 {
			want = "PROPERTY_HOLDS"
		}
		if r.Status != want {
			t.Fatal(r)
		}
	}
}
