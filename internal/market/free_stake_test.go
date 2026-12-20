package market_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store/storetest"
)

func TestFreeStakeLetsBrokeUsersBetAndWin(t *testing.T) {
	e := setupWith(t, market.Config{FreeStake: 50})
	ctx := context.Background()
	broke := storetest.User(t, e.store, "broke", false, 0)
	rich := e.user("rich")
	m := e.market(domain.MarketKindBinary, nil)
	yes, no := ptr(domain.BetSideYes), ptr(domain.BetSideNo)

	if err := e.bet(m.ID, broke.ID, yes, nil, 51); !errors.Is(err, market.ErrInsufficientFunds) {
		t.Fatalf("more than the free stake: got %v, want market.ErrInsufficientFunds", err)
	}
	in := market.PlaceWagerInput{MarketID: m.ID, UserID: broke.ID, Side: yes, Amount: 50, IdempotencyKey: uuid.New()}
	for range 2 { // the retry must be replayed, not charged
		if _, err := e.markets.PlaceWager(ctx, in); err != nil {
			t.Fatalf("free bet: %v", err)
		}
	}
	ledger, err := e.store.ListUserLedger(ctx, store.ListUserLedgerParams{UserID: broke.ID, RowLimit: 10})
	if err != nil || len(ledger) != 0 {
		t.Fatalf("a free bet must not touch the ledger: %v, %v", ledger, err)
	}
	if err := e.bet(m.ID, rich.ID, no, nil, 80); err != nil {
		t.Fatalf("partly free bet: %v", err)
	}
	if got := e.balance(rich.ID); got != startingBalance-30 {
		t.Fatalf("rich balance = %d, want %d", got, startingBalance-30)
	}

	if _, err := e.markets.Resolve(ctx, m.ID, market.Resolution{Outcome: yes}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got := e.balance(broke.ID); got != 130 {
		t.Errorf("winner balance = %d, want the whole pool of 130", got)
	}
}

// Splitting the free stake across outcomes would be a risk free win.
func TestFreeStakeOnlyCoversTheFirstBetOfAMarket(t *testing.T) {
	e := setupWith(t, market.Config{FreeStake: 50})
	broke := storetest.User(t, e.store, "broke", false, 0)
	first, second := e.market(domain.MarketKindBinary, nil), e.market(domain.MarketKindBinary, nil)

	if err := e.bet(first.ID, broke.ID, ptr(domain.BetSideYes), nil, 20); err != nil {
		t.Fatalf("free bet: %v", err)
	}
	for _, side := range []domain.BetSide{domain.BetSideYes, domain.BetSideNo} {
		if err := e.bet(first.ID, broke.ID, &side, nil, 10); !errors.Is(err, market.ErrInsufficientFunds) {
			t.Errorf("second bet on %s: got %v, want market.ErrInsufficientFunds", side, err)
		}
	}
	if err := e.bet(second.ID, broke.ID, ptr(domain.BetSideYes), nil, 50); err != nil {
		t.Errorf("free bet in another market: %v", err)
	}
}

func TestFreeStakeIsNeverRefunded(t *testing.T) {
	tests := map[string]func(e env, id int64) error{
		"cancelled": func(e env, id int64) error {
			_, err := e.markets.Cancel(context.Background(), id, nil)
			return err
		},
		"nobody won": func(e env, id int64) error {
			_, err := e.markets.Resolve(context.Background(), id, market.Resolution{Outcome: ptr(domain.BetSideNo)})
			return err
		},
	}
	for name, settle := range tests {
		t.Run(name, func(t *testing.T) {
			e := setupWith(t, market.Config{FreeStake: 50})
			broke := storetest.User(t, e.store, "broke", false, 0)
			rich := e.user("rich")
			m := e.market(domain.MarketKindBinary, nil)
			yes := ptr(domain.BetSideYes)
			for _, b := range []struct{ user, amount int64 }{{broke.ID, 50}, {rich.ID, 200}, {rich.ID, 100}} {
				if err := e.bet(m.ID, b.user, yes, nil, b.amount); err != nil {
					t.Fatalf("bet: %v", err)
				}
			}

			// The free stake must not inflate the net worth either.
			board, err := e.store.Leaderboard(context.Background(), 10)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int64]int64{broke.ID: 0, rich.ID: 250, e.admin.ID: 0}
			for _, row := range board {
				if row.AtStake != want[row.ID] {
					t.Errorf("%s at stake = %d, want %d", row.DisplayName, row.AtStake, want[row.ID])
				}
			}

			if err := settle(e, m.ID); err != nil {
				t.Fatalf("settle: %v", err)
			}
			if got := e.balance(broke.ID); got != 0 {
				t.Errorf("broke balance = %d, want 0", got)
			}
			if got := e.balance(rich.ID); got != startingBalance {
				t.Errorf("rich balance = %d, want %d", got, startingBalance)
			}
		})
	}
}
