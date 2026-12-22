package validator

import (
	"errors"
	"fmt"
	"math"
	"regexp"
)

type Variable struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Values []string `json:"values,omitempty"`
	Min    *int     `json:"min,omitempty"`
	Max    *int     `json:"max,omitempty"`
}
type TerminalState struct {
	VariableName string
	EnumValue    string
}

type Model struct {
	TerminalStates []TerminalState
	Variables      []Variable             `json:"variables"`
	Initial        map[string]interface{} `json:"initial"`
	Transitions    []Transition           `json:"transitions"`
	Properties     []Property             `json:"properties"`
}
type Property struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Expression Expression `json:"expression"`
}

var validName = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

func Validate(model Model) error {
	if len(model.Variables) == 0 {
		return errors.New("model has no variables")
	}
	names := make(map[string]bool)
	for _, variable := range model.Variables {
		if !validName.MatchString(variable.Name) {
			return fmt.Errorf(
				"invalid variable name: %s",
				variable.Name,
			)
		}
		if names[variable.Name] {
			return fmt.Errorf(
				"duplicate variable: %s",
				variable.Name,
			)
		}
		names[variable.Name] = true
		value, ok := model.Initial[variable.Name]
		if !ok {
			return fmt.Errorf(
				"missing initial value: %s",
				variable.Name,
			)
		}
		if err := validateVariable(variable, value); err != nil {
			return err
		}
	}
	for _, terminal := range model.TerminalStates {
		valid := false
		for _, variable := range model.Variables {
			if variable.Name == terminal.VariableName && variable.Type == "enum" {
				valid = validateVariable(variable, terminal.EnumValue) == nil
				break
			}
		}
		if !valid {
			return fmt.Errorf("invalid terminal state: %s = %q", terminal.VariableName, terminal.EnumValue)
		}
	}
	for name := range model.Initial {
		if !names[name] {
			return fmt.Errorf(
				"unknown initial variable: %s",
				name,
			)
		}
	}
	if err := ValidateTransitions(model); err != nil {
		return err
	}
	if err := ValidateProperties(model); err != nil {
		return err
	}
	return nil
}
func validateVariable(variable Variable, value interface{}) error {
	switch variable.Type {
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf(
				"variable %s must be boolean",
				variable.Name,
			)
		}
	case "enum":
		if len(variable.Values) == 0 {
			return fmt.Errorf(
				"enum %s has no values",
				variable.Name,
			)
		}
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf(
				"variable %s must be string",
				variable.Name,
			)
		}
		found := false
		usedValues := make(map[string]bool)
		for _, allowed := range variable.Values {
			if allowed == "" {
				return fmt.Errorf(
					"enum %s contains empty value",
					variable.Name,
				)
			}
			if usedValues[allowed] {
				return fmt.Errorf(
					"enum %s contains duplicate value",
					variable.Name,
				)
			}
			usedValues[allowed] = true
			if text == allowed {
				found = true
			}
		}
		if !found {
			return fmt.Errorf(
				"invalid value for %s: %s",
				variable.Name,
				text,
			)
		}
	case "integer":
		if variable.Min == nil || variable.Max == nil {
			return fmt.Errorf(
				"integer %s must have min and max",
				variable.Name,
			)
		}
		if *variable.Min > *variable.Max {
			return fmt.Errorf(
				"invalid range for %s",
				variable.Name,
			)
		}
		number, ok := value.(float64)
		if !ok || math.IsNaN(number) || math.IsInf(number, 0) ||
			math.Trunc(number) != number {
			return fmt.Errorf(
				"variable %s must be integer",
				variable.Name,
			)
		}
		if number < float64(*variable.Min) ||
			number > float64(*variable.Max) {
			return fmt.Errorf(
				"value of %s is out of range",
				variable.Name,
			)
		}
	default:
		return fmt.Errorf(
			"unknown variable type: %s",
			variable.Type,
		)
	}
	return nil
}
