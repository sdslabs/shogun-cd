package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const databaseProbeTimeout = time.Second

// registerHealthRoutes exposes unauthenticated liveness and database readiness
// probes using the application's existing database connection pool.
func registerHealthRoutes(r *gin.Engine, ping func(context.Context) error) {
	r.GET("/healthz", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"status": "up"})
	})

	r.GET("/readyz", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(c.Request.Context(), databaseProbeTimeout)
		defer cancel()

		code, status, database := http.StatusOK, "ready", "up"
		if err := ping(ctx); err != nil {
			code, status, database = http.StatusServiceUnavailable, "not_ready", "down"
		}

		c.JSON(code, gin.H{
			"status": status,
			"checks": gin.H{"database": database},
		})
	})
}
