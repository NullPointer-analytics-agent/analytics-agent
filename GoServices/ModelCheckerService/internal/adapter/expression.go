package adapter

import (
	"fmt"
	"modelchecker/internal/dto"
	"modelchecker/internal/validator"
)

func ConvertExpression(expr *dto.ParsedExpression) (validator.Expression, error) {
	if expr == nil || expr.TreeRoot == nil {
		return validator.Expression{}, fmt.Errorf("expression tree is missing")
	}
	return convertNode(expr.TreeRoot)
}

func convertNode(node *dto.ExpressionNode) (validator.Expression, error) {
	if node == nil {
		return validator.Expression{}, fmt.Errorf("expression node is missing")
	}
	switch node.NodeType {
	case "And", "Or":
		left, err := convertNode(node.LeftChild)
		if err != nil {
			return validator.Expression{}, err
		}
		right, err := convertNode(node.RightChild)
		if err != nil {
			return validator.Expression{}, err
		}
		children := []validator.Expression{left, right}
		if node.NodeType == "And" {
			return validator.Expression{And: children}, nil
		}
		return validator.Expression{Or: children}, nil
	case "Not":
		child, err := convertNode(node.UnaryChild)
		if err != nil {
			return validator.Expression{}, err
		}
		return validator.Expression{Not: &child}, nil
	case "Eq", "Neq", "Gt", "Lt", "Gte", "Lte",
		"Equal", "NotEqual", "Greater", "Less", "GreaterOrEqual", "LessOrEqual":
		left, err := convertOperand(node.LeftChild)
		if err != nil {
			return validator.Expression{}, err
		}
		right, err := convertOperand(node.RightChild)
		if err != nil {
			return validator.Expression{}, err
		}
		operands := []interface{}{left, right}
		switch node.NodeType {
		case "Eq", "Equal":
			return validator.Expression{Eq: operands}, nil
		case "Neq", "NotEqual":
			return validator.Expression{Neq: operands}, nil
		case "Gt", "Greater":
			return validator.Expression{Gt: operands}, nil
		case "Lt", "Less":
			return validator.Expression{Lt: operands}, nil
		case "Gte", "GreaterOrEqual":
			return validator.Expression{Gte: operands}, nil
		case "Lte", "LessOrEqual":
			return validator.Expression{Lte: operands}, nil
		}
	case "VariableReference":
		if node.ReferencedVariableName == "" {
			return validator.Expression{}, fmt.Errorf("variable name is missing")
		}
		return validator.Expression{Var: node.ReferencedVariableName}, nil
	}
	return validator.Expression{}, fmt.Errorf("unsupported node type: %s", node.NodeType)
}

func convertOperand(node *dto.ExpressionNode) (interface{}, error) {
	if node == nil {
		return nil, fmt.Errorf("operand is missing")
	}
	switch node.NodeType {
	case "VariableReference":
		if node.ReferencedVariableName == "" {
			return nil, fmt.Errorf("variable name is missing")
		}
		return map[string]interface{}{
			"var": node.ReferencedVariableName,
		}, nil
	case "ConstantValue":
		if node.Value == nil {
			return nil, fmt.Errorf("constant value is missing")
		}
		return convertValue(*node.Value)
	default:
		return nil, fmt.Errorf("unsupported operand type: %s", node.NodeType)
	}
}
