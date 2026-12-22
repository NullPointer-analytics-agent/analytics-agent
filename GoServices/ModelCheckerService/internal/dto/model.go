package dto

type TerminalState struct {
	VariableName string
	EnumValue    string
}

type ParsedBehaviourModel struct {
	TerminalStates []TerminalState
	Type           string               `json:"type"`
	Definitions    []VariableDefinition `json:"Definitions"`
	InitialStates  []VariableState      `json:"InitialStates"`
	Transitions    []ParsedTransition   `json:"Transitions"`
	Properties     []ParsedProperty     `json:"Properties"`
}

type VariableDefinition struct {
	VariableName string   `json:"VariableName"`
	VariableType string   `json:"VariableType"`
	IntegerMin   *int     `json:"IntegerMin"`
	IntegerMax   *int     `json:"IntegerMax"`
	EnumValues   []string `json:"EnumValues"`
}

type ValueContainer struct {
	EnumValue *string `json:"EnumValue"`
	IntValue  *int    `json:"IntValue"`
	BoolValue *bool   `json:"BoolValue"`
}

type VariableState struct {
	ReferencedVariableName string         `json:"ReferencedVariableName"`
	Value                  ValueContainer `json:"Value"`
}

type ParsedTransition struct {
	Name    string            `json:"Name"`
	Guard   *ParsedExpression `json:"Guard"`
	Effects []VariableState   `json:"Effects"`
}

type ParsedProperty struct {
	PropertyType string            `json:"PropertyType"`
	Guard        *ParsedExpression `json:"Guard"`
}
