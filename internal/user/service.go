package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

const (
	leaderboardSize = 100
	ledgerPageSize  = 100
)

// Service covers balances, the ledger, the leaderboard and grants.
type Service struct {
	store   *store.Store
	metrics *metrics.Metrics
}

func NewService(st *store.Store, m *metrics.Metrics) *Service {
	return &Service{store: st, metrics: m}
}

func (s *Service) Ledger(ctx context.Context, userID int64) ([]store.ListUserLedgerRow, error) {
	return s.store.ListUserLedger(ctx, store.ListUserLedgerParams{UserID: userID, RowLimit: ledgerPageSize})
}

func (s *Service) Leaderboard(ctx context.Context) ([]store.LeaderboardRow, error) {
	return s.store.Leaderboard(ctx, leaderboardSize)
}

// Grant gives a user extra Copium, e.g. as a monthly allowance or a bailout
// for someone who went broke.
func (s *Service) Grant(ctx context.Context, userID, amount int64) (int64, error) {
	if amount <= 0 {
		return 0, apperr.Invalid("invalid_amount", "grant at least 1 Copium")
	}
	var balance int64
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		var err error
		balance, err = q.CreditUser(ctx, store.CreditUserParams{ID: userID, Amount: amount})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		if err != nil {
			return fmt.Errorf("credit user: %w", err)
		}
		return q.CreateLedgerEntry(ctx, store.CreateLedgerEntryParams{
			UserID:       userID,
			Delta:        amount,
			Reason:       domain.LedgerReasonAdminGrant,
			BalanceAfter: balance,
		})
	})
	if err != nil {
		return 0, err
	}
	s.metrics.CopiumPaidOut(string(domain.LedgerReasonAdminGrant), amount)
	return balance, nil
}
