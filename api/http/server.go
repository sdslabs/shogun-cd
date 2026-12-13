package api

import (
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/kunalvirwal/shogun-cd/api/http/controllers"
	"github.com/kunalvirwal/shogun-cd/api/http/middlewares"
	"github.com/kunalvirwal/shogun-cd/api/http/response"
	"github.com/kunalvirwal/shogun-cd/docs"
	"github.com/kunalvirwal/shogun-cd/internal/apikeys"
	"github.com/kunalvirwal/shogun-cd/internal/config"
	"github.com/kunalvirwal/shogun-cd/internal/orchestrator"
	"github.com/kunalvirwal/shogun-cd/internal/secrets"
	"github.com/kunalvirwal/shogun-cd/internal/store"
	"github.com/kunalvirwal/shogun-cd/internal/users"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
	"github.com/kunalvirwal/shogun-cd/internal/webhooks"
)

func StartAPIServer(logger utils.Logger, cfg *config.Config, w webhooks.WebhookService, u users.Service, k apikeys.APIKeyService, secrets secrets.SecretService, store *store.Store, orch orchestrator.Orchestrator) {
	r := newRouter()

	responder := response.NewResponder(cfg.Debug)
	m := middlewares.NewManager(logger, cfg, responder, w, u, k)
	h := controllers.NewHandler(logger, cfg, responder, w, u, k, secrets, store, orch)

	initRoutes(r, m, h)

	if cfg.ApiConfig.EnableSpec {
		docs.Serve(r)
	}

	if err := r.Run(fmt.Sprintf(":%v", cfg.ApiConfig.Port)); err != nil {
		logger.LogError(err)
	}
	// [TODO] implement server shutdown using context
}

func newRouter() *gin.Engine {
	r := gin.Default()

	r.SetTrustedProxies(nil)

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, //[TODO] tighten allowed origins
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	return r
}
