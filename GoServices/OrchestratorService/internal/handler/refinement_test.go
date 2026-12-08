package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"orchestrator/internal/client"
	"strings"
	"testing"
)

func TestHTTPAutomaticCorrection(t *testing.T) {
	model := `{"type":"parsed_behaviour_model_dto","Properties":[{"PropertyType":"DeadlockFree","Guard":null}]}`
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/chat/":
			fmt.Fprintln(w, model)
		case "/api/chat/explain":
			fmt.Fprintln(w, `{"type":"explanation_response_dto","Review":"Test review","Hints":[]}`)
		case "/api/chat/correct":
			var request client.CorrectRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if request.UserPrompt != "Original text" {
				t.Error("incorrect original text")
			}
			if !json.Valid(request.BehaviourModel) || !json.Valid([]byte(request.ModelCheckerResult)) {
				t.Error("invalid correction request")
			}
			fmt.Fprintln(w, `{"Text":"Corrected text"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer llm.Close()
	checkCalls := 0
	checker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkCalls++
		status := "PROPERTY_VIOLATED"
		if checkCalls == 2 {
			status = "PROPERTY_HOLDS"
		}
		fmt.Fprintf(w, `{"status":"CHECK_COMPLETED","results":[{"property_id":"Property1","property_type":"deadlock_free","status":"%s"}]}`, status)
	}))
	defer checker.Close()
	h := NewHandler(client.NewLLMClient(llm.URL), client.NewModelCheckerClient(checker.URL))
	request := httptest.NewRequest(http.MethodPost, "/api/chat/", strings.NewReader(`{"Prompt":"Original text","AutoCorrect":true}`))
	response := httptest.NewRecorder()
	h.Analyze(response, request)
	if response.Code != http.StatusOK {
		t.Fatal(response.Code)
	}
	frames := strings.Split(strings.TrimSpace(response.Body.String()), "\n")
	found := false
	for _, line := range frames {
		var frame AnalysisFrame
		if err := json.Unmarshal([]byte(line), &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Type == "analysis_result" {
			found = true
			if !frame.Verified || !frame.Corrected || frame.Text != "Corrected text" {
				t.Fatal("incorrect final result")
			}
		}
	}
	if !found {
		t.Fatal("analysis result was not returned")
	}
	if checkCalls != 2 {
		t.Fatal("incorrect number of verification calls")
	}
	if !strings.Contains(response.Body.String(), `"status":"Finished"`) {
		t.Fatal("analysis was not finished")
	}
}

func TestHTTPRefinement(t *testing.T) {
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/chat/refine":
			var request client.RefineRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if request.PreviousText != "Previous process" || request.UserPrompt != "Add cancellation" {
				t.Error("incorrect refinement request")
			}
			fmt.Fprintln(w, `{"Text":"Updated process"}`)
		case "/api/chat/":
			var request AnalyzeRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if request.Prompt != "Updated process" {
				t.Error("refined text was not used")
			}
			fmt.Fprintln(w, `{"type":"parsed_behaviour_model_dto","Properties":[{"PropertyType":"DeadlockFree","Guard":null}]}`)
		case "/api/chat/explain":
			fmt.Fprintln(w, `{"type":"explanation_response_dto","Review":"Test review","Hints":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer llm.Close()
	checker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"status":"CHECK_COMPLETED","results":[{"property_id":"Property1","property_type":"deadlock_free","status":"PROPERTY_HOLDS"}]}`)
	}))
	defer checker.Close()
	h := NewHandler(client.NewLLMClient(llm.URL), client.NewModelCheckerClient(checker.URL))
	request := httptest.NewRequest(http.MethodPost, "/api/chat/", strings.NewReader(`{"Prompt":"Add cancellation","PreviousText":"Previous process","AutoCorrect":true}`))
	response := httptest.NewRecorder()
	h.Analyze(response, request)
	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatal(response.Code)
	}
	if !strings.Contains(body, `"text":"Updated process"`) {
		t.Fatal("updated process was not returned")
	}
	if !strings.Contains(body, `"verified":true`) {
		t.Fatal("model was not verified")
	}
	if !strings.Contains(body, `"corrected":false`) {
		t.Fatal("unexpected automatic correction")
	}
	if !strings.Contains(body, `"status":"Finished"`) {
		t.Fatal("analysis was not finished")
	}
}
