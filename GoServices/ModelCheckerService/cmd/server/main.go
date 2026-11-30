package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"modelchecker/internal/compiler"
	"modelchecker/internal/runner"
	"modelchecker/internal/validator"
)

type Response struct {
	Status         string                 `json:"status"`
	PropertyID     string                 `json:"property_id,omitempty"`
	Engine         string                 `json:"engine"`
	Counterexample *runner.Counterexample `json:"counterexample,omitempty"`
	Output         string                 `json:"output,omitempty"`
	Error          string                 `json:"error,omitempty"`
}

func checkHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var model validator.Model
	if err := json.NewDecoder(r.Body).Decode(&model); err != nil {
		json.NewEncoder(w).Encode(Response{
			Status: "MODEL_INVALID",
			Error:  err.Error(),
		})
		return
	}

	if len(model.Properties) == 0 {
		json.NewEncoder(w).Encode(Response{
			Status: "MODEL_INVALID",
			Error:  "no properties specified",
		})
		return
	}

	property := model.Properties[0]

	if property.Type != "invariant" && property.Type != "forbidden_state" {
		json.NewEncoder(w).Encode(Response{
			Status: "MODEL_INVALID",
			Error:  "unsupported property type",
		})
		return
	}

	code, err := compiler.Compile(model)
	if err != nil {
		json.NewEncoder(w).Encode(Response{
			Status: "MODEL_INVALID",
			Error:  err.Error(),
		})
		return
	}

	result := runner.Run(code, "/app/tools/tla2tools.jar", property.ID)

	response := Response{
		PropertyID: property.ID,
		Engine:     "TLC",
		Output:     result.Output,
	}

	switch {
	case result.Error != nil && result.Error.Error() == "TIMEOUT":
		response.Status = "TIMEOUT"

	case strings.Contains(result.Output, "Invariant "+property.ID+" is violated"):
		response.Status = "PROPERTY_VIOLATED"
		response.Counterexample = runner.ParseCounterexample(result.Output)

	case result.Error == nil && strings.Contains(result.Output, "Model checking completed. No error has been found."):
		response.Status = "PROPERTY_HOLDS"

	default:
		response.Status = "ENGINE_ERROR"
		if result.Error != nil {
			response.Error = result.Error.Error()
		}
	}

	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/check", checkHandler)
	log.Println("Model Checker started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
