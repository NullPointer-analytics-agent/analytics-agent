package service

import (
	"context"
	"encoding/json"
)

type FrameSender func(interface{}) error
type LLM interface {
	Generate(
		ctx context.Context,
		prompt string,
		onFrame func(json.RawMessage) error,
	) (json.RawMessage, error)
	Explain(
		ctx context.Context,
		prompt string,
		model json.RawMessage,
		result json.RawMessage,
		onFrame func(json.RawMessage) error,
	) (json.RawMessage, error)
}

type ModelChecker interface {
	Check(
		ctx context.Context,
		model json.RawMessage,
	) (json.RawMessage, error)
}

type PropertyResult struct {
	PropertyID   string `json:"property_id"`
	PropertyType string `json:"property_type"`
	Status       string `json:"status"`
}

type VerificationResult struct {
	Status  string           `json:"status"`
	Results []PropertyResult `json:"results"`
}

type AnalysisResult struct {
	Text         string
	Model        json.RawMessage
	Verification json.RawMessage
	Explanation  json.RawMessage
	HasViolation bool
}

type AnalysisError struct {
	Stage string
	Err   error
}

func (e *AnalysisError) Error() string {
	return e.Err.Error()
}

func (e *AnalysisError) Unwrap() error {
	return e.Err
}

type Analyzer struct {
	llm     LLM
	checker ModelChecker
}

func NewAnalyzer(llm LLM, checker ModelChecker) *Analyzer {
	return &Analyzer{
		llm:     llm,
		checker: checker,
	}
}

func (a *Analyzer) Analyze(
	ctx context.Context,
	prompt string,
	send FrameSender,
) (*AnalysisResult, error) {
	result := &AnalysisResult{
		Text: prompt,
	}
	model, err := a.llm.Generate(
		ctx,
		prompt,
		func(frame json.RawMessage) error {
			return send(frame)
		},
	)
	if err != nil {
		return nil, &AnalysisError{
			Stage: "llm",
			Err:   err,
		}
	}
	result.Model = model
	if err := sendStatus(send, "ModelCheckerWorking"); err != nil {
		return nil, err
	}
	verification, err := a.checker.Check(ctx, model)
	if err != nil {
		return nil, &AnalysisError{
			Stage: "model_checker",
			Err:   err,
		}
	}
	hasViolation, err := checkVerification(model, verification)
	if err != nil {
		return nil, &AnalysisError{
			Stage: "model_checker",
			Err:   err,
		}
	}
	result.Verification = verification
	if err := send(map[string]interface{}{
		"type":   "model_checker_result",
		"result": verification,
	}); err != nil {
		return nil, err
	}
	result.HasViolation = hasViolation
	if err := sendStatus(send, "LLMWritingExplanation"); err != nil {
		return nil, err
	}
	explanation, err := a.llm.Explain(
		ctx,
		prompt,
		model,
		verification,
		func(frame json.RawMessage) error {
			return send(frame)
		},
	)
	if err != nil {
		return nil, &AnalysisError{
			Stage: "explanation",
			Err:   err,
		}
	}
	result.Explanation = explanation
	return result, nil
}

func sendStatus(send FrameSender, status string) error {
	return send(map[string]string{
		"type":   "orchestrator_status",
		"status": status,
	})
}
