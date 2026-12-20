// Package app is the composition root: it loads the configuration, wires
// stores, services and handlers together, builds the router and runs the
// HTTP servers until the process is asked to stop.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/SoWieMarkus/gokit/jobs"
	"github.com/SoWieMarkus/gokit/logging"
	"github.com/SoWieMarkus/gokit/server"
	"github.com/SoWieMarkus/gokit/sqlite"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
	"github.com/SoWieMarkus/narfy-market/internal/platform/webhook"
	"github.com/SoWieMarkus/narfy-market/internal/user"
)

const (
	shutdownTimeout = 20 * time.Second
	// webhookTimeout is how long a shutdown waits for undelivered webhooks.
	webhookTimeout = 10 * time.Second
)

// Run starts the application and blocks until it receives SIGINT or SIGTERM.
func Run(version string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if err := logging.Setup(cfg.LogLevel, cfg.LogFormat); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sqlite.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("close database", "error", err)
		}
	}()
	if err := store.Migrate(ctx, db); err != nil {
		return err
	}

	st := store.NewStore(db)
	m := metrics.New(version, db)
	discordClient := auth.NewDiscordClient(cfg.DiscordClientID, cfg.DiscordClientSecret, cfg.DiscordRedirectURL(), cfg.DiscordGuildID)

	hooks := webhook.New(webhook.Config{
		URL:         cfg.WebhookURL,
		TokenHeader: cfg.WebhookTokenHeader,
		Token:       cfg.WebhookToken,
	})

	authService := auth.NewService(st, discordClient, m, auth.Config{
		AdminDiscordIDs: cfg.AdminDiscordIDs,
		StartingBalance: cfg.StartingBalance,
		SessionTTL:      cfg.SessionTTL,
	})

	router := newRouter(version, db, m, handlers{
		auth: auth.NewHandler(authService, auth.HandlerConfig{
			PublicURL:       cfg.PublicURL,
			SecureCookies:   cfg.SecureCookies(),
			DiscordEnabled:  cfg.DiscordClientID != "",
			DevLoginEnabled: cfg.DevLoginEnabled,
		}),
		user: user.NewHandler(user.NewService(st, m)),
		market: market.NewHandler(market.NewService(st, m, market.Config{
			FreeStake: cfg.FreeStake,
			Notifier:  market.NewNotifier(hooks, cfg.PublicURL),
		})),
	})

	apiServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	metricsServer := server.MetricsServer(cfg.MetricsAddr, m.Handler())

	if cfg.DiscordClientID != "" && cfg.DiscordGuildID == "" {
		slog.Warn("DISCORD_GUILD_ID is not set - every Discord user can log in")
	}
	if cfg.DevLoginEnabled {
		slog.Warn("DEV LOGIN IS ENABLED - anyone can log in as anyone. Never use this in production.")
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return server.Serve(apiServer, "api", version) })
	g.Go(func() error { return server.Serve(metricsServer, "metrics", version) })
	g.Go(func() error {
		return jobs.Every(ctx, time.Hour, "purge sessions", func(ctx context.Context) error {
			n, err := authService.PurgeExpiredSessions(ctx)
			if n > 0 {
				slog.DebugContext(ctx, "purged expired sessions", "count", n)
			}
			return err
		})
	})
	g.Go(func() error { return server.Shutdown(ctx, shutdownTimeout, apiServer, metricsServer) })
	err = g.Wait()
	hooks.Wait(webhookTimeout)
	return err
}
