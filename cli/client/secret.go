package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type secretInfo struct {
	Name string `json:"name"`
}

type secret struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type secretResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    []secretInfo `json:"data"`
}

func (c *Client) ListSecret() ([]secretInfo, error) {
	endpoint := c.server + "/admin/secrets"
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
	var result secretResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("failed to list secrets (%s): %s", resp.Status, result.Message)
	}
	return result.Data, nil
}

func (c *Client) SetSecret(values map[string]string) error {
	list := make([]secret, 0, len(values))
	for name, value := range values {
		list = append(list, secret{Name: name, Value: value})
	}
	body, err := json.Marshal(list)
	if err != nil {
		return fmt.Errorf("failed to encode request: %w", err)
	}
	endpoint := c.server + "/admin/secrets"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	c.setAuth(req)
	req.Header.Set("Content-Type", "application/json")
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("failed to set secret: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("failed to set secret (%s): %s", resp.Status, result.Message)
	}
	return nil
}

func (c *Client) DeleteSecret(name string) error {
	endpoint := c.server + "/admin/secrets/" + name
	req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	c.setAuth(req)
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("failed to delete secret: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("failed to delete secret (%s): %s", resp.Status, result.Message)
	}
	return nil
}
