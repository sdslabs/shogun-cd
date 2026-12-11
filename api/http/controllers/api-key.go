package controllers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kunalvirwal/shogun-cd/api/dto"
	"github.com/kunalvirwal/shogun-cd/api/http/apiutils"
	"github.com/kunalvirwal/shogun-cd/internal/apikeys"
)

func (h *Handler) CreateAPIKey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var req dto.KeyInput

	if err := c.ShouldBindJSON(&req); err != nil {
		h.response.BadRequest(c, "Bad Input", err)
		return
	}

	createdBy := apiutils.GetUserEmail(c)
	key, err := h.apiKey.Create(ctx, &apikeys.CreateParams{
		Alias:     req.Alias,
		CreatedBy: createdBy,
	})
	if err != nil {
		switch {
		case errors.Is(err, apikeys.ErrAliasCollision):
			h.response.Conflict(c, err.Error(), err)

		default:
			h.response.ServerError(c, err)
		}
		return
	}

	response := struct {
		APIKey    string `json:"api_key"`
		Alias     string `json:"alias"`
		CreatedBy string `json:"created_by"`
	}{
		APIKey:    key,
		Alias:     req.Alias,
		CreatedBy: createdBy,
	}

	h.response.Created(c, "New API Key Created", response)
}

func (h *Handler) ListAllAPIKeys(c *gin.Context) {

	// [TODO] display aliases and other metadata of api keys (NEVER the actual key)

	h.response.Success(c, "All API Keys", nil)
}

func (h *Handler) DeleteAPIKey(c *gin.Context) {
	key := c.Param("key")

	// [TODO] delete an api key through given alias

	h.response.Success(c, fmt.Sprintf("Key Deleted - %v", key), nil)
}
