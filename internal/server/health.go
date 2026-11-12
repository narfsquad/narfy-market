package server

import (
	"context"
	"net/http"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/httpx"
)

type HealthResponse struct {
	Status  string `json:"status"  example:"ok"`
	Version string `json:"version" example:"1.0.0"`
}

// health reports liveness.
func health(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, HealthResponse{Status: "ok", Version: version})
	}
}

// ready reports whether the service can reach its database.
func ready(version string, db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			httpx.WriteProblem(w, r, http.StatusServiceUnavailable, "database_unavailable", "database is not reachable", nil)
			return
		}
		httpx.JSON(w, http.StatusOK, HealthResponse{Status: "ok", Version: version})
	}
}
