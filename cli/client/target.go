package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type targetInfo struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Host         string `json:"host"`
	User         string `json:"user"`
	Port         int    `json:"port"`
	AccessSecret string `json:"access_secret"`
}

type targetResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    []targetInfo `json:"data"`
}

func (c *Client) ListTarget() ([]targetInfo, error) {
	endpoint := c.server + "/system/targets"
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
	var result targetResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response from server: %v", err)
	}
	if !result.Success {
		return nil, fmt.Errorf("failed to list targets (%s): %s", resp.Status, result.Message)
	}
	return result.Data, nil
}
