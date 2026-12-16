package client

import (
	"net/http"
)

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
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
