package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

type contextKey struct{}

var userKey contextKey

// CurrentUser returns the logged in user. Only call it behind RequireUser.
func CurrentUser(r *http.Request) store.User {
	user, _ := r.Context().Value(userKey).(store.User)
	return user
}

// RequireUser resolves the session cookie and rejects anonymous requests.
func (h *Handler) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			httpx.Error(w, r, ErrUnauthenticated)
			return
		}
		user, err := h.service.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, ErrUnauthenticated) {
			h.clearCookie(w, sessionCookie, "/")
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, user)))
	})
}

// RequireAdmin rejects users without the admin flag. Use it behind RequireUser.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !CurrentUser(r).IsAdmin {
			httpx.Error(w, r, ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
