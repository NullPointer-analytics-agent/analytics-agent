package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type TextRefiner interface {
	Refine(ctx context.Context, previous, prompt string) (string, error)
	Correct(ctx context.Context, text string, model, verification json.RawMessage) (string, error)
}

type RefinementResult struct {
	Original  *AnalysisResult
	Corrected *AnalysisResult
	Verified  bool
}

func (a *Analyzer) AnalyzeWithRefinement(
	ctx context.Context,
	prompt string,
	previous string,
	refiner TextRefiner,
	send FrameSender,
) (*RefinementResult, error) {
	text := prompt
	if strings.TrimSpace(previous) != "" {
		if err := sendStatus(send, "LLMRefiningText"); err != nil {
			return nil, err
		}
		refined, err := refiner.Refine(ctx, previous, prompt)
		if err != nil {
			return nil, &AnalysisError{Stage: "refinement", Err: err}
		}
		text = refined
	}
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("process description is empty")
	}
	original, err := a.Analyze(ctx, text, send)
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
	if err := sendStatus(send, "LLMCorrectingText"); err != nil {
		return nil, err
	}
	correctedText, err := refiner.Correct(ctx, text, original.Model, original.Verification)
	if err != nil {
		return result, &AnalysisError{Stage: "correction", Err: err}
	}
	if strings.TrimSpace(correctedText) == "" {
		return result, &AnalysisError{
			Stage: "correction",
			Err:   fmt.Errorf("corrected text is empty"),
		}
	}
	if err := sendStatus(send, "RecheckingModel"); err != nil {
		return result, err
	}
	model, err := a.llm.Generate(ctx, correctedText, func(frame json.RawMessage) error {
		return nil
	})
	if err != nil {
		return result, &AnalysisError{Stage: "llm", Err: err}
	}
	if err := ValidateProperties(original.Model, model); err != nil {
		return result, &AnalysisError{Stage: "property_validation", Err: err}
	}
	verification, err := a.checker.Check(ctx, model)
	if err != nil {
		return result, &AnalysisError{Stage: "model_checker", Err: err}
	}
	hasViolation, err := checkVerification(verification)
	if err != nil {
		return result, &AnalysisError{Stage: "model_checker", Err: err}
	}
	explanation, err := a.llm.Explain(ctx, correctedText, model, verification, func(frame json.RawMessage) error {
		return nil
	})
	if err != nil {
		return result, &AnalysisError{Stage: "explanation", Err: err}
	}
	result.Corrected = &AnalysisResult{
		Text:         correctedText,
		Model:        model,
		Verification: verification,
		Explanation:  explanation,
		HasViolation: hasViolation,
	}
	result.Verified = !hasViolation
	return result, nil
}

func checkVerification(raw json.RawMessage) (bool, error) {
	var result VerificationResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return false, err
	}
	if result.Status != "CHECK_COMPLETED" {
		return false, fmt.Errorf("verification incomplete: %s", result.Status)
	}
	if len(result.Results) == 0 {
		return false, fmt.Errorf("verification has no property results")
	}
	hasViolation := false
	for _, property := range result.Results {
		switch property.Status {
		case "PROPERTY_VIOLATED":
			hasViolation = true
		case "PROPERTY_HOLDS":
		default:
			return false, fmt.Errorf("unexpected property status: %s", property.Status)
		}
	}
	return hasViolation, nil
}
