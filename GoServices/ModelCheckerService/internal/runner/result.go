package runner

import "strings"

type PropertyResult struct {
	Status         string          `json:"status"`
	PropertyID     string          `json:"property_id"`
	PropertyType   string          `json:"property_type"`
	Counterexample *Counterexample `json:"counterexample,omitempty"`
	Witness        *Counterexample `json:"witness,omitempty"`
	Error          string          `json:"error,omitempty"`
}

func InterpretResult(
	result Result,
	propertyID string,
	propertyType string,
) PropertyResult {
	response := PropertyResult{
		PropertyID:   propertyID,
		PropertyType: propertyType,
	}
	if result.Error != nil &&
		result.Error.Error() == "TIMEOUT" {
		response.Status = "TIMEOUT"
		return response
	}
	violated := strings.Contains(
		result.Output,
		"Invariant "+propertyID+" is violated",
	)
	deadlock := strings.Contains(
		result.Output,
		"Deadlock reached",
	)
	success := result.Error == nil &&
		strings.Contains(
			result.Output,
			"Model checking completed. No error has been found.",
		)
	switch propertyType {
	case "invariant", "forbidden_state":
		if violated {
			response.Status = "PROPERTY_VIOLATED"
			response.Counterexample = ParseCounterexample(
				result.Output,
			)
			return response
		}
		if success {
			response.Status = "PROPERTY_HOLDS"
			return response
		}
	case "reachable", "reachable_terminal":
		if violated {
			response.Status = "PROPERTY_HOLDS"
			response.Witness = ParseCounterexample(
				result.Output,
			)
			return response
		}
		if success {
			response.Status = "PROPERTY_VIOLATED"
			return response
		}
	case "deadlock_free":
		if deadlock {
			response.Status = "PROPERTY_VIOLATED"
			response.Counterexample = ParseCounterexample(
				result.Output,
			)
			return response
		}
		if success {
			response.Status = "PROPERTY_HOLDS"
			return response
		}
	}
	response.Status = "ENGINE_ERROR"
	if result.Error != nil {
		response.Error = result.Error.Error()
	} else {
		response.Error = "unexpected TLC result"
	}
	return response
}
