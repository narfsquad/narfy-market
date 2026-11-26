package auth

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrUnauthenticated = apperr.New(apperr.KindUnauthenticated, "unauthenticated", "you need to log in first")
	ErrForbidden       = apperr.New(apperr.KindForbidden, "forbidden", "only admins can do that")
	ErrNotGuildMember  = apperr.New(apperr.KindForbidden, "not_guild_member", "only members of the Narfsquad Discord can log in")
)
