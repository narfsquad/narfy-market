package market

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

// Suggestions are markets proposed by users that admins still have to
// review. Approving one creates the market.

// SuggestionDraft is a market proposed by a user.
type SuggestionDraft struct {
	Kind        domain.MarketKind
	Title       string
	Description string
	Unit        *string
	Tolerance   *float64
	Options     []string
	Tags        []string
	ClosesAt    *time.Time
}

// SuggestionPatch is an admin edit of a pending suggestion.
type SuggestionPatch struct {
	Kind        *domain.MarketKind
	Title       *string
	Description *string
	Unit        *string
	Tolerance   *float64
	// Options replaces all answers when not nil.
	Options []string
	// Tags replaces all tags when not nil.
	Tags     []string
	ClosesAt *time.Time
}

func (s *Service) Suggest(ctx context.Context, userID int64, draft SuggestionDraft) (store.MarketRequest, error) {
	if !draft.Kind.Valid() {
		return store.MarketRequest{}, apperr.Invalid("invalid_kind", "kind must be binary, numeric or choice")
	}
	// Tolerance is optional for suggestions, admins can fill it in on review.
	if draft.Kind != domain.MarketKindNumeric && draft.Tolerance != nil {
		return store.MarketRequest{}, apperr.Invalid("tolerance_not_allowed", "only numeric markets have a tolerance")
	}
	options, err := encodeOptions(draft.Kind, draft.Options)
	if err != nil {
		return store.MarketRequest{}, err
	}
	tags, err := encodeTags(draft.Tags)
	if err != nil {
		return store.MarketRequest{}, err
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
		Options:     options,
		Unit:        draft.Unit,
		Tolerance:   draft.Tolerance,
		Tags:        tags,
		ClosesAt:    draft.ClosesAt,
	})
}

// encodeOptions validates the answers of a choice suggestion and stores them
// as a JSON array.
func encodeOptions(kind domain.MarketKind, options []string) (*string, error) {
	normalized, err := normalizeOptions(kind, options)
	if err != nil || normalized == nil {
		return nil, err
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("encode options: %w", err)
	}
	encoded := string(raw)
	return &encoded, nil
}

// DecodeOptions reads the JSON answers of a suggestion.
func DecodeOptions(raw *string) []string {
	options := []string{}
	if raw != nil {
		_ = json.Unmarshal([]byte(*raw), &options)
	}
	return options
}

func (s *Service) MySuggestions(ctx context.Context, userID int64) ([]store.ListUserMarketRequestsRow, error) {
	return s.store.ListUserMarketRequests(ctx, userID)
}

func (s *Service) Suggestions(ctx context.Context, status *domain.RequestStatus) ([]store.ListMarketRequestsRow, error) {
	return s.store.ListMarketRequests(ctx, (*string)(status))
}

func (s *Service) UpdateSuggestion(ctx context.Context, id int64, patch SuggestionPatch) (store.MarketRequest, error) {
	if patch.Kind != nil && !patch.Kind.Valid() {
		return store.MarketRequest{}, apperr.Invalid("invalid_kind", "kind must be binary, numeric or choice")
	}
	tags, err := encodeTagsPatch(patch.Tags)
	if err != nil {
		return store.MarketRequest{}, err
	}
	var updated store.MarketRequest
	err = s.store.InTx(ctx, func(q *store.Queries) error {
		request, err := pendingSuggestion(ctx, q, id)
		if err != nil {
			return err
		}
		var options *string
		if patch.Options != nil {
			kind := request.Kind
			if patch.Kind != nil {
				kind = *patch.Kind
			}
			// Only choice markets keep answers, for other kinds they are ignored.
			if kind == domain.MarketKindChoice {
				if options, err = encodeOptions(kind, patch.Options); err != nil {
					return err
				}
			}
		}
		updated, err = q.UpdateMarketRequest(ctx, store.UpdateMarketRequestParams{
			ID:          id,
			Kind:        (*string)(patch.Kind),
			Title:       patch.Title,
			Description: patch.Description,
			Options:     options,
			Unit:        patch.Unit,
			Tolerance:   patch.Tolerance,
			Tags:        tags,
			ClosesAt:    patch.ClosesAt,
		})
		return err
	})
	return updated, err
}

// ApproveSuggestion turns a pending suggestion into a live market. closesAt overrides the
// requested closing time, at least one of both must be set.
func (s *Service) ApproveSuggestion(ctx context.Context, id, reviewerID int64, closesAt *time.Time, note *string) (store.Market, error) {
	var created store.Market
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		request, err := pendingSuggestion(ctx, q, id)
		if err != nil {
			return err
		}
		if closesAt == nil {
			closesAt = request.ClosesAt
		}
		if closesAt == nil {
			return apperr.Invalid("closes_at_required", "set a closing time before approving")
		}

		draft := Draft{
			Kind:        request.Kind,
			Title:       request.Title,
			Description: request.Description,
			Unit:        request.Unit,
			Tolerance:   request.Tolerance,
			Tags:        DecodeTags(request.Tags),
			ClosesAt:    *closesAt,
		}
		if request.Kind == domain.MarketKindChoice {
			draft.Options = DecodeOptions(request.Options)
		}
		created, err = s.createMarket(ctx, q, request.RequestedBy, draft)
		if err != nil {
			return err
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
	if err != nil {
		return store.Market{}, err
	}
	s.announceOpened(ctx, created)
	return created, nil
}

func (s *Service) RejectSuggestion(ctx context.Context, id, reviewerID int64, note *string) (store.MarketRequest, error) {
	var request store.MarketRequest
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		if _, err := pendingSuggestion(ctx, q, id); err != nil {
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

func pendingSuggestion(ctx context.Context, q *store.Queries, id int64) (store.MarketRequest, error) {
	request, err := q.GetMarketRequest(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return request, ErrSuggestionNotFound
	}
	if err != nil {
		return request, fmt.Errorf("get request: %w", err)
	}
	if request.Status != domain.RequestStatusPending {
		return request, ErrSuggestionNotPending
	}
	return request, nil
}
