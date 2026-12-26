package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type apiKeyInfo struct {
	Alias     string    `json:"alias"`
	Owner     string    `json:"owner"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type createAPIKeyInfo struct {
	APIKey string `json:"api_key"`
	Alias  string `json:"alias"`
}

type apiKeyResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    []apiKeyInfo `json:"data"`
}

type createAPIKeyResponse struct {
	Success bool             `json:"success"`
	Message string           `json:"message"`
	Data    createAPIKeyInfo `json:"data"`
}

func (c *Client) CreateAPIKey(alias string, owner string) (string, error) {
	endpoint := c.server + "/api-keys"
	body, err := json.Marshal(struct {
		Alias string `json:"alias"`
		Owner string `json:"owner"`
	}{
		Alias: alias,
		Owner: owner,
	})
	if err != nil {
		return "", fmt.Errorf("failed to encode request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}
	var result createAPIKeyResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("invalid response from server: %w", err)
	}
	if !result.Success {
		return "", fmt.Errorf("api key creation failed (%s): %s", resp.Status, result.Message)
	}
	return result.Data.APIKey, nil
}

func (c *Client) DeleteAPIKey(alias string, owner string) error {
	endpoint := c.server + "/api-keys/" + url.PathEscape(alias) + "?owner=" + url.QueryEscape(owner)
	req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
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

func (c *Client) ListAPIKey(owner string) ([]apiKeyInfo, error) {
	endpoint := c.server + "/api-keys"
	if owner != "" {
		endpoint += "?owner=" + url.QueryEscape(owner)
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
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
