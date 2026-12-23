package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type apiKeyResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    []apiKeyInfo `json:"data"`
}

type apiKeyInfo struct {
	Alias     string    `json:"alias"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

func (c *Client) DeleteAPIKey(alias string) error {
	url := c.server + "/admin/api-keys/" + alias
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("api key deletion failed: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("api key deletion failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}

func (c *Client) ListAPIKey() ([]apiKeyInfo, error) {
	url := c.server + "/admin/api-keys"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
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
	var result apiKeyResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response from server: %w", err)
	}
	if !result.Success {
		return nil, fmt.Errorf("failed to list api keys (%s): %s", resp.Status, result.Message)
	}
	return result.Data, nil

}
