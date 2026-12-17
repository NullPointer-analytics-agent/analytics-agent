package validator

import "testing"

func TestValidTransition(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{
				Name:   "status",
				Type:   "enum",
				Values: []string{"Created", "Approved"},
			},
		},
		Initial: map[string]interface{}{
			"status": "Created",
		},
		Transitions: []Transition{
			{
				Name: "Approve",
				Effects: []Effect{
					{Set: []interface{}{"status", "Approved"}},
				},
			},
		},
	}
	if err := Validate(model); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnknownEffectVariable(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "approved", Type: "boolean"},
		},
		Initial: map[string]interface{}{
			"approved": false,
		},
		Transitions: []Transition{
			{
				Name: "Approve",
				Effects: []Effect{
					{Set: []interface{}{"unknown", true}},
				},
			},
		},
	}
	if err := Validate(model); err == nil {
		t.Fatal("expected unknown variable error")
	}
}

func TestDuplicateTransition(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "approved", Type: "boolean"},
		},
		Initial: map[string]interface{}{
			"approved": false,
		},
		Transitions: []Transition{
			{
				Name: "Approve",
				Effects: []Effect{
					{Set: []interface{}{"approved", true}},
				},
			},
			{
				Name: "Approve",
				Effects: []Effect{
					{Set: []interface{}{"approved", false}},
				},
			},
		},
	}
	if err := Validate(model); err == nil {
		t.Fatal("expected duplicate transition error")
	}
}

func TestInvalidEffectValue(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{
				Name:   "status",
				Type:   "enum",
				Values: []string{"Created", "Approved"},
			},
		},
		Initial: map[string]interface{}{
			"status": "Created",
		},
		Transitions: []Transition{
			{
				Name: "Approve",
				Effects: []Effect{
					{Set: []interface{}{"status", "Deleted"}},
				},
			},
		},
	}
	if err := Validate(model); err == nil {
		t.Fatal("expected invalid effect value error")
	}
}

func TestDuplicateEffect(t *testing.T) {
	model := Model{
		Variables: []Variable{
			{Name: "approved", Type: "boolean"},
		},
		Initial: map[string]interface{}{
			"approved": false,
		},
		Transitions: []Transition{
			{
				Name: "Approve",
				Effects: []Effect{
					{Set: []interface{}{"approved", true}},
					{Set: []interface{}{"approved", false}},
				},
			},
		},
	}
	if err := Validate(model); err == nil {
		t.Fatal("expected duplicate effect error")
	}
}
