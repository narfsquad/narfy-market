package discord

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const guildID = "123456789"

// fakeDiscord serves the token endpoint and the two API calls the login needs.
// memberStatus controls the answer of the membership endpoint.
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

func newTestClient(server *httptest.Server, guild string) *Client {
	c := NewClient("id", "secret", "http://localhost/callback", guild)
	c.oauth.Endpoint.TokenURL = server.URL + "/oauth2/token"
	c.apiURL = server.URL
	return c
}

func TestExchangeWithoutServerRestriction(t *testing.T) {
	user, err := newTestClient(fakeDiscord(t, http.StatusNotFound), "").Exchange(context.Background(), "code")
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if user.DisplayName() != "Narf" {
		t.Fatalf("display name = %q, want global name", user.DisplayName())
	}
}

func TestExchangeMemberUsesServerNickname(t *testing.T) {
	user, err := newTestClient(fakeDiscord(t, http.StatusOK), guildID).Exchange(context.Background(), "code")
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if user.ID != "42" || user.DisplayName() != "Narf der Große" {
		t.Fatalf("got %+v, want server nickname", user)
	}
}

func TestExchangeRejectsNonMembers(t *testing.T) {
	_, err := newTestClient(fakeDiscord(t, http.StatusNotFound), guildID).Exchange(context.Background(), "code")
	if !errors.Is(err, ErrNotMember) {
		t.Fatalf("got %v, want ErrNotMember", err)
	}
}

func TestExchangeSurfacesDiscordOutages(t *testing.T) {
	_, err := newTestClient(fakeDiscord(t, http.StatusBadGateway), guildID).Exchange(context.Background(), "code")
	if err == nil || errors.Is(err, ErrNotMember) {
		t.Fatalf("got %v, want a generic error, not ErrNotMember", err)
	}
}

func TestScopes(t *testing.T) {
	if got := NewClient("id", "s", "r", "").oauth.Scopes; len(got) != 1 {
		t.Errorf("unrestricted scopes = %v, want only identify", got)
	}
	if got := NewClient("id", "s", "r", guildID).oauth.Scopes; len(got) != 2 || got[1] != "guilds.members.read" {
		t.Errorf("restricted scopes = %v, want identify + guilds.members.read", got)
	}
}
