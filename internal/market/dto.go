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
	Guess *float64 `json:"guess,omitempty"`
	// OptionID is required for choice markets.
	OptionID *int64 `json:"optionId,omitempty"`
	Amount   int64  `json:"amount"             validate:"required,gt=0,lte=1000000000" example:"50"`
}

type CreateBody struct {
	Kind        string   `json:"kind"                validate:"required,oneof=binary numeric choice" enums:"binary,numeric,choice"`
	Title       string   `json:"title"               validate:"required,min=3,max=140"`
	Description string   `json:"description"         validate:"max=5000"`
	Unit        *string  `json:"unit,omitempty"      validate:"omitempty,max=16"`
	Tolerance   *float64 `json:"tolerance,omitempty" validate:"omitempty,gt=0"`
	// Options are the answers of a choice market (2 to 25).
	Options []string `json:"options,omitempty"  validate:"omitempty,max=25,dive,max=80"`
	// Tags are up to 5 labels, stored in lower case.
	Tags     []string  `json:"tags,omitempty" validate:"omitempty,max=5,dive,max=24"`
	ClosesAt time.Time `json:"closesAt"           validate:"required"`
}

type UpdateBody struct {
	Title       *string  `json:"title,omitempty"       validate:"omitempty,min=3,max=140"`
	Description *string  `json:"description,omitempty" validate:"omitempty,max=5000"`
	Unit        *string  `json:"unit,omitempty"        validate:"omitempty,max=16"`
	Tolerance   *float64 `json:"tolerance,omitempty"   validate:"omitempty,gt=0"`
	// Tags replaces all tags, an empty list removes them.
	Tags     []string   `json:"tags,omitempty" validate:"omitempty,max=5,dive,max=24"`
	ClosesAt *time.Time `json:"closesAt,omitempty"`
}

type ResolveBody struct {
	// Outcome resolves binary markets.
	Outcome *string `json:"outcome,omitempty" validate:"omitempty,oneof=yes no" enums:"yes,no"`
	// Value resolves numeric markets.
	Value *float64 `json:"value,omitempty"`
	// OptionID is the winning answer of a choice market.
	OptionID *int64  `json:"optionId,omitempty"`
	Note     *string `json:"note,omitempty"     validate:"omitempty,max=1000"`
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

// OptionResponse is one answer of a choice market.
type OptionResponse struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
	Pool  int64  `json:"pool"`
	// Probability is the implied chance of this answer (option pool / total pool).
	Probability float64 `json:"probability"`
}

// CreatorResponse is the user who created a market.
type CreatorResponse struct {
	ID          int64   `json:"id"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
}

type Response struct {
	ID          int64   `json:"id"`
	Kind        string  `json:"kind"   enums:"binary,numeric,choice"`
	Status      string  `json:"status" enums:"open,closed,resolved,cancelled"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Unit        *string `json:"unit"`
	// Tolerance: a guess this far off earns half the payout weight of a perfect guess.
	Tolerance       *float64  `json:"tolerance"`
	ClosesAt        time.Time `json:"closesAt"`
	ResolvedOutcome *string   `json:"resolvedOutcome" enums:"yes,no"`
	ResolvedValue   *float64  `json:"resolvedValue"`
	// ResolvedOptionID is the winning answer of a resolved choice market.
	ResolvedOptionID *int64     `json:"resolvedOptionId"`
	ResolutionNote   *string    `json:"resolutionNote"`
	ResolvedAt       *time.Time `json:"resolvedAt"`
	CreatedAt        time.Time  `json:"createdAt"`
	// Creator is who created the market, or suggested it if it started as a
	// suggestion. Null when that user no longer exists.
	Creator *CreatorResponse `json:"creator"`
	Pool    PoolResponse     `json:"pool"`
	// FreeStake is how much of the caller's next bet the house pays. It only
	// covers the first bet in a market, so it is 0 afterwards.
	FreeStake int64 `json:"freeStake"`
	// MyStake is what the caller has bet here in total, including the free stake.
	MyStake int64    `json:"myStake"`
	Tags    []string `json:"tags"`
	// Options lists the answers of choice markets in display order, empty otherwise.
	Options []OptionResponse `json:"options"`
}

type PositionResponse struct {
	// UserID and DisplayName are null for other users' positions until the
	// market is resolved.
	UserID      *int64   `json:"userId"`
	DisplayName *string  `json:"displayName"`
	AvatarURL   *string  `json:"avatarUrl"`
	Side        *string  `json:"side" enums:"yes,no"`
	Guess       *float64 `json:"guess"`
	OptionID    *int64   `json:"optionId"`
	OptionLabel *string  `json:"optionLabel"`
	Stake       int64    `json:"stake"`
	// FreeStake is the part of stake the house paid. It is never refunded.
	FreeStake int64  `json:"freeStake"`
	Payout    *int64 `json:"payout"`
}

type PortfolioPositionResponse struct {
	MarketID     int64     `json:"marketId"`
	MarketTitle  string    `json:"marketTitle"`
	MarketKind   string    `json:"marketKind"   enums:"binary,numeric,choice"`
	MarketStatus string    `json:"marketStatus" enums:"open,closed,resolved,cancelled"`
	ClosesAt     time.Time `json:"closesAt"`
	Unit         *string   `json:"unit"`
	Side         *string   `json:"side" enums:"yes,no"`
	Guess        *float64  `json:"guess"`
	OptionID     *int64    `json:"optionId"`
	OptionLabel  *string   `json:"optionLabel"`
	Stake        int64     `json:"stake"`
	// FreeStake is the part of stake the house paid. It is never refunded.
	FreeStake        int64    `json:"freeStake"`
	Payout           *int64   `json:"payout"`
	ResolvedOutcome  *string  `json:"resolvedOutcome" enums:"yes,no"`
	ResolvedValue    *float64 `json:"resolvedValue"`
	ResolvedOptionID *int64   `json:"resolvedOptionId"`
}

type WagerResponse struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"userId"`
	DisplayName string    `json:"displayName"`
	AvatarURL   *string   `json:"avatarUrl"`
	Side        *string   `json:"side" enums:"yes,no"`
	Guess       *float64  `json:"guess"`
	OptionID    *int64    `json:"optionId"`
	OptionLabel *string   `json:"optionLabel"`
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
	// Options maps option id to its implied probability (choice markets only).
	// Options nobody bet on yet are missing.
	Options map[int64]float64 `json:"options,omitempty"`
}

// PublicStatus exposes "closed" for markets that stopped taking bets but are
// not settled yet. The database does not store it since it depends on time.
func PublicStatus(status domain.MarketStatus, closesAt, now time.Time) string {
	if status == domain.MarketStatusOpen && !now.Before(closesAt) {
		return "closed"
	}
	return string(status)
}

// toCreator maps the joined creator columns of a market, nil when there is none.
func toCreator(id *int64, name, avatarURL *string) *CreatorResponse {
	if id == nil || name == nil {
		return nil
	}
	return &CreatorResponse{ID: *id, DisplayName: *name, AvatarURL: avatarURL}
}

// ToResponse maps a market with its pool statistics to the API representation.
// options are the answers of a choice market and nil for other kinds.
func ToResponse(
	m store.Market,
	creator *CreatorResponse,
	totalPool, yesPool, participants, freeStake, myStake int64,
	options []store.ListOptionPoolsRow,
	now time.Time,
) Response {
	probability := 0.5
	if totalPool > 0 {
		probability = float64(yesPool) / float64(totalPool)
	}
	status := PublicStatus(m.Status, m.ClosesAt, now)
	if status != string(domain.MarketStatusOpen) {
		freeStake = 0
	}
	optionResponses := make([]OptionResponse, len(options))
	for i, o := range options {
		p := 1 / float64(len(options))
		if totalPool > 0 {
			p = float64(o.Pool) / float64(totalPool)
		}
		optionResponses[i] = OptionResponse{
			ID: o.MarketOption.ID, Label: o.MarketOption.Label, Pool: o.Pool, Probability: p,
		}
	}
	return Response{
		ID:               m.ID,
		Kind:             string(m.Kind),
		Status:           status,
		Title:            m.Title,
		Description:      m.Description,
		Unit:             m.Unit,
		Tolerance:        m.Tolerance,
		ClosesAt:         m.ClosesAt,
		ResolvedOutcome:  (*string)(m.ResolvedOutcome),
		ResolvedValue:    m.ResolvedValue,
		ResolvedOptionID: m.ResolvedOptionID,
		ResolutionNote:   m.ResolutionNote,
		ResolvedAt:       m.ResolvedAt,
		CreatedAt:        m.CreatedAt,
		Creator:          creator,
		Pool: PoolResponse{
			Total:          totalPool,
			Yes:            yesPool,
			No:             totalPool - yesPool,
			YesProbability: probability,
			Participants:   participants,
		},
		FreeStake: freeStake,
		MyStake:   myStake,
		Tags:      DecodeTags(m.Tags),
		Options:   optionResponses,
	}
}
