package market_test

import (
	"context"
	"errors"
	"testing"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
)

func TestBetsStaySecretUntilResolved(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	alice, bob := e.user("alice"), e.user("bob")
	m := e.market(domain.MarketKindBinary, nil)
	yes, no := ptr(domain.BetSideYes), ptr(domain.BetSideNo)
	if err := e.bet(m.ID, alice.ID, yes, nil, 100); err != nil {
		t.Fatalf("bet: %v", err)
	}
	if err := e.bet(m.ID, bob.ID, no, nil, 50); err != nil {
		t.Fatalf("bet: %v", err)
	}

	positions, err := e.markets.Positions(ctx, m.ID, alice.ID)
	if err != nil {
		t.Fatalf("positions: %v", err)
	}
	if len(positions) != 2 {
		t.Fatalf("got %d positions, want 2", len(positions))
	}
	for _, p := range positions {
		switch p.Position.Stake {
		case 100:
			if p.Position.UserID != alice.ID || p.DisplayName == "" {
				t.Errorf("own position lost its owner: %+v", p)
			}
		case 50:
			if p.Position.UserID != 0 || p.DisplayName != "" || p.AvatarUrl != nil {
				t.Errorf("other position reveals its owner before resolution: %+v", p)
			}
		}
	}

	wagers, err := e.markets.RecentWagers(ctx, m.ID, alice.ID)
	if err != nil {
		t.Fatalf("wagers: %v", err)
	}
	if len(wagers) != 1 || wagers[0].UserID != alice.ID {
		t.Fatalf("before resolution got wagers %+v, want only alice's", wagers)
	}

	if _, err := e.markets.Resolve(ctx, m.ID, market.Resolution{Outcome: yes}); err != nil {
		t.Fatalf("resolve: %v", err)
	}

	positions, err = e.markets.Positions(ctx, m.ID, alice.ID)
	if err != nil {
		t.Fatalf("positions: %v", err)
	}
	for _, p := range positions {
		if p.Position.UserID == 0 || p.DisplayName == "" {
			t.Errorf("position still anonymous after resolution: %+v", p)
		}
	}
	wagers, err = e.markets.RecentWagers(ctx, m.ID, alice.ID)
	if err != nil {
		t.Fatalf("wagers: %v", err)
	}
	if len(wagers) != 2 {
		t.Fatalf("after resolution got %d wagers, want 2", len(wagers))
	}
}

func TestBetsOfUnknownMarket(t *testing.T) {
	e := setup(t)
	if _, err := e.markets.Positions(context.Background(), 999, e.admin.ID); !errors.Is(err, market.ErrMarketNotFound) {
		t.Fatalf("got %v, want market.ErrMarketNotFound", err)
	}
}
