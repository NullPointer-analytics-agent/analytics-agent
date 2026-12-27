package service

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type ModelProperty struct {
	PropertyType string          `json:"PropertyType"`
	Guard        json.RawMessage `json:"Guard"`
}

type terminalState struct {
	VariableName string
	EnumValue    string
}

type ModelProperties struct {
	TerminalStates []terminalState
	Properties     []ModelProperty `json:"Properties"`
}

func ValidateProperties(original, corrected json.RawMessage) error {
	var oldModel, newModel ModelProperties
	if err := json.Unmarshal(original, &oldModel); err != nil {
		return err
	}
	if err := json.Unmarshal(corrected, &newModel); err != nil {
		return err
	}
	if len(oldModel.Properties) == 0 {
		return fmt.Errorf("original model has no properties")
	}
	// A correction cannot hide a deadlock by declaring a new endpoint.
	endpoints := func(model ModelProperties) map[terminalState]bool {
		set := make(map[terminalState]bool)
		for _, state := range model.TerminalStates {
			set[state] = true
		}
		return set
	}
	if !reflect.DeepEqual(endpoints(oldModel), endpoints(newModel)) {
		return fmt.Errorf("terminal states changed")
	}
	used := make([]bool, len(newModel.Properties))
	for i, oldProperty := range oldModel.Properties {
		found := false
		for j, newProperty := range newModel.Properties {
			if used[j] {
				continue
			}
			if oldProperty.PropertyType != newProperty.PropertyType {
				continue
			}
			equal, err := equalGuards(oldProperty.Guard, newProperty.Guard)
			if err != nil {
				return err
			}
			if equal {
				used[j] = true
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("property %d was removed or changed", i+1)
		}
	}
	for j, p := range newModel.Properties {
		if !used[j] && p.PropertyType == "ReachableTerminal" {
			return fmt.Errorf("terminal state added")
		}
	}
	return nil
}

func equalGuards(first, second json.RawMessage) (bool, error) {
	var a, b interface{}
	if len(first) > 0 {
		if err := json.Unmarshal(first, &a); err != nil {
			return false, err
		}
	}
	if len(second) > 0 {
		if err := json.Unmarshal(second, &b); err != nil {
			return false, err
		}
	}
	return reflect.DeepEqual(a, b), nil
}
