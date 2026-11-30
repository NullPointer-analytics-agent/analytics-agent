package adapter

import (
	"reflect"
	"testing"

	"modelchecker/internal/dto"
	"modelchecker/internal/validator"
)

func TestConvertComparison(t *testing.T) {
	value := 5
	source := &dto.ParsedExpression{
		TreeRoot: &dto.ExpressionNode{
			NodeType: "Gt",
			LeftChild: &dto.ExpressionNode{
				NodeType:               "VariableReference",
				ReferencedVariableName: "x",
			},
			RightChild: &dto.ExpressionNode{
				NodeType: "ConstantValue",
				Value: &dto.ValueContainer{
					IntValue: &value,
				},
			},
		},
	}
	expected := validator.Expression{
		Gt: []interface{}{
			map[string]interface{}{"var": "x"},
			float64(5),
		},
	}
	result, err := ConvertExpression(source)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}

func TestConvertNestedExpression(t *testing.T) {
	source := &dto.ParsedExpression{
		TreeRoot: &dto.ExpressionNode{
			NodeType: "And",
			LeftChild: &dto.ExpressionNode{
				NodeType:               "VariableReference",
				ReferencedVariableName: "approved",
			},
			RightChild: &dto.ExpressionNode{
				NodeType: "Not",
				UnaryChild: &dto.ExpressionNode{
					NodeType:               "VariableReference",
					ReferencedVariableName: "blocked",
				},
			},
		},
	}
	expected := validator.Expression{
		And: []validator.Expression{
			{Var: "approved"},
			{
				Not: &validator.Expression{
					Var: "blocked",
				},
			},
		},
	}
	result, err := ConvertExpression(source)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}

func TestMissingTree(t *testing.T) {
	_, err := ConvertExpression(&dto.ParsedExpression{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUnknownNode(t *testing.T) {
	source := &dto.ParsedExpression{
		TreeRoot: &dto.ExpressionNode{
			NodeType: "Unknown",
		},
	}
	_, err := ConvertExpression(source)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMissingOperand(t *testing.T) {
	source := &dto.ParsedExpression{
		TreeRoot: &dto.ExpressionNode{
			NodeType: "Eq",
		},
	}
	_, err := ConvertExpression(source)
	if err == nil {
		t.Fatal("expected error")
	}
}
func TestCSharpComparisonOperators(t *testing.T) {
	value := 5
	operands := []interface{}{
		map[string]interface{}{"var": "x"},
		float64(5),
	}
	tests := []struct {
		nodeType string
		expected validator.Expression
	}{
		{"Equal", validator.Expression{Eq: operands}},
		{"NotEqual", validator.Expression{Neq: operands}},
		{"Greater", validator.Expression{Gt: operands}},
		{"Less", validator.Expression{Lt: operands}},
		{"GreaterOrEqual", validator.Expression{Gte: operands}},
		{"LessOrEqual", validator.Expression{Lte: operands}},
	}
	for _, test := range tests {
		t.Run(test.nodeType, func(t *testing.T) {
			source := &dto.ParsedExpression{
				TreeRoot: &dto.ExpressionNode{
					NodeType: test.nodeType,
					LeftChild: &dto.ExpressionNode{
						NodeType:               "VariableReference",
						ReferencedVariableName: "x",
					},
					RightChild: &dto.ExpressionNode{
						NodeType: "ConstantValue",
						Value: &dto.ValueContainer{
							IntValue: &value,
						},
					},
				},
			}
			result, err := ConvertExpression(source)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(result, test.expected) {
				t.Fatalf("expected %v, got %v", test.expected, result)
			}
		})
	}
}
