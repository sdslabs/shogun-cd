package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const databaseProbeTimeout = time.Second

// registerHealthRoutes exposes unauthenticated probes without creating a second
// database pool or taking the orchestrator's execution locks.
func registerHealthRoutes(r *gin.Engine, ping func(context.Context) error, indexReady func() bool, webhooksLoaded bool) {
	r.GET("/healthz", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"status": "up"})
	})

	readiness := func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(c.Request.Context(), databaseProbeTimeout)
		defer cancel()

		started := time.Now()
		databaseUp := ping(ctx) == nil
		latencyMS := float64(time.Since(started)) / float64(time.Millisecond)
		indexed := indexReady()

		code, status := http.StatusOK, "ready"
		if !databaseUp || !indexed || !webhooksLoaded {
			code, status = http.StatusServiceUnavailable, "not_ready"
		}

		c.JSON(code, gin.H{
			"status": status,
			"checks": gin.H{
				"database": healthState(databaseUp),
				"indexer":  healthState(indexed),
				"webhooks": healthState(webhooksLoaded),
			},
			"database_latency_ms": latencyMS,
		})
	}

	r.GET("/readyz", readiness)
}

func healthState(up bool) string {
	if up {
		return "up"
	}
	return "down"
}
