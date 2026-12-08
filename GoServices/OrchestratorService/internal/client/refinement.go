package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type RefineRequest struct {
	PreviousText string
	UserPrompt   string
}

type CorrectRequest struct {
	UserPrompt         string
	BehaviourModel     json.RawMessage
	ModelCheckerResult string
}

type TextResponse struct {
	Text string
}

func (c *LLMClient) Refine(ctx context.Context, previous, prompt string) (string, error) {
	request := RefineRequest{
		PreviousText: previous,
		UserPrompt:   prompt,
	}
	return c.requestText(ctx, "/api/chat/refine", request)
}

func (c *LLMClient) Correct(ctx context.Context, text string, model, verification json.RawMessage) (string, error) {
	request := CorrectRequest{
		UserPrompt:         text,
		BehaviourModel:     model,
		ModelCheckerResult: string(verification),
	}
	return c.requestText(ctx, "/api/chat/correct", request)
}

func (c *LLMClient) requestText(ctx context.Context, path string, data interface{}) (string, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.URL, "/")+path, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM returned status %d", response.StatusCode)
	}
	var result TextResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return "", err
	}
	result.Text = strings.TrimSpace(result.Text)
	if result.Text == "" {
		return "", fmt.Errorf("LLM returned empty text")
	}
	return result.Text, nil
}
