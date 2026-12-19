package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type webhookData struct {
	Webhook webhookInfo `json:"webhook"`
	Secret  string      `json:"secret"`
}

type webhookInfo struct {
	Slug string `json:"slug"`
}

type webhookResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    webhookData `json:"data"`
}

func (c *Client) TriggerWebhook(slug string, body []byte, secret string) error {
	url := c.server + "/hook/" + slug
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(HMACHeader, Sign(body, secret))

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}

	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return fmt.Errorf("webhook trigger failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}

func (c *Client) CreateWebhook(pipeline string, alias string) (string, string, error) {
	body, err := json.Marshal(struct {
		Pipeline string `json:"pipeline"`
		Alias    string `json:"alias"`
	}{
		Pipeline: pipeline,
		Alias:    alias,
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to encode request: %w", err)
	}
	url := c.server + "/admin/hook"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("failed to read response: %v", err)
	}
	var result webhookResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", "", fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return "", "", fmt.Errorf("webhook creation failed (%s): %s", resp.Status, result.Message)
	}
	return result.Data.Webhook.Slug, result.Data.Secret, nil

}

func (c *Client) DeleteWebhook(slug string) error {
	url := c.server + "/admin/hook/" + slug
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}
	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("invalid response from server: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("webhook deletion failed (%s): %s", resp.Status, result.Message)
	}
	return nil

}

func (c *Client) DeactivateWebhook(slug string) error {
	url := c.server + "/admin/hook/" + slug + "/pause"
	req, err := http.NewRequest(http.MethodPatch, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}
	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("invalid response from server: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("webhook deactivation failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}

func (c *Client) ActivateWebhook(slug string) error {
	url := c.server + "/admin/hook/" + slug + "/resume"
	req, err := http.NewRequest(http.MethodPatch, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}
	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("invalid response from server: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("webhook activation failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}
