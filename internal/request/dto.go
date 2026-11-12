package request

import (
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/store"
)

type CreateBody struct {
	Kind        string     `json:"kind"                validate:"required,oneof=binary numeric" enums:"binary,numeric"`
	Title       string     `json:"title"               validate:"required,min=3,max=140"`
	Description string     `json:"description"         validate:"max=5000"`
	Unit        *string    `json:"unit,omitempty"      validate:"omitempty,max=16"`
	Tolerance   *float64   `json:"tolerance,omitempty" validate:"omitempty,gt=0"`
	ClosesAt    *time.Time `json:"closesAt,omitempty"`
}

type UpdateBody struct {
	Kind        *string    `json:"kind,omitempty"        validate:"omitempty,oneof=binary numeric" enums:"binary,numeric"`
	Title       *string    `json:"title,omitempty"       validate:"omitempty,min=3,max=140"`
	Description *string    `json:"description,omitempty" validate:"omitempty,max=5000"`
	Unit        *string    `json:"unit,omitempty"        validate:"omitempty,max=16"`
	Tolerance   *float64   `json:"tolerance,omitempty"   validate:"omitempty,gt=0"`
	ClosesAt    *time.Time `json:"closesAt,omitempty"`
}

type ApproveBody struct {
	// ClosesAt overrides the closing time suggested by the requester.
	ClosesAt *time.Time `json:"closesAt,omitempty"`
	Note     *string    `json:"note,omitempty"     validate:"omitempty,max=1000"`
}

type RejectBody struct {
	Note *string `json:"note,omitempty" validate:"omitempty,max=1000"`
}

type Response struct {
	ID            int64      `json:"id"`
	Kind          string     `json:"kind"   enums:"binary,numeric"`
	Status        string     `json:"status" enums:"pending,approved,rejected"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Unit          *string    `json:"unit"`
	Tolerance     *float64   `json:"tolerance"`
	ClosesAt      *time.Time `json:"closesAt"`
	RequestedBy   int64      `json:"requestedBy"`
	RequesterName string     `json:"requesterName"`
	ReviewNote    *string    `json:"reviewNote"`
	ReviewedAt    *time.Time `json:"reviewedAt"`
	MarketID      *int64     `json:"marketId"`
	CreatedAt     time.Time  `json:"createdAt"`
}

func toResponse(r store.MarketRequest, requesterName string) Response {
	return Response{
		ID:            r.ID,
		Kind:          string(r.Kind),
		Status:        string(r.Status),
		Title:         r.Title,
		Description:   r.Description,
		Unit:          r.Unit,
		Tolerance:     r.Tolerance,
		ClosesAt:      r.ClosesAt,
		RequestedBy:   r.RequestedBy,
		RequesterName: requesterName,
		ReviewNote:    r.ReviewNote,
		ReviewedAt:    r.ReviewedAt,
		MarketID:      r.MarketID,
		CreatedAt:     r.CreatedAt,
	}
}
