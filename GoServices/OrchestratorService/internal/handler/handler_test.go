package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"orchestrator/internal/client"
	"strings"
	"testing"
)

func TestAnalyzeWithExplanation(t *testing.T) {
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/chat/generate":
			w.Write([]byte(`{"type":"message_dto","MessageType":"RequestStarted"}` + "\n"))
			w.Write([]byte(`{"type":"parsed_behaviour_model_dto","Definitions":[],"Properties":[{"PropertyType":"Invariant"}]}` + "\n"))
		case "/api/chat/explain":
			var request client.ExplanationRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if request.UserPrompt != "Test requirements" {
				t.Error("incorrect user prompt")
			}
			if !json.Valid(request.BehaviourModel) {
				t.Error("invalid behaviour model")
			}
			if !json.Valid([]byte(request.ModelCheckerResult)) {
				t.Error("invalid model checker result")
			}
			w.Write([]byte(`{"type":"message_dto","MessageType":"RequestStarted"}` + "\n"))
			w.Write([]byte(`{"type":"explanation_response_dto","Review":"Property holds","Hints":[]}` + "\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer llm.Close()

	checker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"CHECK_COMPLETED","engine":"TLC","results":[{"property_id":"Property1","property_type":"invariant","status":"PROPERTY_HOLDS"}]}`))
	}))
	defer checker.Close()

	h := NewHandler(client.NewLLMClient(llm.URL), client.NewModelCheckerClient(checker.URL))
	request := httptest.NewRequest(http.MethodPost, "/api/chat/", strings.NewReader(`{"Prompt":"Test requirements"}`))
	response := httptest.NewRecorder()
	h.Analyze(response, request)

	expected := []string{
		"parsed_behaviour_model_dto",
		"ModelCheckerWorking",
		"model_checker_result",
		"LLMWritingExplanation",
		"explanation_response_dto",
		"Finished",
	}

	body := response.Body.String()
	position := 0
	for _, value := range expected {
		index := strings.Index(body[position:], value)
		if index == -1 {
			t.Fatalf("missing or incorrect order: %s\n%s", value, body)
		}
		position += index + len(value)
	}
}
func TestExplanationError(t *testing.T) {
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/chat/generate":
			w.Write([]byte(`{"type":"parsed_behaviour_model_dto","Definitions":[],"Properties":[{"PropertyType":"Invariant"}]}` + "\n"))
		case "/api/chat/explain":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer llm.Close()

	checker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"CHECK_COMPLETED","engine":"TLC","results":[{"property_id":"Property1","property_type":"invariant","status":"PROPERTY_HOLDS"}]}`))
	}))
	defer checker.Close()

	h := NewHandler(client.NewLLMClient(llm.URL), client.NewModelCheckerClient(checker.URL))
	request := httptest.NewRequest(http.MethodPost, "/api/chat/", strings.NewReader(`{"Prompt":"Test requirements"}`))
	response := httptest.NewRecorder()
	h.Analyze(response, request)

	body := response.Body.String()
	if !strings.Contains(body, `"type":"model_checker_result"`) {
		t.Fatal("model checker result is missing")
	}
	if !strings.Contains(body, `"stage":"explanation"`) {
		t.Fatal("explanation error is missing")
	}
	if strings.Contains(body, `"status":"Finished"`) {
		t.Fatal("unexpected Finished status")
	}
}

func TestIncompleteVerification(t *testing.T) {
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat/generate" {
			t.Error("unexpected explanation request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"type":"parsed_behaviour_model_dto","Definitions":[],"Properties":[{"PropertyType":"Invariant"}]}` + "\n"))
	}))
	defer llm.Close()

	checker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"CHECK_INCOMPLETE","engine":"TLC","results":[]}`))
	}))
	defer checker.Close()

	h := NewHandler(client.NewLLMClient(llm.URL), client.NewModelCheckerClient(checker.URL))
	request := httptest.NewRequest(http.MethodPost, "/api/chat/", strings.NewReader(`{"Prompt":"Test requirements"}`))
	response := httptest.NewRecorder()
	h.Analyze(response, request)

	body := response.Body.String()
	if !strings.Contains(body, `"stage":"model_checker"`) {
		t.Fatal("model checker error is missing")
	}
	if strings.Contains(body, "LLMWritingExplanation") {
		t.Fatal("unexpected explanation stage")
	}
	if strings.Contains(body, `"status":"Finished"`) {
		t.Fatal("unexpected Finished status")
	}
}
