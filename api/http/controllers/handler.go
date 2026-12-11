package controllers

import (
	"github.com/kunalvirwal/shogun-cd/api/http/response"
	"github.com/kunalvirwal/shogun-cd/internal/apikeys"
	"github.com/kunalvirwal/shogun-cd/internal/config"
	"github.com/kunalvirwal/shogun-cd/internal/orchestrator"
	"github.com/kunalvirwal/shogun-cd/internal/secrets"
	"github.com/kunalvirwal/shogun-cd/internal/store"
	"github.com/kunalvirwal/shogun-cd/internal/users"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
	"github.com/kunalvirwal/shogun-cd/internal/webhooks"
)

type Handler struct {
	logger   utils.Logger
	config   *config.Config
	response response.Responder
	webhook  webhooks.WebhookService
	user     users.Service
	apiKey   apikeys.APIKeyService
	secret   secrets.SecretService
	store    *store.Store
	orch     orchestrator.Orchestrator
}

func NewHandler(l utils.Logger, cfg *config.Config, responder response.Responder, wh webhooks.WebhookService, u users.Service, a apikeys.APIKeyService, secrets secrets.SecretService, store *store.Store, orch orchestrator.Orchestrator) *Handler {
	return &Handler{
		logger:   l,
		config:   cfg,
		response: responder,
		webhook:  wh,
		user:     u,
		apiKey:   a,
		secret:   secrets,
		store:    store,
		orch:     orch,
	}
}
