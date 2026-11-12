package config_test

import (
	"testing"

	"github.com/SoWieMarkus/narfy-market/internal/config"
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

			cfg, err := config.Load()
			if tt.wantErr != (err != nil) {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && cfg.DiscordGuildID != tt.guildID {
				t.Fatalf("guild id = %q, want %q", cfg.DiscordGuildID, tt.guildID)
			}
		})
	}
}
