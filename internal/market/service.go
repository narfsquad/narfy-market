package market

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

const (
	recentWagerLimit = 50
	minOptions       = 2
	// maxOptions is repeated in the validate tags of the request bodies.
	maxOptions      = 25
	maxOptionLength = 80
)

// Config holds the rules of the house.
type Config struct {
	// FreeStake is what the house adds to the first wager of every user in a
	// market. 0 turns it off.
	FreeStake int64
	// Notifier announces opened and resolved markets. Nil turns it off.
	Notifier *Notifier
}

// Service runs markets: creation, betting and settlement.
type Service struct {
	store   *store.Store
	metrics *metrics.Metrics
	cfg     Config
	now     func() time.Time
}

func NewService(st *store.Store, m *metrics.Metrics, cfg Config) *Service {
	return &Service{store: st, metrics: m, cfg: cfg, now: time.Now}
}

// Draft describes a market to create, used by admins directly and when
// approving a request.
type Draft struct {
	Kind        domain.MarketKind
	Title       string
	Description string
	Unit        *string
	Tolerance   *float64
	// Options are the answers of a choice market, in display order.
	Options  []string
	Tags     []string
	ClosesAt time.Time
}

type Patch struct {
	Title       *string
	Description *string
	Unit        *string
	Tolerance   *float64
	// Tags replaces all tags when not nil.
	Tags     []string
	ClosesAt *time.Time
}

type PlaceWagerInput struct {
	MarketID       int64
	UserID         int64
	Side           *domain.BetSide
	Guess          *float64
	OptionID       *int64
	Amount         int64
	IdempotencyKey uuid.UUID
}

type WagerResult struct {
	Wager    store.Wager
	Balance  int64
	Replayed bool
}

type Resolution struct {
	Outcome  *domain.BetSide
	Value    *float64
	OptionID *int64
	Note     *string
}

func (s *Service) List(ctx context.Context, status *domain.MarketStatus, viewerID int64) ([]store.ListMarketsWithStatsRow, error) {
	return s.store.ListMarketsWithStats(ctx, store.ListMarketsWithStatsParams{
		ViewerID: viewerID, Status: (*string)(status),
	})
}

// FreeStake is what the house would add to the next wager of a user.
func (s *Service) FreeStake(hasBet bool) int64 {
	if hasBet {
		return 0
	}
	return s.cfg.FreeStake
}

func (s *Service) Get(ctx context.Context, id, viewerID int64) (store.GetMarketWithStatsRow, error) {
	market, err := s.store.GetMarketWithStats(ctx, store.GetMarketWithStatsParams{ViewerID: viewerID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return market, ErrMarketNotFound
	}
	return market, err
}

// OptionPools returns the answers of choice markets with their pools, keyed by
// market. Pass nil to load the options of every market.
func (s *Service) OptionPools(ctx context.Context, marketID *int64) (map[int64][]store.ListOptionPoolsRow, error) {
	rows, err := s.store.ListOptionPools(ctx, marketID)
	if err != nil {
		return nil, err
	}
	result := make(map[int64][]store.ListOptionPoolsRow)
	for _, row := range rows {
		result[row.MarketOption.MarketID] = append(result[row.MarketOption.MarketID], row)
	}
	return result, nil
}

func (s *Service) History(ctx context.Context, id int64) ([]store.MarketHistoryRow, error) {
	return s.store.MarketHistory(ctx, id)
}

// Positions lists everybody's stake in a market. Until the market is resolved
// who bet what stays a secret: other users' positions come back anonymous
// (zero user id, empty name), only the viewer's own carry their identity.
func (s *Service) Positions(ctx context.Context, id, viewerID int64) ([]store.ListMarketPositionsRow, error) {
	revealed, err := s.betsRevealed(ctx, id)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListMarketPositions(ctx, id)
	if err != nil || revealed {
		return rows, err
	}
	for i := range rows {
		if rows[i].Position.UserID != viewerID {
			rows[i].Position.UserID = 0
			rows[i].DisplayName = ""
			rows[i].AvatarUrl = nil
		}
	}
	return rows, nil
}

// UserPositions lists every market the user has a stake in.
func (s *Service) UserPositions(ctx context.Context, userID int64) ([]store.ListUserPositionsRow, error) {
	return s.store.ListUserPositions(ctx, userID)
}

// RecentWagers lists the latest bets of a market. Until the market is resolved
// only the viewer's own bets are listed.
func (s *Service) RecentWagers(ctx context.Context, id, viewerID int64) ([]store.ListRecentWagersRow, error) {
	revealed, err := s.betsRevealed(ctx, id)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListRecentWagers(ctx, store.ListRecentWagersParams{MarketID: id, RowLimit: recentWagerLimit})
	if err != nil || revealed {
		return rows, err
	}
	own := rows[:0]
	for _, row := range rows {
		if row.UserID == viewerID {
			own = append(own, row)
		}
	}
	return own, nil
}

// betsRevealed reports whether everybody may see who bet what, which is only
// the case once the market is resolved. The odds are public all along.
func (s *Service) betsRevealed(ctx context.Context, id int64) (bool, error) {
	market, err := s.store.GetMarket(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrMarketNotFound
	}
	if err != nil {
		return false, err
	}
	return market.Status == domain.MarketStatusResolved, nil
}

func (s *Service) Create(ctx context.Context, createdBy int64, draft Draft) (store.Market, error) {
	var market store.Market
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		var err error
		market, err = s.createMarket(ctx, q, createdBy, draft)
		return err
	})
	if err != nil {
		return store.Market{}, err
	}
	s.announceOpened(ctx, market)
	return market, nil
}

// createMarket validates the draft and inserts the market with its options.
func (s *Service) createMarket(ctx context.Context, q *store.Queries, createdBy int64, draft Draft) (store.Market, error) {
	if err := s.ValidateDraft(draft); err != nil {
		return store.Market{}, err
	}
	options, err := normalizeOptions(draft.Kind, draft.Options)
	if err != nil {
		return store.Market{}, err
	}
	tags, err := encodeTags(draft.Tags)
	if err != nil {
		return store.Market{}, err
	}
	market, err := q.CreateMarket(ctx, store.CreateMarketParams{
		Kind:        draft.Kind,
		Title:       strings.TrimSpace(draft.Title),
		Description: strings.TrimSpace(draft.Description),
		Unit:        draft.Unit,
		Tolerance:   draft.Tolerance,
		Tags:        tags,
		ClosesAt:    draft.ClosesAt.UTC(),
		CreatedBy:   &createdBy,
	})
	if err != nil {
		return store.Market{}, fmt.Errorf("create market: %w", err)
	}
	for i, label := range options {
		_, err := q.CreateMarketOption(ctx, store.CreateMarketOptionParams{
			MarketID: market.ID, Position: int64(i), Label: label,
		})
		if err != nil {
			return store.Market{}, fmt.Errorf("create option: %w", err)
		}
	}
	return market, nil
}

func (s *Service) Update(ctx context.Context, id int64, patch Patch) (store.Market, error) {
	if patch.ClosesAt != nil && !patch.ClosesAt.After(s.now()) {
		return store.Market{}, apperr.Invalid("closes_at_in_past", "closing time must be in the future")
	}
	if patch.ClosesAt != nil {
		utc := patch.ClosesAt.UTC()
		patch.ClosesAt = &utc
	}
	tags, err := encodeTagsPatch(patch.Tags)
	if err != nil {
		return store.Market{}, err
	}
	var market store.Market
	err = s.store.InTx(ctx, func(q *store.Queries) error {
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
			Tags:        tags,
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
			return ErrMarketNotFound
		}
		if err != nil {
			return fmt.Errorf("get market: %w", err)
		}
		if err := s.validateWager(market, in); err != nil {
			return err
		}
		if in.OptionID != nil {
			if err := checkOption(ctx, q, market.ID, *in.OptionID); err != nil {
				return err
			}
		}
		kind = market.Kind

		free, err := s.freeAmount(ctx, q, in)
		if err != nil {
			return err
		}
		// Debiting 0 is fine, it just reads the balance.
		paid := in.Amount - free
		balance, err := q.DebitUser(ctx, store.DebitUserParams{ID: in.UserID, Amount: paid})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInsufficientFunds
		}
		if err != nil {
			return fmt.Errorf("debit user: %w", err)
		}

		wager, err := q.CreateWager(ctx, store.CreateWagerParams{
			MarketID:       in.MarketID,
			UserID:         in.UserID,
			Side:           in.Side,
			Guess:          in.Guess,
			OptionID:       in.OptionID,
			Amount:         in.Amount,
			FreeAmount:     free,
			IdempotencyKey: in.IdempotencyKey,
		})
		if err != nil {
			return fmt.Errorf("create wager: %w", err)
		}

		_, err = q.AddToPosition(ctx, store.AddToPositionParams{
			MarketID:  in.MarketID,
			UserID:    in.UserID,
			Side:      in.Side,
			Guess:     in.Guess,
			OptionID:  in.OptionID,
			Stake:     in.Amount,
			FreeStake: free,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGuessLocked
		}
		if err != nil {
			return fmt.Errorf("update position: %w", err)
		}

		result = WagerResult{Wager: wager, Balance: balance}
		if paid == 0 {
			return nil // the balance did not change, nothing to audit
		}
		err = q.CreateLedgerEntry(ctx, store.CreateLedgerEntryParams{
			UserID:       in.UserID,
			MarketID:     &in.MarketID,
			WagerID:      &wager.ID,
			Delta:        -paid,
			Reason:       domain.LedgerReasonWager,
			BalanceAfter: balance,
		})
		if err != nil {
			return fmt.Errorf("write ledger: %w", err)
		}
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
		return ErrMarketClosed
	}
	if in.Amount <= 0 {
		return apperr.Invalid("invalid_amount", "you have to bet at least 1 Copium")
	}
	switch market.Kind {
	case domain.MarketKindBinary:
		if in.Side == nil || in.Guess != nil || in.OptionID != nil {
			return apperr.Invalid("side_required", "pick yes or no for this market")
		}
	case domain.MarketKindNumeric:
		if in.Guess == nil || in.Side != nil || in.OptionID != nil {
			return apperr.Invalid("guess_required", "enter a guess for this market")
		}
	case domain.MarketKindChoice:
		if in.OptionID == nil || in.Side != nil || in.Guess != nil {
			return apperr.Invalid("option_required", "pick one of the answers for this market")
		}
	}
	if in.Guess != nil && (math.IsNaN(*in.Guess) || math.IsInf(*in.Guess, 0)) {
		return apperr.Invalid("invalid_guess", "your guess must be a real number")
	}
	return nil
}

// ValidateDraft checks the business rules for a new market.
func (s *Service) ValidateDraft(draft Draft) error {
	if !draft.Kind.Valid() {
		return apperr.Invalid("invalid_kind", "kind must be binary, numeric or choice")
	}
	if !draft.ClosesAt.After(s.now()) {
		return apperr.Invalid("closes_at_in_past", "closing time must be in the future")
	}
	if draft.Kind == domain.MarketKindNumeric && (draft.Tolerance == nil || *draft.Tolerance <= 0) {
		return apperr.Invalid("tolerance_required", "numeric markets need a positive tolerance")
	}
	if draft.Kind != domain.MarketKindNumeric && draft.Tolerance != nil {
		return apperr.Invalid("tolerance_not_allowed", "only numeric markets have a tolerance")
	}
	if _, err := normalizeOptions(draft.Kind, draft.Options); err != nil {
		return err
	}
	return nil
}

// normalizeOptions trims the answers of a choice market and checks there are
// enough of them, none empty and none repeated. Other kinds take no options.
func normalizeOptions(kind domain.MarketKind, options []string) ([]string, error) {
	if kind != domain.MarketKindChoice {
		if len(options) > 0 {
			return nil, apperr.Invalid("options_not_allowed", "only multiple choice markets have answers")
		}
		return nil, nil
	}
	if len(options) < minOptions || len(options) > maxOptions {
		return nil, apperr.Invalid("invalid_options",
			fmt.Sprintf("multiple choice markets need %d to %d answers", minOptions, maxOptions))
	}
	result := make([]string, len(options))
	seen := make(map[string]bool, len(options))
	for i, option := range options {
		label := strings.TrimSpace(option)
		if label == "" || utf8.RuneCountInString(label) > maxOptionLength {
			return nil, apperr.Invalid("invalid_options",
				fmt.Sprintf("answers must be 1 to %d characters long", maxOptionLength))
		}
		key := strings.ToLower(label)
		if seen[key] {
			return nil, apperr.Invalid("duplicate_option", fmt.Sprintf("the answer %q appears twice", label))
		}
		seen[key] = true
		result[i] = label
	}
	return result, nil
}

// checkOption makes sure an option id belongs to the given market.
func checkOption(ctx context.Context, q *store.Queries, marketID, optionID int64) error {
	option, err := q.GetMarketOption(ctx, optionID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && option.MarketID != marketID) {
		return ErrOptionNotFound
	}
	if err != nil {
		return fmt.Errorf("get option: %w", err)
	}
	return nil
}

// openMarket loads a market that can still be changed or settled.
func openMarket(ctx context.Context, q *store.Queries, id int64) (store.Market, error) {
	market, err := q.GetMarket(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return market, ErrMarketNotFound
	}
	if err != nil {
		return market, fmt.Errorf("get market: %w", err)
	}
	if market.Status != domain.MarketStatusOpen {
		return market, ErrMarketNotOpen
	}
	return market, nil
}

// freeAmount returns how much of a wager the house pays. Only the first wager
// of a user in a market gets it and an unused rest is gone: otherwise the free
// stake could be split across all outcomes to win Copium without any risk.
func (s *Service) freeAmount(ctx context.Context, q *store.Queries, in PlaceWagerInput) (int64, error) {
	hasPosition, err := q.HasPosition(ctx, store.HasPositionParams{MarketID: in.MarketID, UserID: in.UserID})
	if err != nil {
		return 0, fmt.Errorf("check position: %w", err)
	}
	return min(in.Amount, s.FreeStake(hasPosition)), nil
}

func replayWager(
	ctx context.Context,
	q *store.Queries,
	in PlaceWagerInput,
	previous store.Wager,
	result *WagerResult,
) error {
	if previous.MarketID != in.MarketID || previous.Amount != in.Amount {
		return ErrIdempotencyConflict
	}
	user, err := q.GetUser(ctx, in.UserID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	*result = WagerResult{Wager: previous, Balance: user.Balance, Replayed: true}
	return nil
}
