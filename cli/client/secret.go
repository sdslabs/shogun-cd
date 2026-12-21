package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type secretInfo struct {
	Name string `json:"name"`
}
type secretResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    []secretInfo `json:"data"`
}

func (c *Client) ListSecret() ([]secretInfo, error) {
	url := c.server + "/admin/secrets"
	req, err := http.NewRequest(http.MethodGet, url, nil)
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
	var result secretResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("failed to list secrets (%s): %s", resp.Status, result.Message)
	}
	return result.Data, nil
}
