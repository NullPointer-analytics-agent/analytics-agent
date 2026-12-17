package validator

import (
	"fmt"
	"math"
)

func ValidateExpression(
	expr Expression,
	variables map[string]Variable,
) error {
	count := 0
	if expr.Eq != nil {
		count++
	}
	if expr.Neq != nil {
		count++
	}
	if expr.Gt != nil {
		count++
	}
	if expr.Lt != nil {
		count++
	}
	if expr.Gte != nil {
		count++
	}
	if expr.Lte != nil {
		count++
	}
	if expr.In != nil {
		count++
	}
	if expr.And != nil {
		count++
	}
	if expr.Or != nil {
		count++
	}
	if expr.Not != nil {
		count++
	}
	if expr.Var != "" {
		count++
	}
	if count != 1 {
		return fmt.Errorf(
			"expression must contain exactly one operation",
		)
	}
	switch {
	case expr.Eq != nil:
		return validateComparison(expr.Eq, variables, false)

	case expr.Neq != nil:
		return validateComparison(expr.Neq, variables, false)

	case expr.Gt != nil:
		return validateComparison(expr.Gt, variables, true)

	case expr.Lt != nil:
		return validateComparison(expr.Lt, variables, true)

	case expr.Gte != nil:
		return validateComparison(expr.Gte, variables, true)

	case expr.Lte != nil:
		return validateComparison(expr.Lte, variables, true)

	case expr.In != nil:
		return validateIn(expr.In, variables)

	case expr.And != nil:
		return validateLogical(expr.And, variables)

	case expr.Or != nil:
		return validateLogical(expr.Or, variables)

	case expr.Not != nil:
		return ValidateExpression(*expr.Not, variables)
	case expr.Var != "":
		variable, exists := variables[expr.Var]
		if !exists {
			return fmt.Errorf(
				"unknown variable: %s", expr.Var,
			)
		}
		if variable.Type != "boolean" {
			return fmt.Errorf(
				"variable %s must be boolean", expr.Var,
			)
		}
	}
	return nil
}

func operandType(
	value interface{},
	variables map[string]Variable,
) (string, error) {
	switch v := value.(type) {
	case bool:
		return "boolean", nil
	case string:
		return "enum", nil
	case int:
		return "integer", nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) ||
			math.Trunc(v) != v {
			return "", fmt.Errorf("expected integer")
		}
		return "integer", nil
	case map[string]interface{}:
		name, ok := v["var"].(string)
		if !ok || len(v) != 1 {
			return "", fmt.Errorf("invalid variable reference")
		}
		variable, exists := variables[name]
		if !exists {
			return "", fmt.Errorf(
				"unknown variable: %s", name,
			)
		}
		return variable.Type, nil
	default:
		return "", fmt.Errorf("unsupported operand")
	}
}
func validateComparison(
	operands []interface{},
	variables map[string]Variable,
	numericOnly bool,
) error {
	if len(operands) != 2 {
		return fmt.Errorf(
			"comparison requires two operands",
		)
	}
	leftType, err := operandType(operands[0], variables)
	if err != nil {
		return err
	}
	rightType, err := operandType(operands[1], variables)
	if err != nil {
		return err
	}
	if leftType != rightType {
		return fmt.Errorf("incompatible operand types")
	}
	if numericOnly && leftType != "integer" {
		return fmt.Errorf(
			"numeric comparison requires integers",
		)
	}
	return nil
}

func validateLogical(
	children []Expression,
	variables map[string]Variable,
) error {
	if len(children) < 2 {
		return fmt.Errorf(
			"logical operation requires at least two operands",
		)
	}
	for _, child := range children {
		if err := ValidateExpression(child, variables); err != nil {
			return err
		}
	}
	return nil
}
func validateIn(
	operands []interface{},
	variables map[string]Variable,
) error {
	if len(operands) != 2 {
		return fmt.Errorf("invalid in expression")
	}
	leftType, err := operandType(operands[0], variables)
	if err != nil {
		return err
	}
	values, ok := operands[1].([]interface{})
	if !ok {
		return fmt.Errorf("expected a list of values")
	}
	for _, value := range values {
		rightType, err := operandType(value, variables)
		if err != nil {
			return err
		}
		if leftType != rightType {
			return fmt.Errorf("incompatible set element type")
		}
	}

	return nil
}
