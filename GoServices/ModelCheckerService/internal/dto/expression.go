package dto

type ParsedExpression struct {
	TokenListLength int             `json:"TokenListLength"`
	Infix           []Token         `json:"Infix"`
	Rpn             []Token         `json:"Rpn"`
	TreeRoot        *ExpressionNode `json:"TreeRoot"`
}

type Token struct {
	TokenType              string          `json:"token_type"`
	OperatorType           string          `json:"OperatorType"`
	ReferencedVariableName string          `json:"ReferencedVariableName"`
	Value                  *ValueContainer `json:"Value"`
	LeftIsVariable         *bool           `json:"LeftIsVariable"`
}

type ExpressionNode struct {
	NodeType               string          `json:"NodeType"`
	UnaryChild             *ExpressionNode `json:"UnaryChild"`
	LeftChild              *ExpressionNode `json:"LeftChild"`
	RightChild             *ExpressionNode `json:"RightChild"`
	ReferencedVariableName string          `json:"ReferencedVariableName"`
	Value                  *ValueContainer `json:"Value"`
}
