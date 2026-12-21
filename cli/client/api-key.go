package client

import (
	"fmt"
	"net/http"
)

func (c *Client) DeleteAPIKey(alias string) error {
	url := c.server + "/admin/api-keys/" + alias
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	c.setAuth(req)
	resp, result, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("api key deletion failed: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("api key deletion failed (%s): %s", resp.Status, result.Message)
	}
	return nil
}
