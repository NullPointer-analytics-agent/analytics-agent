package service

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type ModelProperty struct {
	PropertyType string          `json:"PropertyType"`
	Guard        json.RawMessage `json:"Guard"`
}

type ModelProperties struct {
	Properties []ModelProperty `json:"Properties"`
}

func ValidateProperties(original, corrected json.RawMessage) error {
	var oldModel, newModel ModelProperties
	if err := json.Unmarshal(original, &oldModel); err != nil {
		return err
	}
	if err := json.Unmarshal(corrected, &newModel); err != nil {
		return err
	}
	if len(oldModel.Properties) == 0 {
		return fmt.Errorf("original model has no properties")
	}
	used := make([]bool, len(newModel.Properties))
	for i, oldProperty := range oldModel.Properties {
		found := false
		for j, newProperty := range newModel.Properties {
			if used[j] {
				continue
			}
			if oldProperty.PropertyType != newProperty.PropertyType {
				continue
			}
			equal, err := equalGuards(oldProperty.Guard, newProperty.Guard)
			if err != nil {
				return err
			}
			if equal {
				used[j] = true
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("property %d was removed or changed", i+1)
		}
	}
	return nil
}

func equalGuards(first, second json.RawMessage) (bool, error) {
	var a, b interface{}
	if len(first) > 0 {
		if err := json.Unmarshal(first, &a); err != nil {
			return false, err
		}
	}
	if len(second) > 0 {
		if err := json.Unmarshal(second, &b); err != nil {
			return false, err
		}
	}
	return reflect.DeepEqual(a, b), nil
}
