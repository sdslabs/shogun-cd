package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestHealthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name                  string
		db, indexed, webhooks bool
		want                  int
	}{
		{"healthy", true, true, true, http.StatusOK},
		{"database down", false, true, true, http.StatusServiceUnavailable},
		{"index unavailable", true, false, true, http.StatusServiceUnavailable},
		{"webhook initialization failed", true, true, false, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			pings := 0
			registerHealthRoutes(r, func(ctx context.Context) error {
				pings++
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > databaseProbeTimeout {
					t.Fatal("database probe must have a bounded deadline")
				}
				if !tc.db {
					return errors.New("private connection details")
				}
				return nil
			}, func() bool { return tc.indexed }, tc.webhooks)

			for _, path := range []string{"/healthz", "/readyz"} {
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

				if w.Header().Get("Cache-Control") != "no-store" {
					t.Fatal("health responses must not be cached")
				}
				if path == "/healthz" {
					if w.Code != http.StatusOK || pings != 0 {
						t.Fatal("liveness must not depend on the database")
					}
					continue
				}
				if w.Code != tc.want {
					t.Fatalf("%s: got status %d, want %d", path, w.Code, tc.want)
				}
				var result struct {
					Status string            `json:"status"`
					Checks map[string]string `json:"checks"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if result.Checks["database"] != healthState(tc.db) ||
					result.Checks["indexer"] != healthState(tc.indexed) ||
					result.Checks["webhooks"] != healthState(tc.webhooks) {
					t.Fatalf("unexpected check results: %+v", result.Checks)
				}
				if strings.Contains(w.Body.String(), "private connection details") {
					t.Fatal("probe leaked internal error details")
				}
			}
			if pings != 1 {
				t.Fatalf("got %d pings, want 1", pings)
			}
		})
	}
}

func TestReadinessRecoversAndTimesOut(t *testing.T) {
	r := gin.New()
	down := true
	registerHealthRoutes(r, func(ctx context.Context) error {
		if down {
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	}, func() bool { return true }, true)

	for _, want := range []int{http.StatusServiceUnavailable, http.StatusOK} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if w.Code != want {
			t.Fatalf("got %d, want %d", w.Code, want)
		}
		down = false
	}
}

func TestHealthURLNotRegistered(t *testing.T) {
	r := gin.New()
	registerHealthRoutes(r, func(context.Context) error { return nil }, func() bool { return true }, true)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("unexpected /health response: %d", w.Code)
	}
}
