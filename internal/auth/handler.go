package auth

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/httpx"
)

const (
	sessionCookie = "narfy_session"
	stateCookie   = "narfy_oauth_state"
	statePath     = "/api/v1/auth/discord"
	stateTTL      = 10 * time.Minute
)

type HandlerConfig struct {
	PublicURL       *url.URL
	SecureCookies   bool
	DiscordEnabled  bool
	DevLoginEnabled bool
}

type Handler struct {
	service *Service
	cfg     HandlerConfig
}

func NewHandler(service *Service, cfg HandlerConfig) *Handler {
	return &Handler{service: service, cfg: cfg}
}

// Mount registers the public login routes under /auth.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Get("/providers", h.providers)
		r.Get("/discord/login", h.discordLogin)
		r.Get("/discord/callback", h.discordCallback)
		r.Post("/logout", h.logout)
		if h.cfg.DevLoginEnabled {
			r.Post("/dev/login", h.devLogin)
		}
	})
}

type ProvidersResponse struct {
	Discord  bool `json:"discord"`
	DevLogin bool `json:"devLogin"`
}

type DevLoginBody struct {
	Username string `json:"username" validate:"required,alphanum,min=2,max=32"`
	Admin    bool   `json:"admin"`
}

// providers lists the enabled login methods.
//
//	@Summary	List login methods
//	@Tags		auth
//	@Produce	json
//	@Success	200	{object}	ProvidersResponse
//	@Router		/auth/providers [get]
func (h *Handler) providers(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, ProvidersResponse{
		Discord:  h.cfg.DiscordEnabled,
		DevLogin: h.cfg.DevLoginEnabled,
	})
}

// discordLogin starts the OAuth flow.
//
//	@Summary		Log in with Discord
//	@Description	Redirects the browser to Discord. A short lived state cookie protects the callback against CSRF.
//	@Tags			auth
//	@Success		302
//	@Router			/auth/discord/login [get]
func (h *Handler) discordLogin(w http.ResponseWriter, r *http.Request) {
	state := h.service.NewState()
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure follows the PUBLIC_URL scheme, false only for local http dev
		Name:     stateCookie,
		Value:    state,
		Path:     statePath,
		MaxAge:   int(stateTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, h.service.DiscordLoginURL(state), http.StatusFound)
}

// discordCallback finishes the OAuth flow and sets the session cookie.
//
//	@Summary	Discord OAuth callback
//	@Tags		auth
//	@Param		code	query	string	true	"authorization code"
//	@Param		state	query	string	true	"state from the login redirect"
//	@Success	302
//	@Router		/auth/discord/callback [get]
func (h *Handler) discordCallback(w http.ResponseWriter, r *http.Request) {
	h.clearCookie(w, stateCookie, statePath)

	cookie, err := r.Cookie(stateCookie)
	state := r.URL.Query().Get("state")
	if err != nil || state == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(state)) != 1 {
		h.redirectToWebsite(w, r, "/?login=invalid_state")
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		h.redirectToWebsite(w, r, "/?login=denied")
		return
	}

	session, err := h.service.LoginWithDiscord(r.Context(), code)
	if errors.Is(err, domain.ErrNotGuildMember) {
		h.redirectToWebsite(w, r, "/?login=not_member")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "discord login failed", "error", err)
		h.redirectToWebsite(w, r, "/?login=failed")
		return
	}
	h.setSessionCookie(w, session)
	h.redirectToWebsite(w, r, "/markets")
}

// devLogin logs in a fake user. Only available when DEV_LOGIN_ENABLED is set.
//
//	@Summary	Development login
//	@Tags		auth
//	@Accept		json
//	@Param		body	body	DevLoginBody	true	"fake user"
//	@Success	204
//	@Failure	400	{object}	httpx.Problem
//	@Router		/auth/dev/login [post]
func (h *Handler) devLogin(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[DevLoginBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := h.service.DevLogin(r.Context(), body.Username, body.Admin)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.setSessionCookie(w, session)
	w.WriteHeader(http.StatusNoContent)
}

// logout ends the current session.
//
//	@Summary	Log out
//	@Tags		auth
//	@Success	204
//	@Router		/auth/logout [post]
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookie)
	if err == nil {
		if err := h.service.Logout(r.Context(), cookie.Value); err != nil {
			httpx.Error(w, r, err)
			return
		}
	}
	h.clearCookie(w, sessionCookie, "/")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, session Session) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure follows the PUBLIC_URL scheme, false only for local http dev
		Name:     sessionCookie,
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter, name, path string) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure follows the PUBLIC_URL scheme, false only for local http dev
		Name:     name,
		Path:     path,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) redirectToWebsite(w http.ResponseWriter, r *http.Request, path string) {
	http.Redirect(w, r, strings.TrimSuffix(h.cfg.PublicURL.String(), "/")+path, http.StatusFound)
}
