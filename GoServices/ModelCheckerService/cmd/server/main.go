package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"modelchecker/internal/compiler"
	"modelchecker/internal/runner"
	"modelchecker/internal/validator"
)

type Response struct {
	Status  string                  `json:"status"`
	Engine  string                  `json:"engine"`
	Results []runner.PropertyResult `json:"results,omitempty"`
	Error   string                  `json:"error,omitempty"`
}

func checkHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10*1024*1024)
	model, err := decodeModel(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "MODEL_INVALID",
			Error:  err.Error(),
		})
		return
	}

	if len(model.Properties) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "MODEL_INVALID",
			Error:  "no properties specified",
		})
		return
	}

	code, err := compiler.Compile(model)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "MODEL_INVALID",
			Error:  err.Error(),
		})
		return
	}

	jarPath := os.Getenv("TLC_JAR_PATH")
	if jarPath == "" {
		jarPath = "/app/tools/tla2tools.jar"
	}

	json.NewEncoder(w).Encode(checkProperties(model.Properties, code, jarPath, runner.Run))
}

func checkProperties(properties []validator.Property, code, jarPath string, run func(string, string, string, string) runner.Result) Response {
	response := Response{
		Status:  "CHECK_COMPLETED",
		Engine:  "TLC",
		Results: []runner.PropertyResult{},
	}

	// Reuse reachability proofs only within this model, preserving each property ID.
	proofs := make(map[string]runner.PropertyResult)
	for _, property := range properties {
		var guard string
		if property.Type == "reachable" || property.Type == "reachable_terminal" {
			guard, _ = compiler.CompileExpression(property.Expression)
			if proof, ok := proofs[guard]; ok {
				proof.PropertyID, proof.PropertyType = property.ID, property.Type
				response.Results = append(response.Results, proof)
				continue
			}
		}
		result := run(
			code,
			jarPath,
			property.ID,
			property.Type,
		)
		propertyResult := runner.InterpretResult(
			result,
			property.ID,
			property.Type,
		)
		if guard != "" && (propertyResult.Status == "PROPERTY_HOLDS" || propertyResult.Status == "PROPERTY_VIOLATED") {
			proofs[guard] = propertyResult
		}
		response.Results = append(response.Results, propertyResult)
		if propertyResult.Status == "ENGINE_ERROR" ||
			propertyResult.Status == "TIMEOUT" {
			response.Status = "CHECK_INCOMPLETE"
			log.Printf(
				"TLC failure for %s: %s\n%s",
				property.ID,
				propertyResult.Status,
				result.Output,
			)
		}
	}

	return response
}

func main() {
	http.HandleFunc("/check", checkHandler)
	log.Println("Model Checker started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
