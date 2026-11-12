// Package server assembles the HTTP API: global middleware, health checks,
// the OpenAPI docs and the routes of every feature package.
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/httpx"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/request"

	// Registers the generated OpenAPI spec with swag.
	_ "github.com/SoWieMarkus/narfy-market/internal/server/openapi"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

// Handlers are the HTTP handlers of all feature packages.
type Handlers struct {
	Auth    *auth.Handler
	User    *user.Handler
	Market  *market.Handler
	Request *request.Handler
}

// New builds the router for the whole API.
func New(version string, db Pinger, m *metrics.Metrics, h Handlers) http.Handler {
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
		h.Auth.Mount(r)

		r.Group(func(r chi.Router) {
			r.Use(h.Auth.RequireUser)
			h.User.Mount(r)
			h.Market.Mount(r)
			h.Request.Mount(r)

			r.Route("/admin", func(r chi.Router) {
				r.Use(auth.RequireAdmin)
				h.User.MountAdmin(r)
				h.Market.MountAdmin(r)
				h.Request.MountAdmin(r)
			})
		})
	})
	return r
}
