package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type LLMClient struct {
	URL  string
	HTTP *http.Client
}

type LLMFrame struct {
	Type        string `json:"type"`
	MessageType string `json:"MessageType"`
	Message     string `json:"Message"`
}

type ExplanationRequest struct {
	UserPrompt         string          `json:"UserPrompt"`
	BehaviourModel     json.RawMessage `json:"BehaviourModel"`
	ModelCheckerResult string          `json:"ModelCheckerResult"`
}

func NewLLMClient(url string) *LLMClient {
	return &LLMClient{
		URL: url,
		HTTP: &http.Client{
			Timeout: 6 * time.Minute,
		},
	}
}

func (c *LLMClient) Generate(ctx context.Context, prompt string, onFrame func(json.RawMessage) error) (json.RawMessage, error) {
	request := map[string]string{
		"Prompt": prompt,
	}
	return c.stream(ctx, "/api/chat/generate", request, "parsed_behaviour_model_dto", onFrame)
}

func (c *LLMClient) Explain(ctx context.Context, prompt string, model json.RawMessage, result json.RawMessage, onFrame func(json.RawMessage) error) (json.RawMessage, error) {
	request := ExplanationRequest{
		UserPrompt:         prompt,
		BehaviourModel:     model,
		ModelCheckerResult: string(result),
	}
	return c.stream(ctx, "/api/chat/explain", request, "explanation_response_dto", onFrame)
}

func (c *LLMClient) stream(ctx context.Context, path string, request interface{}, finalType string, onFrame func(json.RawMessage) error) (json.RawMessage, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		return nil, fmt.Errorf("LLM HTTP error %d: %s", resp.StatusCode, string(errorBody))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 65536), 10*1024*1024)
	for scanner.Scan() {
		raw := json.RawMessage(bytes.Clone(scanner.Bytes()))
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		var frame LLMFrame
		if err := json.Unmarshal(raw, &frame); err != nil {
			return nil, err
		}
		if frame.Type == "message_dto" {
			switch frame.MessageType {
			case "LlmConnectionError", "BehaviourModelInvalid", "UserPromptInvalid", "UnknownException":
				return nil, fmt.Errorf("%s: %s", frame.MessageType, frame.Message)
			}
		}
		if err := onFrame(raw); err != nil {
			return nil, err
		}
		if frame.Type == finalType {
			return raw, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("LLM did not return %s", finalType)
}
