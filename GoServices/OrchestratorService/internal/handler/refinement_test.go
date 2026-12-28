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

	fixCalls := 0
	generateCalls := 0

	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/chat/generate":
			generateCalls++

			var request AnalyzeRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			expected := "Original text"
			if generateCalls == 2 {
				expected = "Corrected text"
			}

			if request.Prompt != expected {
				t.Error("incorrect generation prompt")
			}

			fmt.Fprintln(w, model)

		case "/api/chat/explain":
			fmt.Fprintln(w, `{"type":"explanation_response_dto","Review":"Test review","Hints":["Add transition"]}`)

		case "/api/chat/fix":
			fixCalls++

			var request client.FixRequest

			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if request.UserPrompt != "Original text" {
				t.Error("incorrect original text")
			}

			if request.Review != "Test review" {
				t.Error("incorrect review")
			}

			if len(request.Hints) != 1 || request.Hints[0] != "Add transition" {
				t.Error("incorrect hints")
			}

			fmt.Fprintln(w, `{"type":"message_dto","MessageType":"RequestStarted"}`)
			fmt.Fprintln(w, `{"type":"message_dto","MessageType":"ChunkRecieved","Message":"Partial response"}`)
			fmt.Fprintln(w, `{"type":"fixed_prompt_dto","FixedPrompt":"Corrected text","Comment":"Transition added"}`)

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

	h := NewHandler(
		client.NewLLMClient(llm.URL),
		client.NewModelCheckerClient(checker.URL),
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/chat/",
		strings.NewReader(`{"Prompt":"Original text","AutoCorrect":true}`),
	)

	response := httptest.NewRecorder()
	h.Analyze(response, request)

	if response.Code != http.StatusOK {
		t.Fatal(response.Code)
	}

	frames := strings.Split(
		strings.TrimSpace(response.Body.String()),
		"\n",
	)

	found := false

	for _, line := range frames {
		var frame AnalysisFrame

		if err := json.Unmarshal([]byte(line), &frame); err != nil {
			t.Fatal(err)
		}

		if frame.Type == "analysis_result" {
			found = true

			if !frame.Verified || !frame.Corrected {
				t.Fatal("incorrect verification result")
			}

			if frame.Text != "Corrected text" {
				t.Fatal("incorrect final text")
			}

			if frame.Comment != "Transition added" {
				t.Fatal("correction comment was lost")
			}
		}
	}

	if !found {
		t.Fatal("analysis result was not returned")
	}

	if checkCalls != 2 {
		t.Fatal("incorrect number of verification calls")
	}

	if generateCalls != 2 {
		t.Fatal("incorrect number of generation calls")
	}

	if fixCalls != 1 {
		t.Fatal("incorrect number of correction calls")
	}

	body := response.Body.String()

	if !strings.Contains(body, `"type":"fixed_prompt_dto"`) {
		t.Fatal("fixed prompt frame is missing")
	}

	if !strings.Contains(body, `"status":"Finished"`) {
		t.Fatal("analysis was not finished")
	}
}

func TestHTTPRefinementNotSupported(t *testing.T) {
	h := &Handler{}

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/chat/",
		strings.NewReader(`{"Prompt":"Add cancellation","PreviousText":"Previous process","AutoCorrect":true}`),
	)

	response := httptest.NewRecorder()
	h.Analyze(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatal("unsupported refinement was accepted")
	}

	if !strings.Contains(
		response.Body.String(),
		"previous text refinement is not supported",
	) {
		t.Fatal("incorrect error message")
	}
}

func TestRejectedCorrectionIsNotPublished(t *testing.T) {
	for _, failure := range []string{"changed", "incomplete", "generation"} {
		t.Run(failure, func(t *testing.T) {
			generated, checked := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/chat/generate":
					generated++
					if generated == 2 && failure == "generation" {
						http.Error(w, "unavailable", 503)
						return
					}
					property := "DeadlockFree"
					if generated == 2 && failure == "changed" {
						property = "Invariant"
					}
					fmt.Fprintf(w, `{"type":"parsed_behaviour_model_dto","Properties":[{"PropertyType":"%s"}]}`, property)
				case "/check":
					checked++
					if checked > 1 {
						fmt.Fprint(w, `{"status":"CHECK_INCOMPLETE"}`)
						return
					}
					fmt.Fprint(w, `{"status":"CHECK_COMPLETED","results":[{"property_id":"Property1","property_type":"deadlock_free","status":"PROPERTY_VIOLATED"}]}`)
				case "/api/chat/explain":
					fmt.Fprint(w, `{"type":"explanation_response_dto","Review":"violation","Hints":[]}`)
				case "/api/chat/fix":
					fmt.Fprint(w, `{"type":"fixed_prompt_dto","FixedPrompt":"candidate"}`)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			h := NewHandler(client.NewLLMClient(server.URL), client.NewModelCheckerClient(server.URL))
			out := httptest.NewRecorder()
			h.Analyze(out, httptest.NewRequest("POST", "/api/chat/", strings.NewReader(`{"Prompt":"original","AutoCorrect":true}`)))
			body := out.Body.String()
			if !strings.Contains(body, "PROPERTY_VIOLATED") || !strings.Contains(body, `"stage":"correction"`) || strings.Contains(body, "candidate") || strings.Contains(body, "Finished") {
				t.Fatal(body)
			}
		})
	}
}

func TestTrailingJSONRejected(t *testing.T) {
	out := httptest.NewRecorder()
	(&Handler{}).Analyze(out, httptest.NewRequest("POST", "/api/chat/", strings.NewReader(`{"Prompt":"test"} {}`)))
	if out.Code != 400 {
		t.Fatal(out.Code)
	}
}
