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
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	createdBy := apiutils.GetUserEmail(c)
	data, err := h.apiKey.List(ctx, createdBy)
	if err != nil {
		h.response.ServerError(c, err)
		return
	}

	h.response.Success(c, "All API Keys", data)
}

func (h *Handler) DeleteAPIKey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	alias := c.Param("alias")
	createdBy := apiutils.GetUserEmail(c)
	err := h.apiKey.Delete(ctx, createdBy, alias)
	if err != nil {
		switch {
		case errors.Is(err, apikeys.ErrKeyNotFound):
			h.response.NotFound(c, "Key Not Found", err)
		default:
			h.response.ServerError(c, err)
		}
		return
	}

	h.response.Success(c, fmt.Sprintf("Key Deleted - %v", alias), nil)
}
