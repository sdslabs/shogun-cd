package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type webhookData struct {
	Webhook webhookInfo `json:"webhook"`
	Secret  string      `json:"secret"`
}

type webhookInfo struct {
	Slug string `json:"slug"`
}

type webhookListResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    []webhookListInfo `json:"data"`
}

type webhookListInfo struct {
	Slug      string    `json:"slug"`
	Pipeline  string    `json:"pipeline_name"`
	Alias     string    `json:"alias"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	IsActive  bool      `json:"is_active"`
}

type webhookResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    webhookData `json:"data"`
}

func (c *Client) TriggerWebhook(slug string, body []byte, secret string) error {
	endpoint := c.server + "/hook/" + slug
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(HMACHeader, Sign(body, secret))

	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("webhook trigger failed: %w", err)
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
	endpoint := c.server + "/admin/hook"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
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
	endpoint := c.server + "/admin/hook/" + slug
	req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("webhook deletion failed: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("webhook deletion failed (%s): %s", resp.Status, result.Message)
	}
	return nil

}

func (c *Client) DeactivateWebhook(slug string) error {
	endpoint := c.server + "/admin/hook/" + slug + "/pause"
	req, err := http.NewRequest(http.MethodPatch, endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("webhook deactivation failed: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("webhook deactivation failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}

func (c *Client) ActivateWebhook(slug string) error {
	endpoint := c.server + "/admin/hook/" + slug + "/resume"
	req, err := http.NewRequest(http.MethodPatch, endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("webhook activation failed: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("webhook activation failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}

func (c *Client) ListWebhooks(pipeline string) ([]webhookListInfo, error) {
	endpoint := c.server + "/hook"
	if pipeline != "" {
		endpoint = endpoint + "/" + pipeline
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
	var result webhookListResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("invalid response from server: %v", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("failed to list webhooks (%s): %s", resp.Status, result.Message)
	}
	return result.Data, nil

}
