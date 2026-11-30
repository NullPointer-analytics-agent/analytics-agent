package validator

// описывает условие
type Expression struct {
	Eq  []interface{} `json:"eq,omitempty"`
	In  []interface{} `json:"in,omitempty"`
	And []Expression  `json:"and,omitempty"`
	Or  []Expression  `json:"or,omitempty"`
	Not *Expression   `json:"not,omitempty"`
	Var string        `json:"var,omitempty"`
}

// описывает действие, изменяющее состояние
type Transition struct {
	Name    string     `json:"name"`
	Guard   Expression `json:"guard"`
	Effects []Effect   `json:"effects"`
}

// описывает изменение одной переменной
type Effect struct {
	Set []interface{} `json:"set"`
}
