package market

import (
	"context"
	"fmt"
	"math"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
	"github.com/SoWieMarkus/narfy-market/pkg/payout"
)

// Resolve settles a market and pays out the pool.
//
// Binary and choice markets are pari-mutuel: the whole pool goes to the
// winning side / answer, split proportionally to stake. Numeric markets split the pool by
// stake * proximity, so being close matters as much as betting big.
// When nobody can be paid (e.g. nobody bet on the winning side) everyone is
// refunded instead. Refunds only cover what users paid themselves, the free
// stake goes back to the house.
func (s *Service) Resolve(ctx context.Context, id int64, res Resolution) (store.Market, error) {
	var market store.Market
	var refunded bool
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		open, err := openMarket(ctx, q, id)
		if err != nil {
			return err
		}
		if err := validateResolution(open, res); err != nil {
			return err
		}
		if res.OptionID != nil {
			if err := checkOption(ctx, q, id, *res.OptionID); err != nil {
				return err
			}
		}

		positions, err := q.ListMarketPositions(ctx, id)
		if err != nil {
			return fmt.Errorf("list positions: %w", err)
		}
		pool := int64(0)
		weights := make([]float64, len(positions))
		for i, p := range positions {
			pool += p.Position.Stake
			weights[i] = positionWeight(open, p.Position, res)
		}
		payouts, err := payout.Distribute(pool, weights)
		if err != nil {
			return fmt.Errorf("distribute pool: %w", err)
		}

		reason := domain.LedgerReasonPayout
		if payouts == nil {
			reason = domain.LedgerReasonRefund
			payouts = ownStakes(positions)
			refunded = pool > 0
		}
		if err := s.settle(ctx, q, id, positions, payouts, reason); err != nil {
			return err
		}

		market, err = q.ResolveMarket(ctx, store.ResolveMarketParams{
			ID:               id,
			ResolvedOutcome:  res.Outcome,
			ResolvedValue:    res.Value,
			ResolvedOptionID: res.OptionID,
			ResolutionNote:   res.Note,
		})
		return err
	})
	if err != nil {
		return store.Market{}, err
	}
	s.metrics.MarketSettled(string(domain.MarketStatusResolved))
	s.announceResolved(ctx, market, refunded)
	return market, nil
}

// Cancel voids a market and refunds what every user paid themselves.
func (s *Service) Cancel(ctx context.Context, id int64, note *string) (store.Market, error) {
	var market store.Market
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		if _, err := openMarket(ctx, q, id); err != nil {
			return err
		}
		positions, err := q.ListMarketPositions(ctx, id)
		if err != nil {
			return fmt.Errorf("list positions: %w", err)
		}
		if err := s.settle(ctx, q, id, positions, ownStakes(positions), domain.LedgerReasonRefund); err != nil {
			return err
		}
		market, err = q.CancelMarket(ctx, store.CancelMarketParams{ID: id, ResolutionNote: note})
		return err
	})
	if err != nil {
		return store.Market{}, err
	}
	s.metrics.MarketSettled(string(domain.MarketStatusCancelled))
	return market, nil
}

// settle records the payout of every position and credits the users.
func (s *Service) settle(
	ctx context.Context,
	q *store.Queries,
	marketID int64,
	positions []store.ListMarketPositionsRow,
	amounts []int64,
	reason domain.LedgerReason,
) error {
	for i, row := range positions {
		amount := amounts[i]
		p := row.Position
		err := q.SetPositionPayout(ctx, store.SetPositionPayoutParams{
			MarketID: marketID, UserID: p.UserID, Outcome: p.Outcome, Payout: &amount,
		})
		if err != nil {
			return fmt.Errorf("set payout: %w", err)
		}
		if amount == 0 {
			continue
		}

		balance, err := q.CreditUser(ctx, store.CreditUserParams{ID: p.UserID, Amount: amount})
		if err != nil {
			return fmt.Errorf("credit user: %w", err)
		}
		err = q.CreateLedgerEntry(ctx, store.CreateLedgerEntryParams{
			UserID:       p.UserID,
			MarketID:     &marketID,
			Delta:        amount,
			Reason:       reason,
			BalanceAfter: balance,
		})
		if err != nil {
			return fmt.Errorf("write ledger: %w", err)
		}
		s.metrics.CopiumPaidOut(string(reason), amount)
	}
	return nil
}

func validateResolution(market store.Market, res Resolution) error {
	switch market.Kind {
	case domain.MarketKindBinary:
		if res.Outcome == nil || res.Value != nil || res.OptionID != nil {
			return apperr.Invalid("outcome_required", "resolve yes/no markets with an outcome")
		}
	case domain.MarketKindNumeric:
		if res.Value == nil || res.Outcome != nil || res.OptionID != nil {
			return apperr.Invalid("value_required", "resolve numeric markets with a value")
		}
	case domain.MarketKindChoice:
		if res.OptionID == nil || res.Outcome != nil || res.Value != nil {
			return apperr.Invalid("option_required", "resolve multiple choice markets with the winning answer")
		}
	}
	if res.Value != nil && (math.IsNaN(*res.Value) || math.IsInf(*res.Value, 0)) {
		return apperr.Invalid("invalid_value", "value must be a real number")
	}
	return nil
}

func positionWeight(market store.Market, p store.Position, res Resolution) float64 {
	switch market.Kind {
	case domain.MarketKindNumeric:
		return float64(p.Stake) * payout.ProximityScore(*p.Guess, *res.Value, *market.Tolerance)
	case domain.MarketKindChoice:
		if *p.OptionID == *res.OptionID {
			return float64(p.Stake)
		}
	default:
		if *p.Side == *res.Outcome {
			return float64(p.Stake)
		}
	}
	return 0
}

// ownStakes returns what the users paid themselves, without the free stake.
func ownStakes(positions []store.ListMarketPositionsRow) []int64 {
	result := make([]int64, len(positions))
	for i, p := range positions {
		result[i] = p.Position.Stake - p.Position.FreeStake
	}
	return result
}
