package compiler

import (
	"fmt"
	"strings"

	"modelchecker/internal/validator"
)

func Compile(model validator.Model) (string, error) {
	if err := validator.Validate(model); err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("---- MODULE Model ----\n")
	b.WriteString("EXTENDS Naturals\n\n")

	names := []string{}
	for _, v := range model.Variables {
		names = append(names, v.Name)
	}
	b.WriteString("VARIABLES " + strings.Join(names, ", ") + "\n")
	b.WriteString("vars == <<" + strings.Join(names, ", ") + ">>\n\n")

	b.WriteString("Init ==\n")
	for _, v := range model.Variables {
		value, err := valueToTLA(model.Initial[v.Name])
		if err != nil {
			return "", err
		}
		b.WriteString("    /\\ " + v.Name + " = " + value + "\n")
	}

	for _, t := range model.Transitions {
		b.WriteString("\n" + t.Name + " ==\n")
		guard, err := CompileExpression(t.Guard)
		if err != nil {
			return "", fmt.Errorf("%s: %w", t.Name, err)
		}
		b.WriteString("    /\\ " + guard + "\n")

		changed := make(map[string]bool)
		for _, effect := range t.Effects {
			name := effect.Set[0].(string)
			value, err := valueToTLA(effect.Set[1])
			if err != nil {
				return "", err
			}
			b.WriteString("    /\\ " + name + "' = " + value + "\n")
			changed[name] = true
		}

		unchanged := []string{}
		for _, name := range names {
			if !changed[name] {
				unchanged = append(unchanged, name)
			}
		}
		if len(unchanged) > 0 {
			b.WriteString("    /\\ UNCHANGED <<" + strings.Join(unchanged, ", ") + ">>\n")
		}
	}

	b.WriteString("\nNext ==\n")
	if len(model.Transitions) == 0 {
		b.WriteString("    FALSE\n")
	} else {
		for _, t := range model.Transitions {
			b.WriteString("    \\/ " + t.Name + "\n")
		}
	}

	b.WriteString("\nSpec == Init /\\ [][Next]_vars\n")
	for _, property := range model.Properties {
		if property.Type != "invariant" && property.Type != "forbidden_state" {
			continue
		}
		expr, err := CompileExpression(property.Expression)
		if err != nil {
			return "", fmt.Errorf("property %s: %w", property.ID, err)
		}

		if property.Type == "forbidden_state" {
			expr = "~(" + expr + ")"
		}

		b.WriteString("\n" + property.ID + " == " + expr + "\n")
	}
	b.WriteString("\n====\n")
	return b.String(), nil
}
