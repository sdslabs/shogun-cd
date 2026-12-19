package client

import (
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
