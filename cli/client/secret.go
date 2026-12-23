package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

func (c *Client) ListSecret(name string) ([]secretInfo, error) {
	route := c.server + "/admin/secrets"
	if name != "" {
		route = route + "?Name=" + url.QueryEscape(name)
	}
	req, err := http.NewRequest(http.MethodGet, route, nil)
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

func (c *Client) SetSecret(name, value string) error {
	s := secret{
		Name:  name,
		Value: value,
	}
	secret := []secret{s}
	body, err := json.Marshal(secret)
	if err != nil {
		return fmt.Errorf("failed to encode request: %w", err)
	}
	url := c.server + "/admin/secrets"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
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
	url := c.server + "/admin/secrets/" + name
	req, err := http.NewRequest(http.MethodDelete, url, nil)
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
