package adapter

import (
	"fmt"
	"modelchecker/internal/dto"
	"modelchecker/internal/validator"
)

func ConvertModel(source dto.ParsedBehaviourModel) (validator.Model, error) {
	model := validator.Model{
		Initial: make(map[string]interface{}),
	}
	for _, terminal := range source.TerminalStates {
		model.TerminalStates = append(model.TerminalStates, validator.TerminalState(terminal))
	}
	for _, definition := range source.Definitions {
		variable, err := convertVariable(definition)
		if err != nil {
			return validator.Model{}, err
		}
		model.Variables = append(model.Variables, variable)
	}
	for _, state := range source.InitialStates {
		name := state.ReferencedVariableName
		if _, exists := model.Initial[name]; exists {
			return validator.Model{}, fmt.Errorf(
				"duplicate initial state: %s", name,
			)
		}
		value, err := convertValue(state.Value)
		if err != nil {
			return validator.Model{}, err
		}
		model.Initial[name] = value
	}

	for _, item := range source.Transitions {
		transition, err := convertTransition(item)
		if err != nil {
			return validator.Model{}, err
		}
		model.Transitions = append(model.Transitions, transition)
	}
	for i, item := range source.Properties {
		property, err := convertProperty(item, i)
		if err != nil {
			return validator.Model{}, err
		}
		model.Properties = append(model.Properties, property)
	}
	return model, nil
}

func convertVariable(
	source dto.VariableDefinition,
) (validator.Variable, error) {
	variable := validator.Variable{
		Name:   source.VariableName,
		Values: source.EnumValues,
		Min:    source.IntegerMin,
		Max:    source.IntegerMax,
	}
	switch source.VariableType {
	case "Boolean":
		variable.Type = "boolean"
	case "Integer":
		variable.Type = "integer"
	case "Enum":
		variable.Type = "enum"
	default:
		return validator.Variable{}, fmt.Errorf(
			"unknown variable type: %s",
			source.VariableType,
		)
	}
	return variable, nil
}

func convertValue(value dto.ValueContainer) (interface{}, error) {
	count := 0
	var result interface{}
	if value.EnumValue != nil {
		result = *value.EnumValue
		count++
	}
	if value.IntValue != nil {
		result = float64(*value.IntValue)
		count++
	}
	if value.BoolValue != nil {
		result = *value.BoolValue
		count++
	}
	if count != 1 {
		return nil, fmt.Errorf(
			"value container must contain exactly one value",
		)
	}
	return result, nil
}

func convertTransition(
	source dto.ParsedTransition,
) (validator.Transition, error) {
	transition := validator.Transition{
		Name: source.Name,
	}
	if source.Guard != nil {
		guard, err := ConvertExpression(source.Guard)
		if err != nil {
			return validator.Transition{}, fmt.Errorf(
				"transition %s: %w", source.Name, err,
			)
		}
		transition.Guard = guard
	} else {
		transition.Guard = validator.Expression{
			Eq: []interface{}{true, true},
		}
	}
	for _, item := range source.Effects {
		value, err := convertValue(item.Value)
		if err != nil {
			return validator.Transition{}, err
		}
		effect := validator.Effect{
			Set: []interface{}{
				item.ReferencedVariableName,
				value,
			},
		}
		transition.Effects = append(transition.Effects, effect)
	}
	return transition, nil
}

func convertProperty(
	source dto.ParsedProperty,
	index int,
) (validator.Property, error) {
	property := validator.Property{
		ID: fmt.Sprintf("Property%d", index+1),
	}
	switch source.PropertyType {
	case "Invariant":
		property.Type = "invariant"
	case "ForbiddenState":
		property.Type = "forbidden_state"
	case "ReachableTerminal":
		property.Type = "reachable_terminal"
	case "Reachable":
		property.Type = "reachable"
	case "DeadlockFree":
		property.Type = "deadlock_free"
	default:
		return validator.Property{}, fmt.Errorf(
			"unknown property type: %s",
			source.PropertyType,
		)
	}
	if source.Guard != nil {
		expression, err := ConvertExpression(source.Guard)
		if err != nil {
			return validator.Property{}, err
		}
		property.Expression = expression
	} else if property.Type != "deadlock_free" {
		return validator.Property{}, fmt.Errorf(
			"property %s has no expression", property.ID,
		)
	}
	return property, nil
}
