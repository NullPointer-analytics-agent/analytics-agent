package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

var testModel = json.RawMessage(`{
	"Properties":[
		{"PropertyType":"DeadlockFree","Guard":null}
	]
}`)

var testHolds = json.RawMessage(`{
	"status":"CHECK_COMPLETED",
	"results":[
		{"property_id":"Property1","property_type":"deadlock_free","status":"PROPERTY_HOLDS"}
	]
}`)

var testViolated = json.RawMessage(`{
	"status":"CHECK_COMPLETED",
	"results":[
		{"property_id":"Property1","property_type":"deadlock_free","status":"PROPERTY_VIOLATED"}
	]
}`)

type mockLLM struct {
	models  []json.RawMessage
	prompts []string
	calls   int
}

func (m *mockLLM) Generate(ctx context.Context, prompt string, onFrame func(json.RawMessage) error) (json.RawMessage, error) {
	m.prompts = append(m.prompts, prompt)
	if m.calls >= len(m.models) {
		return nil, errors.New("unexpected generation call")
	}
	model := m.models[m.calls]
	m.calls++
	return model, onFrame(model)
}

func (m *mockLLM) Explain(ctx context.Context, prompt string, model, result json.RawMessage, onFrame func(json.RawMessage) error) (json.RawMessage, error) {
	response := json.RawMessage(`{"type":"explanation_response_dto","Review":"Test review","Hints":[]}`)
	return response, onFrame(response)
}

type mockChecker struct {
	results []json.RawMessage
	calls   int
}

func (m *mockChecker) Check(ctx context.Context, model json.RawMessage) (json.RawMessage, error) {
	if m.calls >= len(m.results) {
		return nil, errors.New("unexpected checker call")
	}
	result := m.results[m.calls]
	m.calls++
	return result, nil
}

type mockRefiner struct {
	refinedText   string
	correctedText string
	refineCalls   int
	correctCalls  int
	correctionErr error
	previousText  string
	userPrompt    string
}

func (m *mockRefiner) Refine(ctx context.Context, previous, prompt string) (string, error) {
	m.refineCalls++
	m.previousText = previous
	m.userPrompt = prompt
	return m.refinedText, nil
}

func (m *mockRefiner) Correct(ctx context.Context, text string, model, verification json.RawMessage) (string, error) {
	m.correctCalls++
	return m.correctedText, m.correctionErr
}

func ignoreFrame(value interface{}) error {
	return nil
}

func TestAnalyzeWithoutViolation(t *testing.T) {
	llm := &mockLLM{models: []json.RawMessage{testModel}}
	checker := &mockChecker{results: []json.RawMessage{testHolds}}
	refiner := &mockRefiner{}
	analyzer := NewAnalyzer(llm, checker)
	result, err := analyzer.AnalyzeWithRefinement(context.Background(), "Original text", "", refiner, ignoreFrame)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Verified {
		t.Fatal("model must be verified")
	}
	if result.Corrected != nil {
		t.Fatal("unexpected corrected model")
	}
	if refiner.correctCalls != 0 || checker.calls != 1 {
		t.Fatal("unexpected correction or verification")
	}
}

func TestAnalyzeWithCorrection(t *testing.T) {
	llm := &mockLLM{models: []json.RawMessage{testModel, testModel}}
	checker := &mockChecker{results: []json.RawMessage{testViolated, testHolds}}
	refiner := &mockRefiner{correctedText: "Corrected text"}
	analyzer := NewAnalyzer(llm, checker)
	result, err := analyzer.AnalyzeWithRefinement(context.Background(), "Original text", "", refiner, ignoreFrame)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Verified || result.Corrected == nil {
		t.Fatal("correction failed")
	}
	if result.Corrected.Text != "Corrected text" {
		t.Fatal("incorrect corrected text")
	}
	if !result.Original.HasViolation || result.Corrected.HasViolation {
		t.Fatal("incorrect verification results")
	}
	if checker.calls != 2 || refiner.correctCalls != 1 || llm.calls != 2 {
		t.Fatal("incorrect number of calls")
	}
	if llm.prompts[1] != "Corrected text" {
		t.Fatal("corrected text was not formalized")
	}
}

func TestAnalyzeWithPreviousText(t *testing.T) {
	llm := &mockLLM{models: []json.RawMessage{testModel}}
	checker := &mockChecker{results: []json.RawMessage{testHolds}}
	refiner := &mockRefiner{refinedText: "Updated process"}
	analyzer := NewAnalyzer(llm, checker)
	result, err := analyzer.AnalyzeWithRefinement(context.Background(), "Add cancellation", "Previous process", refiner, ignoreFrame)
	if err != nil {
		t.Fatal(err)
	}
	if refiner.refineCalls != 1 {
		t.Fatal("refinement was not called")
	}
	if refiner.previousText != "Previous process" || refiner.userPrompt != "Add cancellation" {
		t.Fatal("incorrect refinement context")
	}
	if result.Original.Text != "Updated process" || llm.prompts[0] != "Updated process" {
		t.Fatal("previous context was not applied")
	}
}

func TestCorrectionStillViolated(t *testing.T) {
	llm := &mockLLM{models: []json.RawMessage{testModel, testModel}}
	checker := &mockChecker{results: []json.RawMessage{testViolated, testViolated}}
	refiner := &mockRefiner{correctedText: "Corrected text"}
	analyzer := NewAnalyzer(llm, checker)
	result, err := analyzer.AnalyzeWithRefinement(context.Background(), "Original text", "", refiner, ignoreFrame)
	if err != nil {
		t.Fatal(err)
	}
	if result.Verified {
		t.Fatal("violated model cannot be verified")
	}
	if result.Corrected == nil || !result.Corrected.HasViolation {
		t.Fatal("violation was lost")
	}
	if refiner.correctCalls != 1 || checker.calls != 2 {
		t.Fatal("correction limit was exceeded")
	}
}

func TestCorrectionRemovedProperty(t *testing.T) {
	emptyModel := json.RawMessage(`{"Properties":[]}`)
	llm := &mockLLM{models: []json.RawMessage{testModel, emptyModel}}
	checker := &mockChecker{results: []json.RawMessage{testViolated}}
	refiner := &mockRefiner{correctedText: "Corrected text"}
	analyzer := NewAnalyzer(llm, checker)
	_, err := analyzer.AnalyzeWithRefinement(context.Background(), "Original text", "", refiner, ignoreFrame)
	checkErrorStage(t, err, "property_validation")
	if checker.calls != 1 {
		t.Fatal("invalid correction was checked")
	}
}

func TestCorrectionError(t *testing.T) {
	llm := &mockLLM{models: []json.RawMessage{testModel}}
	checker := &mockChecker{results: []json.RawMessage{testViolated}}
	refiner := &mockRefiner{correctionErr: errors.New("LLM unavailable")}
	analyzer := NewAnalyzer(llm, checker)
	_, err := analyzer.AnalyzeWithRefinement(context.Background(), "Original text", "", refiner, ignoreFrame)
	checkErrorStage(t, err, "correction")
	if checker.calls != 1 {
		t.Fatal("unexpected repeated verification")
	}
}

func TestRecheckIncomplete(t *testing.T) {
	incomplete := json.RawMessage(`{"status":"CHECK_INCOMPLETE","results":[]}`)
	llm := &mockLLM{models: []json.RawMessage{testModel, testModel}}
	checker := &mockChecker{results: []json.RawMessage{testViolated, incomplete}}
	refiner := &mockRefiner{correctedText: "Corrected text"}
	analyzer := NewAnalyzer(llm, checker)
	result, err := analyzer.AnalyzeWithRefinement(context.Background(), "Original text", "", refiner, ignoreFrame)
	checkErrorStage(t, err, "model_checker")
	if result == nil || result.Verified {
		t.Fatal("incomplete model cannot be verified")
	}
}

func TestEmptyCorrection(t *testing.T) {
	llm := &mockLLM{models: []json.RawMessage{testModel}}
	checker := &mockChecker{results: []json.RawMessage{testViolated}}
	refiner := &mockRefiner{correctedText: " "}
	analyzer := NewAnalyzer(llm, checker)
	_, err := analyzer.AnalyzeWithRefinement(context.Background(), "Original text", "", refiner, ignoreFrame)
	checkErrorStage(t, err, "correction")
}

func TestEmptyVerificationResults(t *testing.T) {
	raw := json.RawMessage(`{"status":"CHECK_COMPLETED","results":[]}`)
	_, err := checkVerification(raw)
	if err == nil {
		t.Fatal("empty verification results were accepted")
	}
}

func checkErrorStage(t *testing.T, err error, stage string) {
	t.Helper()
	var analysisErr *AnalysisError
	if !errors.As(err, &analysisErr) {
		t.Fatalf("expected analysis error, got %v", err)
	}
	if analysisErr.Stage != stage {
		t.Fatalf("expected stage %s, got %s", stage, analysisErr.Stage)
	}
}
