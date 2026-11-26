package market_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

// choiceMarket creates a choice market and returns it with its option ids in
// display order.
func (e env) choiceMarket(labels ...string) (store.Market, []int64) {
	e.t.Helper()
	ctx := context.Background()
	created, err := e.markets.Create(ctx, e.admin.ID, market.Draft{
		Kind:     domain.MarketKindChoice,
		Title:    "Who wins?",
		Options:  labels,
		ClosesAt: time.Now().Add(time.Hour),
	})
	if err != nil {
		e.t.Fatalf("create market: %v", err)
	}
	pools, err := e.markets.OptionPools(ctx, &created.ID)
	if err != nil {
		e.t.Fatalf("list options: %v", err)
	}
	ids := make([]int64, len(pools[created.ID]))
	for i, row := range pools[created.ID] {
		ids[i] = row.MarketOption.ID
	}
	return created, ids
}

func (e env) pick(marketID, userID, optionID, amount int64) error {
	_, err := e.markets.PlaceWager(context.Background(), market.PlaceWagerInput{
		MarketID:       marketID,
		UserID:         userID,
		OptionID:       &optionID,
		Amount:         amount,
		IdempotencyKey: uuid.New(),
	})
	return err
}

func TestChoiceMarketPaysWinnersProportionally(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice, bob, carol := e.user("alice"), e.user("bob"), e.user("carol")
	m, opts := e.choiceMarket(" Red ", "Green", "Blue")
	red, green, blue := opts[0], opts[1], opts[2]

	for _, b := range []struct{ user, option, amount int64 }{
		{alice.ID, red, 100}, {bob.ID, green, 200}, {carol.ID, blue, 100}, {carol.ID, red, 100},
	} {
		if err := e.pick(m.ID, b.user, b.option, b.amount); err != nil {
			t.Fatalf("bet: %v", err)
		}
	}

	pools, err := e.markets.OptionPools(ctx, &m.ID)
	if err != nil {
		t.Fatalf("option pools: %v", err)
	}
	gotPools := map[string]int64{}
	for _, row := range pools[m.ID] {
		gotPools[row.MarketOption.Label] = row.Pool
	}
	if gotPools["Red"] != 200 || gotPools["Green"] != 200 || gotPools["Blue"] != 100 {
		t.Fatalf("pools = %v, want Red 200, Green 200, Blue 100 (labels trimmed)", gotPools)
	}

	resolved, err := e.markets.Resolve(ctx, m.ID, market.Resolution{OptionID: &red})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if resolved.ResolvedOptionID == nil || *resolved.ResolvedOptionID != red {
		t.Fatalf("resolved option = %v, want %d", resolved.ResolvedOptionID, red)
	}
	// Pool of 500 split between alice (100 on red) and carol (100 on red).
	want := map[int64]int64{alice.ID: 1150, bob.ID: 800, carol.ID: 1050}
	for id, balance := range want {
		if got := e.balance(id); got != balance {
			t.Errorf("user %d balance = %d, want %d", id, got, balance)
		}
	}
}

func TestChoiceMarketRefundsWhenNobodyWon(t *testing.T) {
	e := setup(t)
	alice := e.user("alice")
	m, opts := e.choiceMarket("A", "B", "C")

	if err := e.pick(m.ID, alice.ID, opts[0], 300); err != nil {
		t.Fatalf("bet: %v", err)
	}
	if _, err := e.markets.Resolve(context.Background(), m.ID, market.Resolution{OptionID: &opts[2]}); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got := e.balance(alice.ID); got != startingBalance {
		t.Fatalf("balance = %d, want refund to %d", got, startingBalance)
	}
}

func TestChoiceMarketValidation(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice := e.user("alice")
	m, opts := e.choiceMarket("A", "B")
	_, otherOpts := e.choiceMarket("X", "Y")

	if err := e.pick(m.ID, alice.ID, otherOpts[0], 10); !errors.Is(err, market.ErrOptionNotFound) {
		t.Fatalf("bet on foreign option: got %v, want market.ErrOptionNotFound", err)
	}
	if err := e.bet(m.ID, alice.ID, ptr(domain.BetSideYes), nil, 10); err == nil {
		t.Fatal("bet with a side on a choice market succeeded")
	}
	if _, err := e.markets.Resolve(ctx, m.ID, market.Resolution{OptionID: &otherOpts[0]}); !errors.Is(err, market.ErrOptionNotFound) {
		t.Fatalf("resolve with foreign option: got %v, want market.ErrOptionNotFound", err)
	}
	if _, err := e.markets.Resolve(ctx, m.ID, market.Resolution{Outcome: ptr(domain.BetSideYes)}); err == nil {
		t.Fatal("resolving a choice market with yes/no succeeded")
	}
	if e.balance(alice.ID) != startingBalance {
		t.Fatal("rejected bets must not cost anything")
	}
	// Betting on two answers of the same market is allowed.
	if err := e.pick(m.ID, alice.ID, opts[0], 10); err != nil {
		t.Fatalf("bet on A: %v", err)
	}
	if err := e.pick(m.ID, alice.ID, opts[1], 10); err != nil {
		t.Fatalf("bet on B: %v", err)
	}

	for name, options := range map[string][]string{
		"too few":   {"Only"},
		"duplicate": {"Same", " same"},
		"blank":     {"A", "  "},
	} {
		_, err := e.markets.Create(ctx, e.admin.ID, market.Draft{
			Kind: domain.MarketKindChoice, Title: "Bad market", Options: options, ClosesAt: time.Now().Add(time.Hour),
		})
		if err == nil {
			t.Errorf("%s options: create succeeded", name)
		}
	}
	_, err := e.markets.Create(ctx, e.admin.ID, market.Draft{
		Kind: domain.MarketKindBinary, Title: "Yes or no?", Options: []string{"A", "B"}, ClosesAt: time.Now().Add(time.Hour),
	})
	if err == nil {
		t.Error("binary market with options: create succeeded")
	}
}

func TestChoiceSuggestionBecomesMarketWithOptions(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice := e.user("alice")
	closes := time.Now().Add(time.Hour)

	request, err := e.markets.Suggest(ctx, alice.ID, market.SuggestionDraft{
		Kind: domain.MarketKindChoice, Title: "Which pizza?", Options: []string{"Margherita", "Hawaii"}, ClosesAt: &closes,
	})
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	_, err = e.markets.UpdateSuggestion(ctx, request.ID, market.SuggestionPatch{
		Options: []string{"Margherita", "Hawaii", "Salami"},
	})
	if err != nil {
		t.Fatalf("update suggestion: %v", err)
	}
	created, err := e.markets.ApproveSuggestion(ctx, request.ID, e.admin.ID, nil, nil)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	pools, err := e.markets.OptionPools(ctx, &created.ID)
	if err != nil {
		t.Fatalf("option pools: %v", err)
	}
	var labels []string
	for _, row := range pools[created.ID] {
		labels = append(labels, row.MarketOption.Label)
	}
	if len(labels) != 3 || labels[0] != "Margherita" || labels[2] != "Salami" {
		t.Fatalf("options = %v, want Margherita, Hawaii, Salami", labels)
	}

	if _, err := e.markets.Suggest(ctx, alice.ID, market.SuggestionDraft{
		Kind: domain.MarketKindChoice, Title: "No answers", ClosesAt: &closes,
	}); err == nil {
		t.Fatal("choice suggestion without answers succeeded")
	}
}
