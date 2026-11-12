// Package discord implements the OAuth2 login flow against Discord.
package discord

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
)

const (
	apiURL    = "https://discord.com/api/v10"
	authURL   = "https://discord.com/oauth2/authorize"
	tokenURL  = apiURL + "/oauth2/token"
	avatarURL = "https://cdn.discordapp.com/avatars"
)

var endpoint = oauth2.Endpoint{ //nolint:gosec // public OAuth URLs, not credentials
	AuthURL:   authURL,
	TokenURL:  tokenURL,
	AuthStyle: oauth2.AuthStyleInParams,
}

// ErrNotMember means the user is not on the Discord server the login is
// restricted to.
var ErrNotMember = errors.New("discord: user is not a member of the required server")

// User is the subset of the Discord user object we care about.
type User struct {
	ID         string  `json:"id"`
	Username   string  `json:"username"`
	GlobalName *string `json:"global_name"`
	Avatar     *string `json:"avatar"`
	// Nick is the nickname on the required server, if the login is
	// restricted to one and the user set a nickname there.
	Nick *string `json:"-"`
}

// DisplayName prefers the server nickname, then the global display name and
// finally the unique username.
func (u User) DisplayName() string {
	if u.Nick != nil && *u.Nick != "" {
		return *u.Nick
	}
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
	url := fmt.Sprintf("%s/%s/%s.png?size=128", avatarURL, u.ID, *u.Avatar)
	return &url
}

type member struct {
	Nick *string `json:"nick"`
}

type Client struct {
	oauth *oauth2.Config
	// guildID restricts logins to members of this server. Empty allows
	// every Discord user.
	guildID string
	apiURL  string
}

func NewClient(clientID, clientSecret, redirectURL, guildID string) *Client {
	scopes := []string{"identify"}
	if guildID != "" {
		scopes = append(scopes, "guilds.members.read")
	}
	return &Client{
		oauth: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       scopes,
			Endpoint:     endpoint,
		},
		guildID: guildID,
		apiURL:  apiURL,
	}
}

// AuthCodeURL is where the browser is sent to grant access.
func (c *Client) AuthCodeURL(state string) string {
	return c.oauth.AuthCodeURL(state, oauth2.SetAuthURLParam("prompt", "none"))
}

// Exchange trades the authorization code for a token and fetches the user.
// When the login is restricted to a server it also verifies the membership
// and returns ErrNotMember for outsiders.
func (c *Client) Exchange(ctx context.Context, code string) (User, error) {
	token, err := c.oauth.Exchange(ctx, code)
	if err != nil {
		return User{}, fmt.Errorf("exchange code: %w", err)
	}
	client := c.oauth.Client(ctx, token)

	var user User
	if _, err := c.get(ctx, client, "/users/@me", &user); err != nil {
		return User{}, fmt.Errorf("fetch user: %w", err)
	}
	if c.guildID == "" {
		return user, nil
	}

	var m member
	status, err := c.get(ctx, client, "/users/@me/guilds/"+c.guildID+"/member", &m)
	if status == http.StatusNotFound {
		return User{}, ErrNotMember
	}
	if err != nil {
		return User{}, fmt.Errorf("fetch server membership: %w", err)
	}
	user.Nick = m.Nick
	return user, nil
}

// get fetches a Discord API resource into out and reports the HTTP status.
func (c *Client) get(ctx context.Context, client *http.Client, path string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiURL+path, http.NoBody)
	if err != nil {
		return 0, fmt.Errorf("build request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return resp.StatusCode, fmt.Errorf("decode response: %w", err)
	}
	return resp.StatusCode, nil
}
