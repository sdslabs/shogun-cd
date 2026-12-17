package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type loginData struct {
	Token string `json:"token"`
	Email string `json:"email"`
}

type loginResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    loginData `json:"data"`
}

func (c *Client) Login(email string, password string) (string, error) {
	url := c.server + "/auth/login"
	body, err := json.Marshal(struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{
		Email:    email,
		Password: password,
	})
	if err != nil {
		return "", fmt.Errorf("failed to encode login request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}
	var result loginResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("invalid response from server: %v", err)
	}
	if !result.Success {
		return "", fmt.Errorf("login failed (%s): %s", resp.Status, result.Message)
	}
	return result.Data.Token, nil

}

func (c *Client) APIKeyLogin(key string) (string, error) {
	url := c.server + "/auth/login/api-keys"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to reach server")
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}
	var result loginResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("invalid response from server: %v", err)
	}
	if !result.Success {
		return "", fmt.Errorf("login failed (%s): %s", resp.Status, result.Message)
	}
	return result.Data.Email, nil
}
