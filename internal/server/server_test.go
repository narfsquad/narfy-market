package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/httpx"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/request"
	"github.com/SoWieMarkus/narfy-market/internal/server"
	"github.com/SoWieMarkus/narfy-market/internal/store/storetest"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

func newRouter(t *testing.T) http.Handler {
	t.Helper()
	st := storetest.New(t)
	m := metrics.New("test", nil)
	markets := market.NewService(st, m)
	return server.New("test", st, m, server.Handlers{
		Auth:    auth.NewHandler(auth.NewService(st, nil, m, auth.Config{}), auth.HandlerConfig{}),
		User:    user.NewHandler(user.NewService(st, m)),
		Market:  market.NewHandler(markets),
		Request: request.NewHandler(request.NewService(st, markets)),
	})
}

func problemCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var p httpx.Problem
	if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	return p.Code
}

func TestProtectedRoutesRequireSession(t *testing.T) {
	for _, path := range []string{"/api/v1/markets", "/api/v1/me", "/api/v1/admin/market-requests"} {
		rec := httptest.NewRecorder()
		newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if rec.Code != http.StatusUnauthorized || problemCode(t, rec) != "unauthenticated" {
			t.Errorf("%s: status = %d, want 401 unauthenticated", path, rec.Code)
		}
	}
}

func TestUnknownRouteIsProblem(t *testing.T) {
	rec := httptest.NewRecorder()
	newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/nope", http.NoBody))
	if rec.Code != http.StatusNotFound || problemCode(t, rec) != "route_not_found" {
		t.Fatalf("status = %d, want 404 route_not_found", rec.Code)
	}
}

func TestHealthAndReadiness(t *testing.T) {
	router := newRouter(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"version":"test"`) {
			t.Errorf("%s: unexpected response %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestOpenAPISpecIsServed(t *testing.T) {
	rec := httptest.NewRecorder()
	newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/docs/doc.json", http.NoBody))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"/markets/{marketID}/wagers"`) {
		t.Fatalf("spec not served: %d", rec.Code)
	}
}
