package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ModelCheckerClient struct {
	URL  string
	HTTP *http.Client
}

func NewModelCheckerClient(url string) *ModelCheckerClient {
	return &ModelCheckerClient{
		URL: url,
		HTTP: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (c *ModelCheckerClient) Check(ctx context.Context, model json.RawMessage) (json.RawMessage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/check", bytes.NewReader(model))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("model checker error: %s", body)
	}
	if !json.Valid(body) {
		return nil, fmt.Errorf("invalid model checker response")
	}
	return json.RawMessage(body), nil
}
