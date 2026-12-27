package validator

import (
	"fmt"
	"reflect"
)

func ValidateProperties(model Model) error {
	variables := make(map[string]Variable)
	ids := make(map[string]bool)
	for _, variable := range model.Variables {
		variables[variable.Name] = variable
	}
	for _, property := range model.Properties {
		if !validName.MatchString(property.ID) {
			return fmt.Errorf(
				"invalid property id: %s", property.ID,
			)
		}
		if ids[property.ID] {
			return fmt.Errorf(
				"duplicate property: %s", property.ID,
			)
		}
		ids[property.ID] = true
		switch property.Type {
		case "invariant", "forbidden_state", "reachable", "reachable_terminal":
			if err := ValidateExpression(
				property.Expression, variables,
			); err != nil {
				return fmt.Errorf(
					"property %s: %w",
					property.ID, err,
				)
			}
		case "deadlock_free":
			if !reflect.DeepEqual(property.Expression, Expression{}) {
				return fmt.Errorf(
					"deadlock_free must not contain an expression",
				)
			}
		default:
			return fmt.Errorf(
				"unknown property type: %s",
				property.Type,
			)
		}
	}
	return nil
}
