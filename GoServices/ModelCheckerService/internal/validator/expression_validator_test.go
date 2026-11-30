package validator

import "testing"

func TestValidateExpressions(t *testing.T) {
	variables := map[string]Variable{
		"x": {
			Name: "x",
			Type: "integer",
		},
		"valid": {
			Name: "valid",
			Type: "boolean",
		},
	}
	x := map[string]interface{}{"var": "x"}
	valid := map[string]interface{}{"var": "valid"}
	unknown := map[string]interface{}{"var": "unknown"}
	tests := []struct {
		name      string
		expr      Expression
		wantError bool
	}{
		{
			"valid comparison",
			Expression{Gt: []interface{}{x, float64(5)}},
			false,
		},
		{
			"valid boolean",
			Expression{Eq: []interface{}{valid, true}},
			false,
		},
		{
			"unknown variable",
			Expression{Eq: []interface{}{unknown, true}},
			true,
		},
		{
			"different types",
			Expression{Eq: []interface{}{x, true}},
			true,
		},
		{
			"boolean greater than boolean",
			Expression{Gt: []interface{}{valid, true}},
			true,
		},
		{
			"missing operand",
			Expression{Eq: []interface{}{x}},
			true,
		},
		{
			"empty expression",
			Expression{},
			true,
		},
		{
			"multiple operations",
			Expression{
				Eq: []interface{}{x, float64(5)},
				Gt: []interface{}{x, float64(2)},
			},
			true,
		},
		{
			"nested expression",
			Expression{
				And: []Expression{
					{Gt: []interface{}{x, float64(5)}},
					{Var: "valid"},
				},
			},
			false,
		},
		{
			"invalid nested expression",
			Expression{
				And: []Expression{
					{Var: "valid"},
					{Var: "unknown"},
				},
			},
			true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateExpression(test.expr, variables)
			if (err != nil) != test.wantError {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
