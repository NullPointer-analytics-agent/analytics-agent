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
		correctedText,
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
		result.Verified = false
		return result, nil
	}
	verification, err := a.checker.Check(ctx, model)
	if err != nil {
		return result, &AnalysisError{
			Stage: "model_checker",
			Err:   err,
		}
	}
	hasViolation, err := checkVerification(verification)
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

func checkVerification(raw json.RawMessage) (bool, error) {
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
	hasViolation := false
	for _, property := range result.Results {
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
