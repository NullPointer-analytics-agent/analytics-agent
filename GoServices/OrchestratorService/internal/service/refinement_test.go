package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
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

func (m *mockLLM) Generate(
	ctx context.Context,
	prompt string,
	onFrame func(json.RawMessage) error,
) (json.RawMessage, error) {
	m.prompts = append(m.prompts, prompt)

	if m.calls >= len(m.models) {
		return nil, errors.New("unexpected generation call")
	}

	model := m.models[m.calls]
	m.calls++

	return model, onFrame(model)
}

func (m *mockLLM) Explain(
	ctx context.Context,
	prompt string,
	model, result json.RawMessage,
	onFrame func(json.RawMessage) error,
) (json.RawMessage, error) {
	response := json.RawMessage(
		`{"type":"explanation_response_dto","Review":"Test review","Hints":["Add transition"]}`,
	)

	return response, onFrame(response)
}

type mockChecker struct {
	results []json.RawMessage
	calls   int
}

func (m *mockChecker) Check(
	ctx context.Context,
	model json.RawMessage,
) (json.RawMessage, error) {
	if m.calls >= len(m.results) {
		return nil, errors.New("unexpected checker call")
	}

	result := m.results[m.calls]
	m.calls++

	return result, nil
}

type mockRefiner struct {
	correctedText string
	comment       string
	correctCalls  int
	correctionErr error
	userPrompt    string
	review        string
	hints         []string
}

func (m *mockRefiner) Fix(
	ctx context.Context,
	prompt string,
	review string,
	hints []string,
	onFrame func(json.RawMessage) error,
) (json.RawMessage, error) {
	m.correctCalls++
	m.userPrompt = prompt
	m.review = review
	m.hints = hints

	if m.correctionErr != nil {
		return nil, m.correctionErr
	}

	response, err := json.Marshal(map[string]string{
		"type":        "fixed_prompt_dto",
		"FixedPrompt": m.correctedText,
		"Comment":     m.comment,
	})

	if err != nil {
		return nil, err
	}

	return response, onFrame(response)
}

func ignoreFrame(value interface{}) error {
	return nil
}

func TestAnalyzeWithoutViolation(t *testing.T) {
	llm := &mockLLM{
		models: []json.RawMessage{testModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testHolds},
	}

	refiner := &mockRefiner{}
	analyzer := NewAnalyzer(llm, checker)

	result, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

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
	llm := &mockLLM{
		models: []json.RawMessage{testModel, testModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testViolated, testHolds},
	}

	refiner := &mockRefiner{
		correctedText: "Corrected text",
		comment:       "Transition added",
	}

	analyzer := NewAnalyzer(llm, checker)

	result, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Verified || result.Corrected == nil {
		t.Fatal("correction failed")
	}

	if result.Corrected.Text != "Corrected text" {
		t.Fatal("incorrect corrected text")
	}

	if result.Comment != "Transition added" {
		t.Fatal("incorrect correction comment")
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

	if refiner.userPrompt != "Original text" {
		t.Fatal("incorrect original prompt")
	}

	if refiner.review != "Test review" {
		t.Fatal("incorrect review")
	}

	if len(refiner.hints) != 1 || refiner.hints[0] != "Add transition" {
		t.Fatal("incorrect hints")
	}
}

func TestCorrectionStillViolated(t *testing.T) {
	llm := &mockLLM{
		models: []json.RawMessage{testModel, testModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testViolated, testViolated},
	}

	refiner := &mockRefiner{
		correctedText: "Corrected text",
	}

	analyzer := NewAnalyzer(llm, checker)

	result, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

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

	llm := &mockLLM{
		models: []json.RawMessage{testModel, emptyModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testViolated},
	}

	refiner := &mockRefiner{
		correctedText: "Corrected text",
	}

	analyzer := NewAnalyzer(llm, checker)

	result, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

	checkErrorStage(t, err, "correction")

	if result == nil {
		t.Fatal("result is missing")
	}

	if result.Verified {
		t.Fatal("invalid correction cannot be verified")
	}

	if result.Corrected != nil {
		t.Fatal("invalid correction was accepted")
	}

	if result.Original == nil || !result.Original.HasViolation {
		t.Fatal("original violation was lost")
	}

	if checker.calls != 1 {
		t.Fatal("invalid correction was checked")
	}
}

func TestCorrectionError(t *testing.T) {
	llm := &mockLLM{
		models: []json.RawMessage{testModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testViolated},
	}

	refiner := &mockRefiner{
		correctionErr: errors.New("LLM unavailable"),
	}

	analyzer := NewAnalyzer(llm, checker)

	_, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

	checkErrorStage(t, err, "correction")

	if checker.calls != 1 {
		t.Fatal("unexpected repeated verification")
	}
}

func TestRecheckIncomplete(t *testing.T) {
	incomplete := json.RawMessage(
		`{"status":"CHECK_INCOMPLETE","results":[]}`,
	)

	llm := &mockLLM{
		models: []json.RawMessage{testModel, testModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testViolated, incomplete},
	}

	refiner := &mockRefiner{
		correctedText: "Corrected text",
	}

	analyzer := NewAnalyzer(llm, checker)

	result, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

	checkErrorStage(t, err, "model_checker")

	if result == nil || result.Verified {
		t.Fatal("incomplete model cannot be verified")
	}
}

func TestEmptyCorrection(t *testing.T) {
	llm := &mockLLM{
		models: []json.RawMessage{testModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testViolated},
	}

	refiner := &mockRefiner{
		correctedText: " ",
	}

	analyzer := NewAnalyzer(llm, checker)

	_, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

	checkErrorStage(t, err, "correction")
}

func TestEmptyVerificationResults(t *testing.T) {
	raw := json.RawMessage(
		`{"status":"CHECK_COMPLETED","results":[]}`,
	)

	_, err := checkVerification(testModel, raw)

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
		t.Fatalf(
			"expected stage %s, got %s",
			stage,
			analysisErr.Stage,
		)
	}
}

func TestUnchangedCorrection(t *testing.T) {
	llm := &mockLLM{
		models: []json.RawMessage{testModel},
	}

	checker := &mockChecker{
		results: []json.RawMessage{testViolated},
	}

	refiner := &mockRefiner{
		correctedText: "Original text",
		comment:       "Unable to suggest correction",
	}

	analyzer := NewAnalyzer(llm, checker)

	result, err := analyzer.AnalyzeWithRefinement(
		context.Background(),
		"Original text",
		refiner,
		ignoreFrame,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Verified || result.Corrected != nil {
		t.Fatal("unchanged text was accepted as correction")
	}

	if result.Comment != "Unable to suggest correction" {
		t.Fatal("correction comment was lost")
	}

	if llm.calls != 1 || checker.calls != 1 || refiner.correctCalls != 1 {
		t.Fatal("unexpected repeated analysis")
	}
}

func TestIncompletePropertySet(t *testing.T) {
	model := json.RawMessage(`{"Properties":[{"PropertyType":"Invariant"},{"PropertyType":"Invariant"}]}`)
	for _, raw := range []string{
		`{"status":"CHECK_COMPLETED","results":[{"property_id":"Property1","property_type":"invariant","status":"PROPERTY_HOLDS"}]}`,
		`{"status":"CHECK_COMPLETED","results":[{"property_id":"Property1","property_type":"invariant","status":"PROPERTY_HOLDS"},{"property_id":"Property1","property_type":"invariant","status":"PROPERTY_HOLDS"}]}`,
	} {
		if _, err := checkVerification(model, json.RawMessage(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestRecheckPromptKeepsVocabularyWithoutOldTransitions(t *testing.T) {
	raw := json.RawMessage(`{"Definitions":[{"VariableName":"MotionState"}],"Transitions":[{"Name":"OldTransition"}],"Properties":[{"PropertyType":"Invariant","Guard":{"Infix":["Moving"]}}]}`)
	prompt := recheckPrompt("new rules", raw)
	if !strings.HasPrefix(prompt, "new rules") || !strings.Contains(prompt, "MotionState") || !strings.Contains(prompt, "Moving") || strings.Contains(prompt, "OldTransition") {
		t.Fatal(prompt)
	}
}

func TestVerificationMatchesModel(t *testing.T) {
	for _, raw := range []string{
		`{"status":"CHECK_COMPLETED","results":[{"property_id":"Property2","property_type":"deadlock_free","status":"PROPERTY_HOLDS"}]}`,
		`{"status":"CHECK_COMPLETED","results":[{"property_id":"Property1","property_type":"invariant","status":"PROPERTY_HOLDS"}]}`,
		`{"status":"CHECK_COMPLETED","results":[{"property_id":"Property1","status":"PROPERTY_HOLDS"}]}`,
	} {
		if _, err := checkVerification(testModel, json.RawMessage(raw)); err == nil {
			t.Fatal(raw)
		}
	}
	if _, err := checkVerification(json.RawMessage(`{}`), testHolds); err == nil {
		t.Fatal("accepted results for missing properties")
	}
	model := json.RawMessage(`{"Properties":[{"PropertyType":"ForbiddenState"},{"PropertyType":"Reachable"}]}`)
	raw := json.RawMessage(`{"status":"CHECK_COMPLETED","results":[{"property_id":"Property2","property_type":"reachable","status":"PROPERTY_HOLDS"},{"property_id":"Property1","property_type":"forbidden_state","status":"PROPERTY_VIOLATED"}]}`)
	if violated, err := checkVerification(model, raw); err != nil || !violated {
		t.Fatal(violated, err)
	}
}
