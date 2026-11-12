// Command narfy runs the narfy-market API server.
//
//	@title				narfy-market API
//	@version			1.0
//	@description		Prediction market for the Narfsquad. Bet Copium on yes/no questions and numeric guesses.
//	@description		Authentication uses an HttpOnly session cookie (`narfy_session`) issued by the Discord login flow.
//	@description		Errors are returned as RFC 9457 problem details.
//	@BasePath			/api/v1
//	@tag.name			markets
//	@tag.description	Browse markets and place bets
//	@tag.name			market-requests
//	@tag.description	Suggest new markets
//	@tag.name			me
//	@tag.description	The logged in user
//	@tag.name			admin
//	@tag.description	Review suggestions, resolve and cancel markets
package main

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
	"github.com/SoWieMarkus/narfy-market/internal/config"
	"github.com/SoWieMarkus/narfy-market/internal/discord"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/request"
	"github.com/SoWieMarkus/narfy-market/internal/server"
	"github.com/SoWieMarkus/narfy-market/internal/store"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

const shutdownTimeout = 20 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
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
	discordClient := discord.NewClient(cfg.DiscordClientID, cfg.DiscordClientSecret, cfg.DiscordRedirectURL(), cfg.DiscordGuildID)

	authService := auth.NewService(st, discordClient, m, auth.Config{
		AdminDiscordIDs: cfg.AdminDiscordIDs,
		StartingBalance: cfg.StartingBalance,
		SessionTTL:      cfg.SessionTTL,
	})
	marketService := market.NewService(st, m)

	router := server.New(version, st, m, server.Handlers{
		Auth: auth.NewHandler(authService, auth.HandlerConfig{
			PublicURL:       cfg.PublicURL,
			SecureCookies:   cfg.SecureCookies(),
			DiscordEnabled:  cfg.DiscordClientID != "",
			DevLoginEnabled: cfg.DevLoginEnabled,
		}),
		User:    user.NewHandler(user.NewService(st, m)),
		Market:  market.NewHandler(marketService),
		Request: request.NewHandler(request.NewService(st, marketService)),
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
	g.Go(func() error { return serve(apiServer, "api") })
	g.Go(func() error { return serve(metricsServer, "metrics") })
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

func serve(srv *http.Server, name string) error {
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

func setupLogger(cfg config.Config) {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	var handler slog.Handler = slog.NewJSONHandler(os.Stdout, opts)
	if cfg.LogFormat == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(handler))
}
