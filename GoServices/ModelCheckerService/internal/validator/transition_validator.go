package validator

import (
	"fmt"
	"reflect"
	"regexp"
)

var transitionNamePattern = regexp.MustCompile(
	`^[a-zA-Z][a-zA-Z0-9_]*$`,
)

func ValidateTransitions(model Model) error {
	names := make(map[string]bool)
	variables := make(map[string]Variable)
	for _, variable := range model.Variables {
		variables[variable.Name] = variable
	}
	for _, transition := range model.Transitions {
		if !transitionNamePattern.MatchString(transition.Name) {
			return fmt.Errorf(
				"invalid transition name: %s",
				transition.Name,
			)
		}
		if names[transition.Name] {
			return fmt.Errorf(
				"duplicate transition: %s",
				transition.Name,
			)
		}
		names[transition.Name] = true

		if !reflect.DeepEqual(transition.Guard, Expression{}) {
			if err := ValidateExpression(
				transition.Guard, variables,
			); err != nil {
				return fmt.Errorf(
					"transition %s: %w",
					transition.Name, err,
				)
			}
		}
		if len(transition.Effects) == 0 {
			return fmt.Errorf(
				"transition %s has no effects",
				transition.Name,
			)
		}
		changed := make(map[string]bool)
		for _, effect := range transition.Effects {
			if len(effect.Set) != 2 {
				return fmt.Errorf(
					"invalid effect in transition %s",
					transition.Name,
				)
			}
			name, ok := effect.Set[0].(string)
			if !ok {
				return fmt.Errorf(
					"effect variable name must be string",
				)
			}
			variable, exists := variables[name]
			if !exists {
				return fmt.Errorf(
					"unknown variable %s in transition %s",
					name, transition.Name,
				)
			}
			if changed[name] {
				return fmt.Errorf(
					"variable %s is changed twice in transition %s",
					name, transition.Name,
				)
			}
			changed[name] = true
			if err := validateVariable(
				variable, effect.Set[1],
			); err != nil {
				return err
			}
		}
	}
	return nil
}
