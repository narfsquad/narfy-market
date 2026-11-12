package market

import (
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

type PlaceWagerBody struct {
	// Side is required for binary markets.
	Side *string `json:"side,omitempty" validate:"omitempty,oneof=yes no" enums:"yes,no"`
	// Guess is required for numeric markets. Top-ups must repeat the same guess.
	Guess  *float64 `json:"guess,omitempty"`
	Amount int64    `json:"amount"          validate:"required,gt=0,lte=1000000000" example:"50"`
}

type CreateBody struct {
	Kind        string    `json:"kind"                validate:"required,oneof=binary numeric" enums:"binary,numeric"`
	Title       string    `json:"title"               validate:"required,min=3,max=140"`
	Description string    `json:"description"         validate:"max=5000"`
	Unit        *string   `json:"unit,omitempty"      validate:"omitempty,max=16"`
	Tolerance   *float64  `json:"tolerance,omitempty" validate:"omitempty,gt=0"`
	ClosesAt    time.Time `json:"closesAt"            validate:"required"`
}

type UpdateBody struct {
	Title       *string    `json:"title,omitempty"       validate:"omitempty,min=3,max=140"`
	Description *string    `json:"description,omitempty" validate:"omitempty,max=5000"`
	Unit        *string    `json:"unit,omitempty"        validate:"omitempty,max=16"`
	Tolerance   *float64   `json:"tolerance,omitempty"   validate:"omitempty,gt=0"`
	ClosesAt    *time.Time `json:"closesAt,omitempty"`
}

type ResolveBody struct {
	// Outcome resolves binary markets.
	Outcome *string `json:"outcome,omitempty" validate:"omitempty,oneof=yes no" enums:"yes,no"`
	// Value resolves numeric markets.
	Value *float64 `json:"value,omitempty"`
	Note  *string  `json:"note,omitempty"    validate:"omitempty,max=1000"`
}

type CancelBody struct {
	Note *string `json:"note,omitempty" validate:"omitempty,max=1000"`
}

type PoolResponse struct {
	Total int64 `json:"total"`
	Yes   int64 `json:"yes"`
	No    int64 `json:"no"`
	// YesProbability is the implied chance of YES (yes pool / total pool).
	YesProbability float64 `json:"yesProbability"`
	Participants   int64   `json:"participants"`
}

type Response struct {
	ID          int64   `json:"id"`
	Kind        string  `json:"kind"   enums:"binary,numeric"`
	Status      string  `json:"status" enums:"open,closed,resolved,cancelled"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Unit        *string `json:"unit"`
	// Tolerance: a guess this far off earns half the payout weight of a perfect guess.
	Tolerance       *float64     `json:"tolerance"`
	ClosesAt        time.Time    `json:"closesAt"`
	ResolvedOutcome *string      `json:"resolvedOutcome" enums:"yes,no"`
	ResolvedValue   *float64     `json:"resolvedValue"`
	ResolutionNote  *string      `json:"resolutionNote"`
	ResolvedAt      *time.Time   `json:"resolvedAt"`
	CreatedAt       time.Time    `json:"createdAt"`
	Pool            PoolResponse `json:"pool"`
}

type PositionResponse struct {
	UserID      int64    `json:"userId"`
	DisplayName string   `json:"displayName"`
	AvatarURL   *string  `json:"avatarUrl"`
	Side        *string  `json:"side" enums:"yes,no"`
	Guess       *float64 `json:"guess"`
	Stake       int64    `json:"stake"`
	Payout      *int64   `json:"payout"`
}

type PortfolioPositionResponse struct {
	MarketID        int64     `json:"marketId"`
	MarketTitle     string    `json:"marketTitle"`
	MarketKind      string    `json:"marketKind"   enums:"binary,numeric"`
	MarketStatus    string    `json:"PublicStatus" enums:"open,closed,resolved,cancelled"`
	ClosesAt        time.Time `json:"closesAt"`
	Unit            *string   `json:"unit"`
	Side            *string   `json:"side" enums:"yes,no"`
	Guess           *float64  `json:"guess"`
	Stake           int64     `json:"stake"`
	Payout          *int64    `json:"payout"`
	ResolvedOutcome *string   `json:"resolvedOutcome" enums:"yes,no"`
	ResolvedValue   *float64  `json:"resolvedValue"`
}

type WagerResponse struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"userId"`
	DisplayName string    `json:"displayName"`
	AvatarURL   *string   `json:"avatarUrl"`
	Side        *string   `json:"side" enums:"yes,no"`
	Guess       *float64  `json:"guess"`
	Amount      int64     `json:"amount"`
	CreatedAt   time.Time `json:"createdAt"`
}

type PlaceWagerResponse struct {
	WagerID int64 `json:"wagerId"`
	Balance int64 `json:"balance"`
	// Replayed is true when the idempotency key was already used and nothing was booked.
	Replayed bool `json:"replayed"`
}

type HistoryPointResponse struct {
	Time           time.Time `json:"t"`
	YesProbability float64   `json:"yesProbability"`
	TotalPool      int64     `json:"totalPool"`
}

// PublicStatus exposes "closed" for markets that stopped taking bets but are
// not settled yet. The database does not store it since it depends on time.
func PublicStatus(status domain.MarketStatus, closesAt, now time.Time) string {
	if status == domain.MarketStatusOpen && !now.Before(closesAt) {
		return "closed"
	}
	return string(status)
}

// ToResponse maps a market with its pool statistics to the API representation.
func ToResponse(m store.Market, totalPool, yesPool, participants int64, now time.Time) Response {
	probability := 0.5
	if totalPool > 0 {
		probability = float64(yesPool) / float64(totalPool)
	}
	return Response{
		ID:              m.ID,
		Kind:            string(m.Kind),
		Status:          PublicStatus(m.Status, m.ClosesAt, now),
		Title:           m.Title,
		Description:     m.Description,
		Unit:            m.Unit,
		Tolerance:       m.Tolerance,
		ClosesAt:        m.ClosesAt,
		ResolvedOutcome: (*string)(m.ResolvedOutcome),
		ResolvedValue:   m.ResolvedValue,
		ResolutionNote:  m.ResolutionNote,
		ResolvedAt:      m.ResolvedAt,
		CreatedAt:       m.CreatedAt,
		Pool: PoolResponse{
			Total:          totalPool,
			Yes:            yesPool,
			No:             totalPool - yesPool,
			YesProbability: probability,
			Participants:   participants,
		},
	}
}
