package market_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store/storetest"
)

const startingBalance = 1000

type env struct {
	t       *testing.T
	store   *store.Store
	markets *market.Service
	admin   store.User
}

func setup(t *testing.T) env {
	t.Helper()
	return setupWith(t, market.Config{})
}

func setupWith(t *testing.T, cfg market.Config) env {
	t.Helper()
	st := storetest.New(t)
	return env{
		t:       t,
		store:   st,
		markets: market.NewService(st, metrics.New("test", nil), cfg),
		admin:   storetest.User(t, st, "admin", true, 0),
	}
}

func (e env) user(name string) store.User {
	return storetest.User(e.t, e.store, name, false, startingBalance)
}

func (e env) balance(id int64) int64 {
	return storetest.Balance(e.t, e.store, id)
}

func (e env) market(kind domain.MarketKind, tolerance *float64) store.Market {
	e.t.Helper()
	created, err := e.markets.Create(context.Background(), e.admin.ID, market.Draft{
		Kind:      kind,
		Title:     "Will it happen?",
		Tolerance: tolerance,
		ClosesAt:  time.Now().Add(time.Hour),
	})
	if err != nil {
		e.t.Fatalf("create market: %v", err)
	}
	return created
}

func (e env) bet(marketID, userID int64, side *domain.BetSide, guess *float64, amount int64) error {
	_, err := e.markets.PlaceWager(context.Background(), market.PlaceWagerInput{
		MarketID:       marketID,
		UserID:         userID,
		Side:           side,
		Guess:          guess,
		Amount:         amount,
		IdempotencyKey: uuid.New(),
	})
	return err
}

func ptr[T any](v T) *T { return &v }

func TestBinaryMarketPaysWinnersProportionally(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice, bob, carol := e.user("alice"), e.user("bob"), e.user("carol")
	m := e.market(domain.MarketKindBinary, nil)
	yes, no := ptr(domain.BetSideYes), ptr(domain.BetSideNo)

	for _, b := range []struct {
		user   int64
		side   *domain.BetSide
		amount int64
	}{{alice.ID, yes, 100}, {bob.ID, no, 300}, {carol.ID, yes, 50}, {carol.ID, yes, 50}} {
		if err := e.bet(m.ID, b.user, b.side, nil, b.amount); err != nil {
			t.Fatalf("bet: %v", err)
		}
	}

	if _, err := e.markets.Resolve(ctx, m.ID, market.Resolution{Outcome: yes}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	// Pool of 500 split between alice (100) and carol (100).
	want := map[int64]int64{alice.ID: 1150, bob.ID: 700, carol.ID: 1150}
	for id, balance := range want {
		if got := e.balance(id); got != balance {
			t.Errorf("user %d balance = %d, want %d", id, got, balance)
		}
	}

	if err := e.bet(m.ID, alice.ID, yes, nil, 10); !errors.Is(err, market.ErrMarketClosed) {
		t.Fatalf("bet after resolution: got %v, want market.ErrMarketClosed", err)
	}
	if _, err := e.markets.Resolve(ctx, m.ID, market.Resolution{Outcome: no}); !errors.Is(err, market.ErrMarketNotOpen) {
		t.Fatalf("second resolve: got %v, want market.ErrMarketNotOpen", err)
	}
}

func TestBinaryMarketRefundsWhenNobodyWon(t *testing.T) {
	e := setup(t)
	alice := e.user("alice")
	m := e.market(domain.MarketKindBinary, nil)

	if err := e.bet(m.ID, alice.ID, ptr(domain.BetSideNo), nil, 400); err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := e.markets.Resolve(context.Background(), m.ID, market.Resolution{Outcome: ptr(domain.BetSideYes)}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got := e.balance(alice.ID); got != startingBalance {
		t.Fatalf("balance = %d, want refund to %d", got, startingBalance)
	}
}

func TestNumericMarketRewardsCloseGuesses(t *testing.T) {
	e := setup(t)
	alice, bob := e.user("alice"), e.user("bob")
	m := e.market(domain.MarketKindNumeric, ptr(10.0))

	if err := e.bet(m.ID, alice.ID, nil, ptr(100.0), 100); err != nil {
		t.Fatalf("bet: %v", err)
	}
	if err := e.bet(m.ID, alice.ID, nil, ptr(100.0), 100); err != nil {
		t.Fatalf("top up: %v", err)
	}
	if err := e.bet(m.ID, alice.ID, nil, ptr(5.0), 100); !errors.Is(err, market.ErrGuessLocked) {
		t.Fatalf("changing guess: got %v, want market.ErrGuessLocked", err)
	}
	if err := e.bet(m.ID, bob.ID, nil, ptr(120.0), 200); err != nil {
		t.Fatalf("bet: %v", err)
	}

	// Actual 110: both are one tolerance off, so both score 0.5 and the
	// equal stakes split the pool of 400 evenly.
	if _, err := e.markets.Resolve(context.Background(), m.ID, market.Resolution{Value: ptr(110.0)}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got := e.balance(alice.ID); got != startingBalance {
		t.Errorf("alice balance = %d, want %d", got, startingBalance)
	}
	if got := e.balance(bob.ID); got != startingBalance {
		t.Errorf("bob balance = %d, want %d", got, startingBalance)
	}
}

func TestCancelRefundsEveryone(t *testing.T) {
	e := setup(t)
	alice := e.user("alice")
	m := e.market(domain.MarketKindBinary, nil)

	if err := e.bet(m.ID, alice.ID, ptr(domain.BetSideYes), nil, 250); err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := e.markets.Cancel(context.Background(), m.ID, ptr("nobody knows")); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if got := e.balance(alice.ID); got != startingBalance {
		t.Fatalf("balance = %d, want %d", got, startingBalance)
	}
}

func TestWagerValidation(t *testing.T) {
	e := setup(t)
	alice := e.user("alice")
	m := e.market(domain.MarketKindBinary, nil)

	if err := e.bet(m.ID, alice.ID, ptr(domain.BetSideYes), nil, startingBalance+1); !errors.Is(err, market.ErrInsufficientFunds) {
		t.Errorf("overspending: got %v, want market.ErrInsufficientFunds", err)
	}
	var appErr *apperr.Error
	if err := e.bet(m.ID, alice.ID, nil, ptr(1.0), 10); !errors.As(err, &appErr) || appErr.Code != "side_required" {
		t.Errorf("guess on binary market: got %v", err)
	}
	if err := e.bet(9999, alice.ID, ptr(domain.BetSideYes), nil, 10); !errors.Is(err, market.ErrMarketNotFound) {
		t.Errorf("unknown market: got %v", err)
	}
}

func TestIdempotentWagerIsBookedOnce(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice := e.user("alice")
	m := e.market(domain.MarketKindBinary, nil)

	in := market.PlaceWagerInput{
		MarketID: m.ID, UserID: alice.ID, Side: ptr(domain.BetSideYes),
		Amount: 100, IdempotencyKey: uuid.New(),
	}
	first, err := e.markets.PlaceWager(ctx, in)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := e.markets.PlaceWager(ctx, in)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !second.Replayed || second.Wager.ID != first.Wager.ID {
		t.Fatalf("expected replay of wager %d, got %+v", first.Wager.ID, second)
	}
	if got := e.balance(alice.ID); got != startingBalance-100 {
		t.Fatalf("balance = %d, want %d", got, startingBalance-100)
	}

	in.Amount = 200
	if _, err := e.markets.PlaceWager(ctx, in); !errors.Is(err, market.ErrIdempotencyConflict) {
		t.Fatalf("reused key: got %v, want market.ErrIdempotencyConflict", err)
	}
}

func TestConcurrentWagersNeverOverspend(t *testing.T) {
	e := setup(t)
	alice := e.user("alice")
	m := e.market(domain.MarketKindBinary, nil)

	var wg sync.WaitGroup
	var mu sync.Mutex
	succeeded := 0
	for range 25 {
		wg.Go(func() {
			err := e.bet(m.ID, alice.ID, ptr(domain.BetSideYes), nil, 100)
			if err != nil && !errors.Is(err, market.ErrInsufficientFunds) {
				t.Errorf("unexpected error: %v", err)
			}
			if err == nil {
				mu.Lock()
				succeeded++
				mu.Unlock()
			}
		})
	}
	wg.Wait()

	if succeeded != startingBalance/100 {
		t.Errorf("succeeded = %d, want %d", succeeded, startingBalance/100)
	}
	if got := e.balance(alice.ID); got != 0 {
		t.Errorf("balance = %d, want 0", got)
	}
}
