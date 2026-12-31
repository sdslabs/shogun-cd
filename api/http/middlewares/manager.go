package middlewares

import (
	"github.com/kunalvirwal/shogun-cd/api/http/response"
	"github.com/kunalvirwal/shogun-cd/internal/apikeys"
	"github.com/kunalvirwal/shogun-cd/internal/config"
	"github.com/kunalvirwal/shogun-cd/internal/users"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
	"github.com/kunalvirwal/shogun-cd/internal/webhooks"
)

type Manager struct {
	logger   utils.Logger
	config   *config.Config
	response response.Responder
	webhook  webhooks.WebhookService
	user     users.Service
	apiKey   apikeys.APIKeyService
}

func NewManager(l utils.Logger, cfg *config.Config, responder response.Responder, wh webhooks.WebhookService, u users.Service, k apikeys.APIKeyService) *Manager {
	return &Manager{
		logger:   l,
		config:   cfg,
		response: responder,
		webhook:  wh,
		user:     u,
		apiKey:   k,
	}
}
