package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"www.github.com/prashantSj789/the_system/internal/events"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) GenerateQuests(ctx context.Context, req events.QuestGenerationRequest) (events.QuestGenerationResult, error) {
	var resp events.QuestGenerationResult
	if err := c.post(ctx, "/generate-quests", req, &resp); err != nil {
		return events.QuestGenerationResult{}, err
	}
	return resp, nil
}

func (c *Client) EvaluateTask(ctx context.Context, req events.TaskEvaluationRequest) (events.TaskEvaluationResult, error) {
	var resp events.TaskEvaluationResult
	if err := c.post(ctx, "/evaluate-task", req, &resp); err != nil {
		return events.TaskEvaluationResult{}, err
	}
	return resp, nil
}

func (c *Client) post(ctx context.Context, path string, reqBody any, respBody any) error {
	data, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ai service error: status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(respBody)
}
