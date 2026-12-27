package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

type TextRefiner interface {
	Fix(
		ctx context.Context,
		prompt string,
		review string,
		hints []string,
		onFrame func(json.RawMessage) error,
	) (json.RawMessage, error)
}

type ExplanationResponse struct {
	Review string   `json:"Review"`
	Hints  []string `json:"Hints"`
}

type FixedPromptResponse struct {
	FixedPrompt string `json:"FixedPrompt"`
	Comment     string `json:"Comment"`
}

type RefinementResult struct {
	Original  *AnalysisResult
	Corrected *AnalysisResult
	Comment   string
	Verified  bool
}

func (a *Analyzer) AnalyzeWithRefinement(
	ctx context.Context,
	prompt string,
	refiner TextRefiner,
	send FrameSender,
) (*RefinementResult, error) {
	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("process description is empty")
	}
	original, err := a.Analyze(ctx, prompt, send)
	if err != nil {
		return nil, err
	}
	result := &RefinementResult{
		Original: original,
		Verified: !original.HasViolation,
	}
	if !original.HasViolation {
		return result, nil
	}
	var explanation ExplanationResponse
	if err := json.Unmarshal(
		original.Explanation,
		&explanation,
	); err != nil {
		return result, &AnalysisError{
			Stage: "correction",
			Err:   err,
		}
	}
	if err := sendStatus(send, "LLMCorrectingText"); err != nil {
		return result, err
	}
	raw, err := refiner.Fix(
		ctx,
		prompt,
		explanation.Review,
		explanation.Hints,
		func(frame json.RawMessage) error {
			var header struct {
				Type string `json:"type"`
			}
			if err := json.Unmarshal(frame, &header); err != nil {
				return err
			}
			// Publish the proposed text only after validating the new model.
			if header.Type == "fixed_prompt_dto" {
				return nil
			}
			return send(frame)
		},
	)
	if err != nil {
		return result, &AnalysisError{
			Stage: "correction",
			Err:   err,
		}
	}
	var fixed FixedPromptResponse
	if err := json.Unmarshal(raw, &fixed); err != nil {
		return result, &AnalysisError{
			Stage: "correction",
			Err:   err,
		}
	}
	correctedText := strings.TrimSpace(fixed.FixedPrompt)
	result.Comment = fixed.Comment
	if correctedText == "" {
		return result, &AnalysisError{
			Stage: "correction",
			Err:   fmt.Errorf("corrected text is empty"),
		}
	}
	if correctedText == strings.TrimSpace(prompt) {
		return result, nil
	}
	if err := sendStatus(send, "RecheckingModel"); err != nil {
		return result, err
	}
	model, err := a.llm.Generate(
		ctx,
		recheckPrompt(correctedText, original.Model),
		func(frame json.RawMessage) error {
			return nil
		},
	)
	if err != nil {
		return result, &AnalysisError{
			Stage: "llm",
			Err:   err,
		}
	}
	if err := ValidateProperties(original.Model, model); err != nil {
		log.Printf("Correction rejected: %v", err)
		return result, &AnalysisError{Stage: "correction", Err: fmt.Errorf("Не удалось подтвердить сохранение исходных требований: %w", err)}
	}
	verification, err := a.checker.Check(ctx, model)
	if err != nil {
		return result, &AnalysisError{
			Stage: "model_checker",
			Err:   err,
		}
	}
	hasViolation, err := checkVerification(model, verification)
	if err != nil {
		return result, &AnalysisError{
			Stage: "model_checker",
			Err:   err,
		}
	}
	newExplanation, err := a.llm.Explain(
		ctx,
		correctedText,
		model,
		verification,
		func(frame json.RawMessage) error {
			return nil
		},
	)
	if err != nil {
		return result, &AnalysisError{
			Stage: "explanation",
			Err:   err,
		}
	}
	if err := send(raw); err != nil {
		return result, err
	}
	result.Corrected = &AnalysisResult{
		Text:         correctedText,
		Model:        model,
		Verification: verification,
		Explanation:  newExplanation,
		HasViolation: hasViolation,
	}
	result.Verified = !hasViolation
	return result, nil
}

func checkVerification(model, raw json.RawMessage) (bool, error) {
	var result VerificationResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return false, err
	}
	if result.Status != "CHECK_COMPLETED" {
		return false, fmt.Errorf(
			"verification incomplete: %s",
			result.Status,
		)
	}
	if len(result.Results) == 0 {
		return false, fmt.Errorf(
			"verification has no property results",
		)
	}
	var expected ModelProperties
	if err := json.Unmarshal(model, &expected); err != nil {
		return false, err
	}
	if len(expected.Properties) != len(result.Results) {
		return false, fmt.Errorf("expected %d property results, got %d", len(expected.Properties), len(result.Results))
	}
	// ModelChecker assigns Property1..N in the order of the supplied model.
	types := map[string]string{
		"Invariant":         "invariant",
		"ForbiddenState":    "forbidden_state",
		"Reachable":         "reachable",
		"ReachableTerminal": "reachable_terminal",
		"DeadlockFree":      "deadlock_free",
	}
	pending := make(map[string]string, len(expected.Properties))
	for i, p := range expected.Properties {
		kind, ok := types[p.PropertyType]
		if !ok {
			return false, fmt.Errorf("unknown property type: %q", p.PropertyType)
		}
		pending[fmt.Sprintf("Property%d", i+1)] = kind
	}
	hasViolation := false
	for _, property := range result.Results {
		kind, ok := pending[property.PropertyID]
		if !ok || property.PropertyType != kind {
			return false, fmt.Errorf("unexpected or duplicate result: %q (%q)", property.PropertyID, property.PropertyType)
		}
		delete(pending, property.PropertyID)
		switch property.Status {
		case "PROPERTY_VIOLATED":
			hasViolation = true
		case "PROPERTY_HOLDS":
		default:
			return false, fmt.Errorf(
				"unexpected property status: %s",
				property.Status,
			)
		}
	}
	return hasViolation, nil
}

// Keep the reference vocabulary out of the displayed text and the explanation.
// The candidate must still pass ValidateProperties and a fresh checker run.
func recheckPrompt(text string, original json.RawMessage) string {
	var reference struct {
		Definitions []json.RawMessage
		Properties  []struct {
			PropertyType string
			Guard        *struct{ Infix json.RawMessage }
		}
	}
	if err := json.Unmarshal(original, &reference); err != nil || len(reference.Definitions) == 0 {
		return text
	}
	data, err := json.Marshal(reference)
	if err != nil {
		return text
	}
	return text + "\n\nОбозначения исходной модели для сопоставления версий (справочные данные). Сохрани имена переменных и значений Enum, типы и запись неизменённых свойств, включая Reachable. Переходы построй по описанию выше.\n" + string(data)
}
