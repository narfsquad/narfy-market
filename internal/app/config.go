package app

// This file loads the service configuration from environment variables.

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/caarlos0/env/v11"
)

// headerName matches the characters RFC 9110 allows in a header name.
var headerName = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")

type Config struct {
	HTTPAddr    string     `env:"HTTP_ADDR"    envDefault:":8080"`
	MetricsAddr string     `env:"METRICS_ADDR" envDefault:":9091"`
	LogLevel    slog.Level `env:"LOG_LEVEL"    envDefault:"info"`
	LogFormat   string     `env:"LOG_FORMAT"   envDefault:"json"`

	// DatabasePath is the SQLite file. Its directory must be writable.
	DatabasePath string `env:"DATABASE_PATH" envDefault:"narfy.db"`

	// PublicURL is where users reach the frontend. It is used for OAuth
	// redirects and decides whether cookies are marked Secure.
	PublicURL *url.URL `env:"PUBLIC_URL" envDefault:"http://localhost:5173"`

	DiscordClientID     string `env:"DISCORD_CLIENT_ID"`
	DiscordClientSecret string `env:"DISCORD_CLIENT_SECRET"`
	// DiscordGuildID restricts logins to members of this Discord server.
	// Empty lets every Discord user in.
	DiscordGuildID string `env:"DISCORD_GUILD_ID"`
	// AdminDiscordIDs are promoted to admin on their next login.
	AdminDiscordIDs []string `env:"ADMIN_DISCORD_IDS" envSeparator:","`

	// DevLoginEnabled exposes a password-less login for local development.
	// Never enable this in production.
	DevLoginEnabled bool `env:"DEV_LOGIN_ENABLED" envDefault:"false"`

	// WebhookURL is told about opened and resolved markets. Empty turns it off.
	WebhookURL string `env:"WEBHOOK_URL"`
	// WebhookToken authenticates us to the receiver, sent as is in the
	// header named WebhookTokenHeader.
	WebhookToken       string `env:"WEBHOOK_TOKEN"`
	WebhookTokenHeader string `env:"WEBHOOK_TOKEN_HEADER" envDefault:"X-Webhook-Token"`

	SessionTTL      time.Duration `env:"SESSION_TTL"      envDefault:"720h"`
	StartingBalance int64         `env:"STARTING_BALANCE" envDefault:"1000"`
	// FreeStake is what the house adds to the first bet of every user in a
	// market, so nobody is ever too broke to play. 0 turns it off.
	FreeStake int64 `env:"FREE_STAKE" envDefault:"50"`
}

// loadConfig parses the environment and validates the result.
func loadConfig() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	if cfg.DiscordClientID == "" && !cfg.DevLoginEnabled {
		return Config{}, errors.New("DISCORD_CLIENT_ID is required unless DEV_LOGIN_ENABLED is set")
	}
	if strings.Trim(cfg.DiscordGuildID, "0123456789") != "" {
		return Config{}, errors.New("DISCORD_GUILD_ID must be a numeric Discord server id")
	}
	if cfg.StartingBalance < 0 {
		return Config{}, errors.New("STARTING_BALANCE must not be negative")
	}
	if cfg.FreeStake < 0 {
		return Config{}, errors.New("FREE_STAKE must not be negative")
	}
	if err := cfg.validateWebhook(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validateWebhook() error {
	if c.WebhookURL == "" {
		return nil
	}
	// Errors must not repeat the values, they may contain secrets.
	u, err := url.Parse(c.WebhookURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("WEBHOOK_URL must be a full http or https URL")
	}
	if !headerName.MatchString(c.WebhookTokenHeader) {
		return errors.New("WEBHOOK_TOKEN_HEADER must be a valid HTTP header name")
	}
	if c.WebhookToken == "" {
		return errors.New("WEBHOOK_TOKEN is required when WEBHOOK_URL is set")
	}
	if strings.ContainsFunc(c.WebhookToken, unicode.IsControl) {
		return errors.New("WEBHOOK_TOKEN must not contain control characters")
	}
	return nil
}

// SecureCookies reports whether cookies must only be sent over HTTPS.
func (c Config) SecureCookies() bool {
	return c.PublicURL.Scheme == "https"
}

// DiscordRedirectURL is the OAuth callback registered in the Discord portal.
func (c Config) DiscordRedirectURL() string {
	return c.PublicURL.JoinPath("/api/v1/auth/discord/callback").String()
}
