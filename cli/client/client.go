package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type loginData struct {
	Token string `json:"token"`
}

type loginResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    loginData `json:"data"`
}

type Client struct {
	server string
	http   *http.Client
}

func NewClient(server string, httpClient *http.Client) *Client {
	return &Client{
		server: server,
		http:   httpClient,
	}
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
