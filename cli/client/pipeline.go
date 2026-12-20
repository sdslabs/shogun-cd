package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type pipelineTrigger struct {
	Type  string   `json:"type"`
	Paths []string `json:"paths,omitempty"`
}

type pipelineStepSummary struct {
	Index       int            `json:"index"`
	Type        string         `json:"type"`
	TriggerWhen []string       `json:"trigger_when,omitempty"`
	Target      string         `json:"target,omitempty"`
	Config      map[string]any `json:"config"`
}

type pipelineRunSummary struct {
	ID          uint       `json:"id"`
	TriggerKind string     `json:"trigger_kind"`
	Status      string     `json:"status"`
	Success     *bool      `json:"success"`
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
}

type pipelineData struct {
	Name     string                `json:"name"`
	Enabled  bool                  `json:"enabled"`
	Triggers []pipelineTrigger     `json:"triggers"`
	Steps    []pipelineStepSummary `json:"steps"`
	LastRun  *pipelineRunSummary   `json:"last_run"`
}

type pipelineResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    []pipelineData `json:"data"`
}

func (c *Client) ListAllPipelines() ([]pipelineData, error) {
	url := c.server + "/system/pipelines"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach server: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}
	var result pipelineResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("failed to list pipelines (%s): %s", resp.Status, result.Message)
	}
	return result.Data, nil
}
