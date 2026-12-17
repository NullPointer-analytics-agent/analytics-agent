package client

import (
	"context"
	"encoding/json"
)

type FixRequest struct {
	UserPrompt string   `json:"UserPrompt"`
	Review     string   `json:"Review"`
	Hints      []string `json:"Hints"`
}

type FixResponse struct {
	Type        string `json:"type"`
	FixedPrompt string `json:"FixedPrompt"`
	Comment     string `json:"Comment"`
}

func (c *LLMClient) Fix(
	ctx context.Context,
	prompt string,
	review string,
	hints []string,
	onFrame func(json.RawMessage) error,
) (json.RawMessage, error) {
	if hints == nil {
		hints = []string{}
	}
	request := FixRequest{
		UserPrompt: prompt,
		Review:     review,
		Hints:      hints,
	}
	return c.stream(
		ctx,
		"/api/chat/fix",
		request,
		"fixed_prompt_dto",
		onFrame,
	)
}
