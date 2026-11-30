package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"modelchecker/internal/adapter"
	"modelchecker/internal/dto"
	"modelchecker/internal/validator"
)

func decodeModel(body io.Reader) (validator.Model, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return validator.Model{}, err
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return validator.Model{}, err
	}

	hasDefinitions := false
	hasVariables := false
	for name := range fields {
		switch strings.ToLower(name) {
		case "definitions":
			hasDefinitions = true
		case "variables":
			hasVariables = true
		}
	}

	if hasDefinitions && hasVariables {
		return validator.Model{}, fmt.Errorf("ambiguous model format")
	}

	if hasDefinitions {
		var source dto.ParsedBehaviourModel
		if err := json.Unmarshal(data, &source); err != nil {
			return validator.Model{}, err
		}
		return adapter.ConvertModel(source)
	}

	if hasVariables {
		var model validator.Model
		if err := json.Unmarshal(data, &model); err != nil {
			return validator.Model{}, err
		}
		return model, nil
	}

	return validator.Model{}, fmt.Errorf("unknown model format")
}
