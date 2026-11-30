package compiler

import (
	"testing"

	"modelchecker/internal/validator"
)

func TestCompileComparisons(t *testing.T) {
	operands := []interface{}{
		map[string]interface{}{"var": "x"},
		float64(5),
	}
	tests := []struct {
		name     string
		expr     validator.Expression
		expected string
	}{
		{
			"equal",
			validator.Expression{Eq: operands},
			"(x = 5)",
		},
		{
			"not equal",
			validator.Expression{Neq: operands},
			"(x /= 5)",
		},
		{
			"greater",
			validator.Expression{Gt: operands},
			"(x > 5)",
		},
		{
			"less",
			validator.Expression{Lt: operands},
			"(x < 5)",
		},
		{
			"greater or equal",
			validator.Expression{Gte: operands},
			"(x >= 5)",
		},
		{
			"less or equal",
			validator.Expression{Lte: operands},
			"(x <= 5)",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := CompileExpression(test.expr)
			if err != nil {
				t.Fatal(err)
			}
			if result != test.expected {
				t.Errorf(
					"expected %s, got %s",
					test.expected,
					result,
				)
			}
		})
	}
}
func TestCompileNestedExpression(t *testing.T) {
	expr := validator.Expression{
		And: []validator.Expression{
			{
				Gt: []interface{}{
					map[string]interface{}{"var": "x"},
					float64(5),
				},
			},
			{
				Eq: []interface{}{
					map[string]interface{}{"var": "file_valid"},
					true,
				},
			},
		},
	}
	result, err := CompileExpression(expr)
	if err != nil {
		t.Fatal(err)
	}
	expected := "((x > 5) /\\ (file_valid = TRUE))"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}
func TestInvalidComparison(t *testing.T) {
	expr := validator.Expression{
		Eq: []interface{}{true},
	}
	_, err := CompileExpression(expr)
	if err == nil {
		t.Fatal("expected comparison error")
	}
}
