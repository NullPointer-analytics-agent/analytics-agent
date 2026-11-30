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

func CompileExpression(expr validator.Expression) (string, error) {
	if len(expr.Eq) == 2 {
		left, err := valueToTLA(expr.Eq[0])
		if err != nil {
			return "", err
		}
		right, err := valueToTLA(expr.Eq[1])
		if err != nil {
			return "", err
		}
		return "(" + left + " = " + right + ")", nil
	}
	if len(expr.In) == 2 {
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
		return "(" + left + " \\in {" + strings.Join(parts, ", ") + "})", nil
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
