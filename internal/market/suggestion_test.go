package market_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store/storetest"
)

func TestSuggestionLifecycle(t *testing.T) {
	ctx := context.Background()
	st := storetest.New(t)
	markets := market.NewService(st, metrics.New("test", nil), market.Config{})
	admin := storetest.User(t, st, "admin", true, 0)
	alice := storetest.User(t, st, "alice", false, 0)

	suggestion, err := markets.Suggest(ctx, alice.ID, market.SuggestionDraft{
		Kind: domain.MarketKindNumeric, Title: "Lawyer bill in 2027?", Unit: ptr("€"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	closesAt := time.Now().Add(24 * time.Hour)
	if _, err := markets.ApproveSuggestion(ctx, suggestion.ID, admin.ID, &closesAt, nil); err == nil {
		t.Fatal("approving a numeric request without tolerance should fail")
	}
	if _, err := markets.UpdateSuggestion(ctx, suggestion.ID, market.SuggestionPatch{Tolerance: ptr(500.0)}); err != nil {
		t.Fatalf("update: %v", err)
	}
	created, err := markets.ApproveSuggestion(ctx, suggestion.ID, admin.ID, &closesAt, ptr("nice one"))
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if created.Kind != domain.MarketKindNumeric || *created.Tolerance != 500 {
		t.Fatalf("unexpected market: %+v", created)
	}
	if _, err := markets.RejectSuggestion(ctx, suggestion.ID, admin.ID, nil); !errors.Is(err, market.ErrSuggestionNotPending) {
		t.Fatalf("reject after approve: got %v, want market.ErrSuggestionNotPending", err)
	}
}
