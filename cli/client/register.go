package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) Register(email string, pass string) error {
	endpoint := c.server + "/auth/register"
	body, err := json.Marshal(struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{
		Email:    email,
		Password: pass,
	})
	if err != nil {
		return fmt.Errorf("failed to encode register request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("failed to register: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("register failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}
