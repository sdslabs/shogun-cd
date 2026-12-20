package client

import (
	"bytes"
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

type pipelineRunResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    pipelineRunInfo `json:"data"`
}

type pipelineRunInfo struct {
	ID uint `json:"run_id"`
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

func (c *Client) RunPipeline(pipeline string, values map[string]string) (uint, error) {
	url := c.server + "/admin/pipeline/" + pipeline + "/run"
	body, err := json.Marshal(struct {
		Values map[string]string `json:"values"`
	}{
		Values: values,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to encode request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %v", err)
	}
	var result pipelineRunResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return 0, fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return 0, fmt.Errorf("failed to start pipeline run (%s): %s", resp.Status, result.Message)
	}
	return result.Data.ID, nil
}
