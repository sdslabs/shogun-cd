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
	"github.com/kunalvirwal/shogun-cd/internal/models"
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
	role := apiutils.GetUserRole(c)
	if role != models.RoleAdmin && createdBy != req.Owner {
		h.response.Forbidden(c, "Can't make API Key for someone else", nil)
		return
	}

	key, err := h.apiKey.Create(ctx, &apikeys.CreateParams{
		Alias:     req.Alias,
		CreatedBy: createdBy,
		Owner:     req.Owner,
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
		Owner     string `json:"owner"`
	}{
		APIKey:    key,
		Alias:     req.Alias,
		CreatedBy: createdBy,
		Owner:     req.Owner,
	}

	h.response.Created(c, "New API Key Created", response)
}

func (h *Handler) ListAllAPIKeys(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	owner := c.Query("owner")
	role := apiutils.GetUserRole(c)
	createdBy := apiutils.GetUserEmail(c)
	if role != models.RoleAdmin && owner != createdBy {
		h.response.Forbidden(c, "Can only list your API Keys", nil)
		return
	}
	data, err := h.apiKey.List(ctx, owner)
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
	owner := c.Query("owner")
	role := apiutils.GetUserRole(c)
	createdBy := apiutils.GetUserEmail(c)
	if role != models.RoleAdmin && owner != createdBy {
		h.response.Forbidden(c, "Can only delete your API keys", nil)
		return
	}
	if owner == "" {
		h.response.BadRequest(c, "Owner is required", nil)
		return
	}
	err := h.apiKey.Delete(ctx, owner, alias)
	if err != nil {
		h.response.ServerError(c, err)
		return
	}

	h.response.Success(c, fmt.Sprintf("Key Deleted - %v", alias), nil)
}
