// Package discord implements the OAuth2 login flow against Discord.
package discord

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
)

var endpoint = oauth2.Endpoint{ //nolint:gosec // public OAuth URLs, not credentials
	AuthURL:   "https://discord.com/oauth2/authorize",
	TokenURL:  "https://discord.com/api/oauth2/token",
	AuthStyle: oauth2.AuthStyleInParams,
}

const userURL = "https://discord.com/api/v10/users/@me"

// User is the subset of the Discord user object we care about.
type User struct {
	ID         string  `json:"id"`
	Username   string  `json:"username"`
	GlobalName *string `json:"global_name"`
	Avatar     *string `json:"avatar"`
}

// DisplayName prefers the global display name over the unique username.
func (u User) DisplayName() string {
	if u.GlobalName != nil && *u.GlobalName != "" {
		return *u.GlobalName
	}
	return u.Username
}

// AvatarURL returns the CDN URL of the avatar or nil when none is set.
func (u User) AvatarURL() *string {
	if u.Avatar == nil {
		return nil
	}
	url := fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png?size=128", u.ID, *u.Avatar)
	return &url
}

type Client struct {
	oauth *oauth2.Config
}

func NewClient(clientID, clientSecret, redirectURL string) *Client {
	return &Client{oauth: &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"identify"},
		Endpoint:     endpoint,
	}}
}

// AuthCodeURL is where the browser is sent to grant access.
func (c *Client) AuthCodeURL(state string) string {
	return c.oauth.AuthCodeURL(state, oauth2.SetAuthURLParam("prompt", "none"))
}

// Exchange trades the authorization code for a token and fetches the user.
func (c *Client) Exchange(ctx context.Context, code string) (User, error) {
	token, err := c.oauth.Exchange(ctx, code)
	if err != nil {
		return User{}, fmt.Errorf("exchange code: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userURL, http.NoBody)
	if err != nil {
		return User{}, fmt.Errorf("build user request: %w", err)
	}
	resp, err := c.oauth.Client(ctx, token).Do(req)
	if err != nil {
		return User{}, fmt.Errorf("fetch user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return User{}, fmt.Errorf("fetch user: unexpected status %d", resp.StatusCode)
	}
	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return User{}, fmt.Errorf("decode user: %w", err)
	}
	return user, nil
}
