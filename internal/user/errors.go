package user

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var ErrUserNotFound = apperr.New(apperr.KindNotFound, "user_not_found", "user does not exist")
