package app

// This file assembles the HTTP API: global middleware, health checks, the
// OpenAPI docs and the routes of every feature package.

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/httpx"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"

	// Registers the generated OpenAPI spec with swag.
	_ "github.com/SoWieMarkus/narfy-market/api/openapi"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

type pinger interface {
	Ping(ctx context.Context) error
}

// handlers are the HTTP handlers of all feature packages.
type handlers struct {
	auth   *auth.Handler
	user   *user.Handler
	market *market.Handler
}

// newRouter builds the router for the whole API.
func newRouter(version string, db pinger, m *metrics.Metrics, h handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(
		middleware.RequestID,
		requestLogger,
		middleware.Recoverer,
		m.Middleware,
		securityHeaders,
		middleware.Timeout(15*time.Second),
	)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteProblem(w, r, http.StatusNotFound, "route_not_found", "this route does not exist", nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteProblem(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed on this route", nil)
	})

	r.Get("/healthz", health(version))
	r.Get("/readyz", ready(version, db))
	r.Get("/api/docs/*", httpSwagger.Handler(httpSwagger.URL("/api/docs/doc.json")))

	r.Route("/api/v1", func(r chi.Router) {
		h.auth.Mount(r)

		r.Group(func(r chi.Router) {
			r.Use(h.auth.RequireUser)
			h.user.Mount(r)
			h.market.Mount(r)

			r.Route("/admin", func(r chi.Router) {
				r.Use(auth.RequireAdmin)
				h.user.MountAdmin(r)
				h.market.MountAdmin(r)
			})
		})
	})
	return r
}
