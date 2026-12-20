package app

import (
	"testing"
)

func TestDiscordGuildID(t *testing.T) {
	tests := []struct {
		name    string
		guildID string
		wantErr bool
	}{
		{name: "not set allows everyone", guildID: ""},
		{name: "numeric server id", guildID: "1234567890123456789"},
		{name: "server name instead of id", guildID: "Narfsquad", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DISCORD_CLIENT_ID", "client")
			t.Setenv("DISCORD_GUILD_ID", tt.guildID)

			cfg, err := loadConfig()
			if tt.wantErr != (err != nil) {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && cfg.DiscordGuildID != tt.guildID {
				t.Fatalf("guild id = %q, want %q", cfg.DiscordGuildID, tt.guildID)
			}
		})
	}
}

func TestWebhookConfig(t *testing.T) {
	const validURL = "https://bot.example/hook"
	tests := []struct {
		name    string
		url     string
		header  string
		token   string
		wantErr bool
	}{
		{name: "off", header: "X-Bot-Key"},
		{name: "complete", url: validURL, header: "X-Bot-Key", token: "secret"},
		{name: "url without scheme", url: "bot.example/hook", header: "X-Bot-Key", token: "secret", wantErr: true},
		{name: "invalid header name", url: validURL, header: "Bot Key:", token: "secret", wantErr: true},
		{name: "missing token", url: validURL, header: "X-Bot-Key", wantErr: true},
		{name: "token with line break", url: validURL, header: "X-Bot-Key", token: "a\nb", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DISCORD_CLIENT_ID", "client")
			t.Setenv("WEBHOOK_URL", tt.url)
			t.Setenv("WEBHOOK_TOKEN_HEADER", tt.header)
			t.Setenv("WEBHOOK_TOKEN", tt.token)

			if _, err := loadConfig(); tt.wantErr != (err != nil) {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
