// Package domain holds transport independent business errors.
//
// Services return these errors and the HTTP layer translates their Kind into
// a status code, so no service ever has to know about HTTP.
package domain

import "fmt"

// Kind classifies an error for the transport layer.
type Kind int

const (
	KindInvalid Kind = iota + 1
	KindNotFound
	KindConflict
	KindUnprocessable
	KindUnauthenticated
	KindForbidden
)

// Error is a business rule violation with a stable machine readable code.
type Error struct {
	Kind    Kind
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Invalid creates a validation error for input that breaks a business rule.
func Invalid(code, message string) *Error {
	return &Error{Kind: KindInvalid, Code: code, Message: message}
}

var (
	ErrUnauthenticated = &Error{Kind: KindUnauthenticated, Code: "unauthenticated", Message: "you need to log in first"}
	ErrForbidden       = &Error{Kind: KindForbidden, Code: "forbidden", Message: "only admins can do that"}
	ErrNotGuildMember  = &Error{Kind: KindForbidden, Code: "not_guild_member", Message: "only members of the Narfsquad Discord can log in"}

	ErrUserNotFound       = &Error{Kind: KindNotFound, Code: "user_not_found", Message: "user does not exist"}
	ErrMarketNotFound     = &Error{Kind: KindNotFound, Code: "market_not_found", Message: "market does not exist"}
	ErrOptionNotFound     = &Error{Kind: KindNotFound, Code: "option_not_found", Message: "this answer does not belong to the market"}
	ErrSuggestionNotFound = &Error{Kind: KindNotFound, Code: "request_not_found", Message: "suggestion does not exist"}

	ErrMarketClosed         = &Error{Kind: KindConflict, Code: "market_closed", Message: "this market no longer accepts bets"}
	ErrMarketNotOpen        = &Error{Kind: KindConflict, Code: "market_not_open", Message: "this market is already settled"}
	ErrSuggestionNotPending = &Error{Kind: KindConflict, Code: "request_not_pending", Message: "this suggestion was already reviewed"}
	ErrIdempotencyConflict  = &Error{Kind: KindConflict, Code: "idempotency_conflict", Message: "idempotency key was already used for a different bet"}

	ErrInsufficientFunds = &Error{Kind: KindUnprocessable, Code: "insufficient_funds", Message: "you do not have enough Copium"}
	ErrGuessLocked       = &Error{Kind: KindUnprocessable, Code: "guess_locked", Message: "your guess is locked in, you can only add more Copium to it"}
)
