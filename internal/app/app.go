// Package app is the composition root: it loads the configuration, wires
// stores, services and handlers together, builds the router and runs the
// HTTP servers until the process is asked to stop.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

const shutdownTimeout = 20 * time.Second

// Run starts the application and blocks until it receives SIGINT or SIGTERM.
func Run(version string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	setupLogger(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := store.Migrate(ctx, db); err != nil {
		return err
	}

	st := store.NewStore(db)
	m := metrics.New(version, db)
	discordClient := auth.NewDiscordClient(cfg.DiscordClientID, cfg.DiscordClientSecret, cfg.DiscordRedirectURL(), cfg.DiscordGuildID)

	authService := auth.NewService(st, discordClient, m, auth.Config{
		AdminDiscordIDs: cfg.AdminDiscordIDs,
		StartingBalance: cfg.StartingBalance,
		SessionTTL:      cfg.SessionTTL,
	})

	router := newRouter(version, st, m, handlers{
		auth: auth.NewHandler(authService, auth.HandlerConfig{
			PublicURL:       cfg.PublicURL,
			SecureCookies:   cfg.SecureCookies(),
			DiscordEnabled:  cfg.DiscordClientID != "",
			DevLoginEnabled: cfg.DevLoginEnabled,
		}),
		user:   user.NewHandler(user.NewService(st, m)),
		market: market.NewHandler(market.NewService(st, m)),
	})

	apiServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	metricsMux := http.NewServeMux()
	metricsMux.Handle("GET /metrics", m.Handler())
	metricsServer := &http.Server{
		Addr:              cfg.MetricsAddr,
		Handler:           metricsMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if cfg.DiscordClientID != "" && cfg.DiscordGuildID == "" {
		slog.Warn("DISCORD_GUILD_ID is not set - every Discord user can log in")
	}
	if cfg.DevLoginEnabled {
		slog.Warn("DEV LOGIN IS ENABLED - anyone can log in as anyone. Never use this in production.")
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return serve(apiServer, "api", version) })
	g.Go(func() error { return serve(metricsServer, "metrics", version) })
	g.Go(func() error { return purgeSessions(ctx, authService) })
	g.Go(func() error {
		<-ctx.Done()
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		return errors.Join(apiServer.Shutdown(shutdownCtx), metricsServer.Shutdown(shutdownCtx))
	})
	return g.Wait()
}

func serve(srv *http.Server, name, version string) error {
	slog.Info("listening", "server", name, "addr", srv.Addr, "version", version)
	err := srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("%s server: %w", name, err)
}

func purgeSessions(ctx context.Context, sessions *auth.Service) error {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			removed, err := sessions.PurgeExpiredSessions(ctx)
			if err != nil {
				slog.Error("purge sessions", "error", err)
				continue
			}
			slog.Debug("purged expired sessions", "count", removed)
		}
	}
}

func setupLogger(cfg Config) {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	var handler slog.Handler = slog.NewJSONHandler(os.Stdout, opts)
	if cfg.LogFormat == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(handler))
}
