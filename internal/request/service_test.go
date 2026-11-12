package request_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/market"
	"github.com/SoWieMarkus/narfy-market/internal/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/request"
	"github.com/SoWieMarkus/narfy-market/internal/store/storetest"
)

func ptr[T any](v T) *T { return &v }

func TestMarketRequestLifecycle(t *testing.T) {
	ctx := context.Background()
	st := storetest.New(t)
	requests := request.NewService(st, market.NewService(st, metrics.New("test", nil)))
	admin := storetest.User(t, st, "admin", true, 0)
	alice := storetest.User(t, st, "alice", false, 0)

	suggestion, err := requests.Create(ctx, alice.ID, request.Draft{
		Kind: domain.MarketKindNumeric, Title: "Lawyer bill in 2027?", Unit: ptr("€"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	closesAt := time.Now().Add(24 * time.Hour)
	if _, err := requests.Approve(ctx, suggestion.ID, admin.ID, &closesAt, nil); err == nil {
		t.Fatal("approving a numeric request without tolerance should fail")
	}
	if _, err := requests.Update(ctx, suggestion.ID, request.Patch{Tolerance: ptr(500.0)}); err != nil {
		t.Fatalf("update: %v", err)
	}
	created, err := requests.Approve(ctx, suggestion.ID, admin.ID, &closesAt, ptr("nice one"))
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if created.Kind != domain.MarketKindNumeric || *created.Tolerance != 500 {
		t.Fatalf("unexpected market: %+v", created)
	}
	if _, err := requests.Reject(ctx, suggestion.ID, admin.ID, nil); !errors.Is(err, domain.ErrRequestNotPending) {
		t.Fatalf("reject after approve: got %v, want ErrRequestNotPending", err)
	}
}
