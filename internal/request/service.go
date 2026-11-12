package request

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/store"
)

// Service handles suggested markets and their review.
type Service struct {
	store   *store.Store
	markets *market.Service
}

func NewService(st *store.Store, markets *market.Service) *Service {
	return &Service{store: st, markets: markets}
}

type Draft struct {
	Kind        domain.MarketKind
	Title       string
	Description string
	Unit        *string
	Tolerance   *float64
	ClosesAt    *time.Time
}

type Patch struct {
	Kind        *domain.MarketKind
	Title       *string
	Description *string
	Unit        *string
	Tolerance   *float64
	ClosesAt    *time.Time
}

func (s *Service) Create(ctx context.Context, userID int64, draft Draft) (store.MarketRequest, error) {
	if !draft.Kind.Valid() {
		return store.MarketRequest{}, domain.Invalid("invalid_kind", "kind must be binary or numeric")
	}
	// Tolerance is optional for requests, admins can fill it in on review.
	if draft.Kind == domain.MarketKindBinary && draft.Tolerance != nil {
		return store.MarketRequest{}, domain.Invalid("tolerance_not_allowed", "yes/no markets do not have a tolerance")
	}
	if draft.ClosesAt != nil {
		utc := draft.ClosesAt.UTC()
		draft.ClosesAt = &utc
	}
	return s.store.CreateMarketRequest(ctx, store.CreateMarketRequestParams{
		RequestedBy: userID,
		Kind:        draft.Kind,
		Title:       strings.TrimSpace(draft.Title),
		Description: strings.TrimSpace(draft.Description),
		Unit:        draft.Unit,
		Tolerance:   draft.Tolerance,
		ClosesAt:    draft.ClosesAt,
	})
}

func (s *Service) ListMine(ctx context.Context, userID int64) ([]store.ListUserMarketRequestsRow, error) {
	return s.store.ListUserMarketRequests(ctx, userID)
}

func (s *Service) List(ctx context.Context, status *domain.RequestStatus) ([]store.ListMarketRequestsRow, error) {
	return s.store.ListMarketRequests(ctx, (*string)(status))
}

func (s *Service) Update(ctx context.Context, id int64, patch Patch) (store.MarketRequest, error) {
	if patch.Kind != nil && !patch.Kind.Valid() {
		return store.MarketRequest{}, domain.Invalid("invalid_kind", "kind must be binary or numeric")
	}
	var updated store.MarketRequest
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		if _, err := pendingRequest(ctx, q, id); err != nil {
			return err
		}
		var err error
		updated, err = q.UpdateMarketRequest(ctx, store.UpdateMarketRequestParams{
			ID:          id,
			Kind:        (*string)(patch.Kind),
			Title:       patch.Title,
			Description: patch.Description,
			Unit:        patch.Unit,
			Tolerance:   patch.Tolerance,
			ClosesAt:    patch.ClosesAt,
		})
		return err
	})
	return updated, err
}

// Approve turns a pending request into a live market. closesAt overrides the
// requested closing time, at least one of both must be set.
func (s *Service) Approve(ctx context.Context, id, reviewerID int64, closesAt *time.Time, note *string) (store.Market, error) {
	var created store.Market
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		request, err := pendingRequest(ctx, q, id)
		if err != nil {
			return err
		}
		if closesAt == nil {
			closesAt = request.ClosesAt
		}
		if closesAt == nil {
			return domain.Invalid("closes_at_required", "set a closing time before approving")
		}

		draft := market.Draft{
			Kind:        request.Kind,
			Title:       request.Title,
			Description: request.Description,
			Unit:        request.Unit,
			Tolerance:   request.Tolerance,
			ClosesAt:    *closesAt,
		}
		if err := s.markets.ValidateDraft(draft); err != nil {
			return err
		}
		created, err = q.CreateMarket(ctx, store.CreateMarketParams{
			Kind:        draft.Kind,
			Title:       draft.Title,
			Description: draft.Description,
			Unit:        draft.Unit,
			Tolerance:   draft.Tolerance,
			ClosesAt:    draft.ClosesAt.UTC(),
			CreatedBy:   &request.RequestedBy,
		})
		if err != nil {
			return fmt.Errorf("create market: %w", err)
		}

		_, err = q.ReviewMarketRequest(ctx, store.ReviewMarketRequestParams{
			ID:         id,
			Status:     domain.RequestStatusApproved,
			ReviewNote: note,
			ReviewedBy: &reviewerID,
			MarketID:   &created.ID,
		})
		return err
	})
	return created, err
}

func (s *Service) Reject(ctx context.Context, id, reviewerID int64, note *string) (store.MarketRequest, error) {
	var request store.MarketRequest
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		if _, err := pendingRequest(ctx, q, id); err != nil {
			return err
		}
		var err error
		request, err = q.ReviewMarketRequest(ctx, store.ReviewMarketRequestParams{
			ID:         id,
			Status:     domain.RequestStatusRejected,
			ReviewNote: note,
			ReviewedBy: &reviewerID,
		})
		return err
	})
	return request, err
}

func pendingRequest(ctx context.Context, q *store.Queries, id int64) (store.MarketRequest, error) {
	request, err := q.GetMarketRequest(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return request, domain.ErrRequestNotFound
	}
	if err != nil {
		return request, fmt.Errorf("get request: %w", err)
	}
	if request.Status != domain.RequestStatusPending {
		return request, domain.ErrRequestNotPending
	}
	return request, nil
}
