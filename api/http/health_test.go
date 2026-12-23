package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestHealthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name      string
		pingError error
		want      int
		status    string
		database  string
	}{
		{"healthy", nil, http.StatusOK, "ready", "up"},
		{"database down", errors.New("private connection details"), http.StatusServiceUnavailable, "not_ready", "down"},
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
				return tc.pingError
			})

			live := httptest.NewRecorder()
			r.ServeHTTP(live, httptest.NewRequest(http.MethodGet, "/healthz", nil))
			if live.Code != http.StatusOK || pings != 0 {
				t.Fatal("liveness must not depend on the database")
			}
			assertHealthResponse(t, live, map[string]any{"status": "up"})

			ready := httptest.NewRecorder()
			r.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if ready.Code != tc.want || pings != 1 {
				t.Fatalf("readiness: got HTTP %d and %d pings, want HTTP %d and 1 ping", ready.Code, pings, tc.want)
			}
			assertHealthResponse(t, ready, map[string]any{
				"status": tc.status,
				"checks": map[string]any{"database": tc.database},
			})
		})
	}
}

func assertHealthResponse(t *testing.T, w *httptest.ResponseRecorder, want map[string]any) {
	t.Helper()
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("health responses must not be cached")
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("response = %v, want %v", got, want)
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
	})

	for _, want := range []int{http.StatusOK, http.StatusServiceUnavailable, http.StatusOK} {
		down = want == http.StatusServiceUnavailable
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if w.Code != want {
			t.Fatalf("got %d, want %d", w.Code, want)
		}
	}
}

func TestHealthURLNotRegistered(t *testing.T) {
	r := gin.New()
	registerHealthRoutes(r, func(context.Context) error { return nil })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("unexpected /health response: %d", w.Code)
	}
}
