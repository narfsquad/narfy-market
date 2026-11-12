package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const guildID = "123456789"

// fakeDiscord serves the token discordEndpoint and the two API calls the login needs.
// memberStatus controls the answer of the membership discordEndpoint.
func fakeDiscord(t *testing.T, memberStatus int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /oauth2/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"token","token_type":"Bearer","expires_in":3600}`))
	})
	mux.HandleFunc("GET /users/@me", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":"42","username":"narf","global_name":"Narf"}`))
	})
	mux.HandleFunc("GET /users/@me/guilds/"+guildID+"/member", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(memberStatus)
		if memberStatus == http.StatusOK {
			_, _ = w.Write([]byte(`{"nick":"Narf der Große"}`))
		}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newTestDiscordClient(server *httptest.Server, guild string) *DiscordClient {
	c := NewDiscordClient("id", "secret", "http://localhost/callback", guild)
	c.oauth.Endpoint.TokenURL = server.URL + "/oauth2/token"
	c.apiURL = server.URL
	return c
}

func TestDiscordExchangeWithoutServerRestriction(t *testing.T) {
	user, err := newTestDiscordClient(fakeDiscord(t, http.StatusNotFound), "").Exchange(context.Background(), "code")
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if user.DisplayName() != "Narf" {
		t.Fatalf("display name = %q, want global name", user.DisplayName())
	}
}

func TestDiscordExchangeMemberUsesServerNickname(t *testing.T) {
	user, err := newTestDiscordClient(fakeDiscord(t, http.StatusOK), guildID).Exchange(context.Background(), "code")
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if user.ID != "42" || user.DisplayName() != "Narf der Große" {
		t.Fatalf("got %+v, want server nickname", user)
	}
}

func TestDiscordExchangeRejectsNonMembers(t *testing.T) {
	_, err := newTestDiscordClient(fakeDiscord(t, http.StatusNotFound), guildID).Exchange(context.Background(), "code")
	if !errors.Is(err, errNotMember) {
		t.Fatalf("got %v, want errNotMember", err)
	}
}

func TestDiscordExchangeSurfacesDiscordOutages(t *testing.T) {
	_, err := newTestDiscordClient(fakeDiscord(t, http.StatusBadGateway), guildID).Exchange(context.Background(), "code")
	if err == nil || errors.Is(err, errNotMember) {
		t.Fatalf("got %v, want a generic error, not errNotMember", err)
	}
}

func TestDiscordScopes(t *testing.T) {
	if got := NewDiscordClient("id", "s", "r", "").oauth.Scopes; len(got) != 1 {
		t.Errorf("unrestricted scopes = %v, want only identify", got)
	}
	if got := NewDiscordClient("id", "s", "r", guildID).oauth.Scopes; len(got) != 2 || got[1] != "guilds.members.read" {
		t.Errorf("restricted scopes = %v, want identify + guilds.members.read", got)
	}
}
