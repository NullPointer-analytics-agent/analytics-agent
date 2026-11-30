package validator

type Expression struct {
	Eq  []interface{} `json:"eq,omitempty"`
	Neq []interface{} `json:"neq,omitempty"`
	Gt  []interface{} `json:"gt,omitempty"`
	Lt  []interface{} `json:"lt,omitempty"`
	Gte []interface{} `json:"gte,omitempty"`
	Lte []interface{} `json:"lte,omitempty"`
	In  []interface{} `json:"in,omitempty"`
	And []Expression  `json:"and,omitempty"`
	Or  []Expression  `json:"or,omitempty"`
	Not *Expression   `json:"not,omitempty"`
	Var string        `json:"var,omitempty"`
}

type Transition struct {
	Name    string     `json:"name"`
	Guard   Expression `json:"guard"`
	Effects []Effect   `json:"effects"`
}
type Effect struct {
	Set []interface{} `json:"set"`
}
