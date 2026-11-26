// Package domain holds the enum types shared by the store and the features.
package domain

// The database stores these as TEXT guarded by CHECK constraints. sqlc maps
// the columns onto these types (see sqlc.yaml), so the rest of the code never
// handles raw strings.

type MarketKind string

const (
	MarketKindBinary  MarketKind = "binary"
	MarketKindNumeric MarketKind = "numeric"
	// MarketKindChoice markets have 2 or more fixed answers, exactly one wins.
	MarketKindChoice MarketKind = "choice"
)

func (k MarketKind) Valid() bool {
	return k == MarketKindBinary || k == MarketKindNumeric || k == MarketKindChoice
}

type MarketStatus string

const (
	MarketStatusOpen      MarketStatus = "open"
	MarketStatusResolved  MarketStatus = "resolved"
	MarketStatusCancelled MarketStatus = "cancelled"
)

func (s MarketStatus) Valid() bool {
	return s == MarketStatusOpen || s == MarketStatusResolved || s == MarketStatusCancelled
}

type BetSide string

const (
	BetSideYes BetSide = "yes"
	BetSideNo  BetSide = "no"
)

type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "pending"
	RequestStatusApproved RequestStatus = "approved"
	RequestStatusRejected RequestStatus = "rejected"
)

func (s RequestStatus) Valid() bool {
	return s == RequestStatusPending || s == RequestStatusApproved || s == RequestStatusRejected
}

type LedgerReason string

const (
	LedgerReasonSignupBonus LedgerReason = "signup_bonus"
	LedgerReasonWager       LedgerReason = "wager"
	LedgerReasonPayout      LedgerReason = "payout"
	LedgerReasonRefund      LedgerReason = "refund"
	LedgerReasonAdminGrant  LedgerReason = "admin_grant"
)
