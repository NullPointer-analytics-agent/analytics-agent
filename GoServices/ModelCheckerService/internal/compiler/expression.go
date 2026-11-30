package compiler

import (
	"fmt"
	"strconv"
	"strings"

	"modelchecker/internal/validator"
)

func valueToTLA(value interface{}) (string, error) {
	switch v := value.(type) {
	case string:
		return strconv.Quote(v), nil
	case bool:
		if v {
			return "TRUE", nil
		}
		return "FALSE", nil

	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case int:
		return strconv.Itoa(v), nil
	case map[string]interface{}:
		name, ok := v["var"].(string)
		if !ok {
			return "", fmt.Errorf("invalid variable reference")
		}
		return name, nil
	default:
		return "", fmt.Errorf("unsupported value: %v", value)
	}
}

func compileComparison(
	operands []interface{},
	operator string,
) (string, error) {
	if len(operands) != 2 {
		return "", fmt.Errorf("comparison requires two operands")
	}
	left, err := valueToTLA(operands[0])
	if err != nil {
		return "", err
	}
	right, err := valueToTLA(operands[1])
	if err != nil {
		return "", err
	}
	return "(" + left + " " + operator + " " + right + ")", nil
}

func CompileExpression(expr validator.Expression) (string, error) {
	if expr.Eq != nil {
		return compileComparison(expr.Eq, "=")
	}
	if expr.Neq != nil {
		return compileComparison(expr.Neq, "/=")
	}
	if expr.Gt != nil {
		return compileComparison(expr.Gt, ">")
	}
	if expr.Lt != nil {
		return compileComparison(expr.Lt, "<")
	}
	if expr.Gte != nil {
		return compileComparison(expr.Gte, ">=")
	}
	if expr.Lte != nil {
		return compileComparison(expr.Lte, "<=")
	}
	if expr.In != nil {
		if len(expr.In) != 2 {
			return "", fmt.Errorf("invalid in expression")
		}
		left, err := valueToTLA(expr.In[0])
		if err != nil {
			return "", err
		}
		values, ok := expr.In[1].([]interface{})
		if !ok {
			return "", fmt.Errorf("invalid in expression")
		}
		parts := []string{}
		for _, value := range values {
			text, err := valueToTLA(value)
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
		return "(" + left + " \\in {" +
			strings.Join(parts, ", ") + "})", nil
	}
	if len(expr.And) > 0 {
		parts := []string{}
		for _, item := range expr.And {
			text, err := CompileExpression(item)
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
		return "(" + strings.Join(parts, " /\\ ") + ")", nil
	}
	if len(expr.Or) > 0 {
		parts := []string{}
		for _, item := range expr.Or {
			text, err := CompileExpression(item)
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
		return "(" + strings.Join(parts, " \\/ ") + ")", nil
	}
	if expr.Not != nil {
		text, err := CompileExpression(*expr.Not)
		if err != nil {
			return "", err
		}
		return "~(" + text + ")", nil
	}
	if expr.Var != "" {
		return expr.Var, nil
	}
	return "", fmt.Errorf("empty or invalid expression")
}
