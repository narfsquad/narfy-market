package auth

// This file implements the OAuth2 login flow against Discord.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
)

const (
	discordAPIURL    = "https://discord.com/api/v10"
	discordAuthURL   = "https://discord.com/oauth2/authorize"
	discordTokenURL  = discordAPIURL + "/oauth2/token"
	discordAvatarURL = "https://cdn.discordapp.com/avatars"
)

var discordEndpoint = oauth2.Endpoint{
	AuthURL:   discordAuthURL,
	TokenURL:  discordTokenURL,
	AuthStyle: oauth2.AuthStyleInParams,
}

// errNotMember means the user is not on the Discord server the login is
// restricted to.
var errNotMember = errors.New("auth: user is not a member of the required server")

// DiscordUser is the subset of the Discord user object we care about.
type DiscordUser struct {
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
func (u DiscordUser) DisplayName() string {
	if u.Nick != nil && *u.Nick != "" {
		return *u.Nick
	}
	if u.GlobalName != nil && *u.GlobalName != "" {
		return *u.GlobalName
	}
	return u.Username
}

// AvatarURL returns the CDN URL of the avatar or nil when none is set.
func (u DiscordUser) AvatarURL() *string {
	if u.Avatar == nil {
		return nil
	}
	url := fmt.Sprintf("%s/%s/%s.png?size=128", discordAvatarURL, u.ID, *u.Avatar)
	return &url
}

type discordMember struct {
	Nick *string `json:"nick"`
}

// DiscordClient logs users in with Discord.
type DiscordClient struct {
	oauth *oauth2.Config
	// guildID restricts logins to members of this server. Empty allows
	// every Discord user.
	guildID string
	apiURL  string
}

func NewDiscordClient(clientID, clientSecret, redirectURL, guildID string) *DiscordClient {
	scopes := []string{"identify"}
	if guildID != "" {
		scopes = append(scopes, "guilds.members.read")
	}
	return &DiscordClient{
		oauth: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       scopes,
			Endpoint:     discordEndpoint,
		},
		guildID: guildID,
		apiURL:  discordAPIURL,
	}
}

// AuthCodeURL is where the browser is sent to grant access.
func (c *DiscordClient) AuthCodeURL(state string) string {
	return c.oauth.AuthCodeURL(state, oauth2.SetAuthURLParam("prompt", "none"))
}

// Exchange trades the authorization code for a token and fetches the user.
// When the login is restricted to a server it also verifies the membership
// and returns errNotMember for outsiders.
func (c *DiscordClient) Exchange(ctx context.Context, code string) (DiscordUser, error) {
	token, err := c.oauth.Exchange(ctx, code)
	if err != nil {
		return DiscordUser{}, fmt.Errorf("exchange code: %w", err)
	}
	client := c.oauth.Client(ctx, token)

	var user DiscordUser
	if _, err := c.get(ctx, client, "/users/@me", &user); err != nil {
		return DiscordUser{}, fmt.Errorf("fetch user: %w", err)
	}
	if c.guildID == "" {
		return user, nil
	}

	var m discordMember
	url := fmt.Sprintf("/users/@me/guilds/%s/member", c.guildID)
	status, err := c.get(ctx, client, url, &m)
	if status == http.StatusNotFound {
		return DiscordUser{}, errNotMember
	}
	if err != nil {
		return DiscordUser{}, fmt.Errorf("fetch server membership: %w", err)
	}
	user.Nick = m.Nick
	return user, nil
}

// get fetches a Discord API resource into out and reports the HTTP status.
func (c *DiscordClient) get(ctx context.Context, client *http.Client, path string, out any) (int, error) {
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
