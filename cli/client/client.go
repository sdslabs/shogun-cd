package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type Client struct {
	server     string
	credential string
	http       *http.Client
}

func NewClient(server string, credential string, httpClient *http.Client) *Client {
	return &Client{
		server:     server,
		credential: credential,
		http:       httpClient,
	}
}

func (c *Client) setAuth(req *http.Request) {
	if c.credential != "" {
		req.Header.Set("Authorization", "Bearer "+c.credential)
	}
}

func (c *Client) doRequest(req *http.Request) (*http.Response, Response, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, Response{}, fmt.Errorf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, Response{}, fmt.Errorf("failed to read response: %v", err)
	}
	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, Response{}, fmt.Errorf("invalid response from server: %w", err)
	}
	return resp, result, nil

}
