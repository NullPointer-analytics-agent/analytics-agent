package validator

import "testing"

func TestValidModel(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{
				Name:   "status",
				Type:   "enum",
				Values: []string{"Created", "Approved", "Cancelled"},
			},
			{
				Name: "approved",
				Type: "boolean",
			},
		},
		Initial: map[string]interface{}{
			"status":   "Created",
			"approved": false,
		},
	}
	err := Validate(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestDuplicateVariable(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "status", Type: "boolean"},
			{Name: "status", Type: "boolean"},
		},
		Initial: map[string]interface{}{
			"status": true,
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected duplicate variable error")
	}
}
func TestMissingInitialValue(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "approved", Type: "boolean"},
		},
		Initial: map[string]interface{}{},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected missing initial value error")
	}
}
func TestInvalidBoolean(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "approved", Type: "boolean"},
		},
		Initial: map[string]interface{}{
			"approved": "yes",
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected boolean validation error")
	}
}

func TestInvalidEnum(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{
				Name:   "status",
				Type:   "enum",
				Values: []string{"Created", "Approved"},
			},
		},
		Initial: map[string]interface{}{
			"status": "Deleted",
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected enum validation error")
	}
}
func TestUnknownType(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "status", Type: "banana"},
		},
		Initial: map[string]interface{}{
			"status": "Created",
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected unknown type error")
	}
}

func TestIntegerOutOfRange(t *testing.T) {
	min := 0
	max := 3
	model := Model{
		Variables: []Variable{
			{
				Name: "attempts",
				Type: "integer",
				Min:  &min,
				Max:  &max,
			},
		},
		Initial: map[string]interface{}{
			"attempts": float64(10),
		},
	}
	err := Validate(model)

	if err == nil {
		t.Fatal("expected integer range error")
	}
}
func TestValidInteger(t *testing.T) {
	min := 0
	max := 5
	model := Model{
		Variables: []Variable{
			{
				Name: "attempts",
				Type: "integer",
				Min:  &min,
				Max:  &max,
			},
		},
		Initial: map[string]interface{}{
			"attempts": float64(3),
		},
	}
	err := Validate(model)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestInvalidInteger(t *testing.T) {
	min := 0
	max := 10
	model := Model{
		Variables: []Variable{
			{
				Name: "attempts",
				Type: "integer",
				Min:  &min,
				Max:  &max,
			},
		},
		Initial: map[string]interface{}{
			"attempts": 2.5,
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected integer validation error")
	}
}
func TestEmptyModel(t *testing.T) {
	model := Model{
		Variables: []Variable{},
		Initial:   map[string]interface{}{},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected empty model error")
	}
}
func TestUnknownInitialVariable(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "approved", Type: "boolean"},
		},
		Initial: map[string]interface{}{
			"approved": false,
			"unknown":  true,
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected unknown initial variable error")
	}
}
func TestDuplicateEnumValues(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{
				Name:   "status",
				Type:   "enum",
				Values: []string{"Created", "Created"},
			},
		},
		Initial: map[string]interface{}{
			"status": "Created",
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected duplicate enum value error")
	}
}

func TestInvalidVariableName(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "123status", Type: "boolean"},
		},
		Initial: map[string]interface{}{
			"123status": true,
		},
	}
	err := Validate(model)
	if err == nil {
		t.Fatal("expected invalid variable name error")
	}
}
