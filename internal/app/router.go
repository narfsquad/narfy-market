package app

// This file assembles the HTTP API: global middleware, health checks, the
// OpenAPI docs and the routes of every feature package.

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/SoWieMarkus/gokit/httpx"
	"github.com/SoWieMarkus/gokit/server"

	// Registers the generated OpenAPI spec with swag.
	_ "github.com/SoWieMarkus/narfy-market/api/openapi"
	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

// handlers are the HTTP handlers of all feature packages.
type handlers struct {
	auth   *auth.Handler
	user   *user.Handler
	market *market.Handler
}

// newRouter builds the router for the whole API.
func newRouter(version string, db server.Pinger, m *metrics.Metrics, h handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(
		middleware.RequestID,
		server.RequestLogger,
		middleware.Recoverer,
		m.Middleware,
		server.SecurityHeaders,
		middleware.Timeout(15*time.Second),
	)
	r.NotFound(httpx.NotFound)
	r.MethodNotAllowed(httpx.MethodNotAllowed)

	r.Get(server.HealthPath, server.Health(version))
	r.Get(server.ReadyPath, server.Ready(version, db))
	r.Group(func(r chi.Router) {
		// The swagger UI needs scripts and styles, relax the API policy.
		r.Use(server.AllowScripts)
		r.Get("/api/docs/*", httpSwagger.Handler(httpSwagger.URL("/api/docs/doc.json")))
	})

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
