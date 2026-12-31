package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type pipelineRunSummary struct {
	ID          uint       `json:"id"`
	TriggerKind string     `json:"trigger_kind"`
	Status      string     `json:"status"`
	Success     *bool      `json:"success"`
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
}
type pipelineRun struct {
	pipelineRunSummary
	Pipeline string              `json:"pipeline"`
	Steps    []pipelineStepsInfo `json:"steps"`
}

type pipelineData struct {
	Name    string              `json:"name"`
	Enabled bool                `json:"enabled"`
	LastRun *pipelineRunSummary `json:"last_run"`
}

type pipelineRunInfo struct {
	ID uint `json:"run_id"`
}

type pipelineStepsInfo struct {
	StepIndex  int        `json:"step_index"`
	StepType   string     `json:"step_type"`
	Status     string     `json:"status"`
	Logs       string     `json:"logs"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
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

type pipelineRunListResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Data    []pipelineRun `json:"data"`
}

func (c *Client) ListAllPipelines() ([]pipelineData, error) {
	endpoint := c.server + "/system/pipelines"
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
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
	endpoint := c.server + "/admin/pipeline/" + pipeline + "/run"
	body, err := json.Marshal(struct {
		Values map[string]string `json:"values"`
	}{
		Values: values,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to encode request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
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

func (c *Client) ListPipelineRun(pipeline string, runID uint) ([]pipelineRun, error) {
	endpoint := c.server + "/pipelines/" + pipeline + "/runs"
	if runID != 0 {
		endpoint = endpoint + "/" + fmt.Sprint(runID)
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	c.setAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}
	var result pipelineRunListResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("failed to list pipeline run (%s): %s", resp.Status, result.Message)
	}
	return result.Data, nil
}
