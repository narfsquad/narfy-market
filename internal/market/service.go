package market

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

const recentWagerLimit = 50

// Service runs markets: creation, betting and settlement.
type Service struct {
	store   *store.Store
	metrics *metrics.Metrics
	now     func() time.Time
}

func NewService(st *store.Store, m *metrics.Metrics) *Service {
	return &Service{store: st, metrics: m, now: time.Now}
}

// Draft describes a market to create, used by admins directly and when
// approving a request.
type Draft struct {
	Kind        domain.MarketKind
	Title       string
	Description string
	Unit        *string
	Tolerance   *float64
	ClosesAt    time.Time
}

type Patch struct {
	Title       *string
	Description *string
	Unit        *string
	Tolerance   *float64
	ClosesAt    *time.Time
}

type PlaceWagerInput struct {
	MarketID       int64
	UserID         int64
	Side           *domain.BetSide
	Guess          *float64
	Amount         int64
	IdempotencyKey uuid.UUID
}

type WagerResult struct {
	Wager    store.Wager
	Balance  int64
	Replayed bool
}

type Resolution struct {
	Outcome *domain.BetSide
	Value   *float64
	Note    *string
}

func (s *Service) List(ctx context.Context, status *domain.MarketStatus) ([]store.ListMarketsWithStatsRow, error) {
	return s.store.ListMarketsWithStats(ctx, (*string)(status))
}

func (s *Service) Get(ctx context.Context, id int64) (store.GetMarketWithStatsRow, error) {
	market, err := s.store.GetMarketWithStats(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return market, domain.ErrMarketNotFound
	}
	return market, err
}

func (s *Service) History(ctx context.Context, id int64) ([]store.MarketHistoryRow, error) {
	return s.store.MarketHistory(ctx, id)
}

func (s *Service) Positions(ctx context.Context, id int64) ([]store.ListMarketPositionsRow, error) {
	return s.store.ListMarketPositions(ctx, id)
}

// UserPositions lists every market the user has a stake in.
func (s *Service) UserPositions(ctx context.Context, userID int64) ([]store.ListUserPositionsRow, error) {
	return s.store.ListUserPositions(ctx, userID)
}

func (s *Service) RecentWagers(ctx context.Context, id int64) ([]store.ListRecentWagersRow, error) {
	return s.store.ListRecentWagers(ctx, store.ListRecentWagersParams{MarketID: id, RowLimit: recentWagerLimit})
}

func (s *Service) Create(ctx context.Context, createdBy int64, draft Draft) (store.Market, error) {
	if err := s.ValidateDraft(draft); err != nil {
		return store.Market{}, err
	}
	return s.store.CreateMarket(ctx, store.CreateMarketParams{
		Kind:        draft.Kind,
		Title:       strings.TrimSpace(draft.Title),
		Description: strings.TrimSpace(draft.Description),
		Unit:        draft.Unit,
		Tolerance:   draft.Tolerance,
		ClosesAt:    draft.ClosesAt.UTC(),
		CreatedBy:   &createdBy,
	})
}

func (s *Service) Update(ctx context.Context, id int64, patch Patch) (store.Market, error) {
	if patch.ClosesAt != nil && !patch.ClosesAt.After(s.now()) {
		return store.Market{}, domain.Invalid("closes_at_in_past", "closing time must be in the future")
	}
	if patch.ClosesAt != nil {
		utc := patch.ClosesAt.UTC()
		patch.ClosesAt = &utc
	}
	var market store.Market
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		if _, err := openMarket(ctx, q, id); err != nil {
			return err
		}
		var err error
		market, err = q.UpdateMarket(ctx, store.UpdateMarketParams{
			ID:          id,
			Title:       patch.Title,
			Description: patch.Description,
			Unit:        patch.Unit,
			Tolerance:   patch.Tolerance,
			ClosesAt:    patch.ClosesAt,
		})
		return err
	})
	return market, err
}

// PlaceWager moves Copium from the user into a market. Everything happens in
// one serialized write transaction: the market cannot be settled meanwhile,
// the balance check and debit are a single conditional UPDATE, and an
// idempotency key makes retries of the same request harmless.
func (s *Service) PlaceWager(ctx context.Context, in PlaceWagerInput) (WagerResult, error) {
	var result WagerResult
	var kind domain.MarketKind
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		previous, err := q.GetWagerByIdempotencyKey(ctx, store.GetWagerByIdempotencyKeyParams{
			UserID: in.UserID, IdempotencyKey: in.IdempotencyKey,
		})
		if err == nil {
			return replayWager(ctx, q, in, previous, &result)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("lookup idempotency key: %w", err)
		}

		market, err := q.GetMarket(ctx, in.MarketID)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrMarketNotFound
		}
		if err != nil {
			return fmt.Errorf("get market: %w", err)
		}
		if err := s.validateWager(market, in); err != nil {
			return err
		}
		kind = market.Kind

		balance, err := q.DebitUser(ctx, store.DebitUserParams{ID: in.UserID, Amount: in.Amount})
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInsufficientFunds
		}
		if err != nil {
			return fmt.Errorf("debit user: %w", err)
		}

		wager, err := q.CreateWager(ctx, store.CreateWagerParams{
			MarketID:       in.MarketID,
			UserID:         in.UserID,
			Side:           in.Side,
			Guess:          in.Guess,
			Amount:         in.Amount,
			IdempotencyKey: in.IdempotencyKey,
		})
		if err != nil {
			return fmt.Errorf("create wager: %w", err)
		}

		_, err = q.AddToPosition(ctx, store.AddToPositionParams{
			MarketID: in.MarketID,
			UserID:   in.UserID,
			Side:     in.Side,
			Guess:    in.Guess,
			Stake:    in.Amount,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrGuessLocked
		}
		if err != nil {
			return fmt.Errorf("update position: %w", err)
		}

		err = q.CreateLedgerEntry(ctx, store.CreateLedgerEntryParams{
			UserID:       in.UserID,
			MarketID:     &in.MarketID,
			WagerID:      &wager.ID,
			Delta:        -in.Amount,
			Reason:       domain.LedgerReasonWager,
			BalanceAfter: balance,
		})
		if err != nil {
			return fmt.Errorf("write ledger: %w", err)
		}
		result = WagerResult{Wager: wager, Balance: balance}
		return nil
	})
	if err != nil {
		return WagerResult{}, err
	}
	if !result.Replayed {
		s.metrics.WagerPlaced(string(kind), in.Amount)
	}
	return result, nil
}

func (s *Service) validateWager(market store.Market, in PlaceWagerInput) error {
	if market.Status != domain.MarketStatusOpen || !s.now().Before(market.ClosesAt) {
		return domain.ErrMarketClosed
	}
	if in.Amount <= 0 {
		return domain.Invalid("invalid_amount", "you have to bet at least 1 Copium")
	}
	if market.Kind == domain.MarketKindBinary && (in.Side == nil || in.Guess != nil) {
		return domain.Invalid("side_required", "pick yes or no for this market")
	}
	if market.Kind == domain.MarketKindNumeric && (in.Guess == nil || in.Side != nil) {
		return domain.Invalid("guess_required", "enter a guess for this market")
	}
	if in.Guess != nil && (math.IsNaN(*in.Guess) || math.IsInf(*in.Guess, 0)) {
		return domain.Invalid("invalid_guess", "your guess must be a real number")
	}
	return nil
}

// ValidateDraft checks the business rules for a new market.
func (s *Service) ValidateDraft(draft Draft) error {
	if !draft.Kind.Valid() {
		return domain.Invalid("invalid_kind", "kind must be binary or numeric")
	}
	if !draft.ClosesAt.After(s.now()) {
		return domain.Invalid("closes_at_in_past", "closing time must be in the future")
	}
	if draft.Kind == domain.MarketKindNumeric && (draft.Tolerance == nil || *draft.Tolerance <= 0) {
		return domain.Invalid("tolerance_required", "numeric markets need a positive tolerance")
	}
	if draft.Kind == domain.MarketKindBinary && draft.Tolerance != nil {
		return domain.Invalid("tolerance_not_allowed", "yes/no markets do not have a tolerance")
	}
	return nil
}

// openMarket loads a market that can still be changed or settled.
func openMarket(ctx context.Context, q *store.Queries, id int64) (store.Market, error) {
	market, err := q.GetMarket(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return market, domain.ErrMarketNotFound
	}
	if err != nil {
		return market, fmt.Errorf("get market: %w", err)
	}
	if market.Status != domain.MarketStatusOpen {
		return market, domain.ErrMarketNotOpen
	}
	return market, nil
}

func replayWager(
	ctx context.Context,
	q *store.Queries,
	in PlaceWagerInput,
	previous store.Wager,
	result *WagerResult,
) error {
	if previous.MarketID != in.MarketID || previous.Amount != in.Amount {
		return domain.ErrIdempotencyConflict
	}
	user, err := q.GetUser(ctx, in.UserID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	*result = WagerResult{Wager: previous, Balance: user.Balance, Replayed: true}
	return nil
}
