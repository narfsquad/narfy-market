package market

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrMarketNotFound     = apperr.New(apperr.KindNotFound, "market_not_found", "market does not exist")
	ErrOptionNotFound     = apperr.New(apperr.KindNotFound, "option_not_found", "this answer does not belong to the market")
	ErrSuggestionNotFound = apperr.New(apperr.KindNotFound, "request_not_found", "suggestion does not exist")

	ErrMarketClosed         = apperr.New(apperr.KindConflict, "market_closed", "this market no longer accepts bets")
	ErrMarketNotOpen        = apperr.New(apperr.KindConflict, "market_not_open", "this market is already settled")
	ErrSuggestionNotPending = apperr.New(apperr.KindConflict, "request_not_pending", "this suggestion was already reviewed")
	ErrIdempotencyConflict  = apperr.New(apperr.KindConflict, "idempotency_conflict", "idempotency key was already used for a different bet")

	ErrInsufficientFunds = apperr.New(apperr.KindUnprocessable, "insufficient_funds", "you do not have enough Copium")
	ErrGuessLocked       = apperr.New(apperr.KindUnprocessable, "guess_locked", "your guess is locked in, you can only add more Copium to it")
)
