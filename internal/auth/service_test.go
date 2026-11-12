package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SoWieMarkus/narfy-market/internal/auth"
	"github.com/SoWieMarkus/narfy-market/internal/domain"
	"github.com/SoWieMarkus/narfy-market/internal/platform/metrics"
	"github.com/SoWieMarkus/narfy-market/internal/platform/store/storetest"
)

func TestSignupBonusIsPaidOnce(t *testing.T) {
	ctx := context.Background()
	st := storetest.New(t)
	service := auth.NewService(st, nil, metrics.New("test", nil), auth.Config{
		StartingBalance: 1000,
		SessionTTL:      time.Hour,
	})

	first, err := service.DevLogin(ctx, "alice", false)
	if err != nil {
		t.Fatalf("first login: %v", err)
	}
	second, err := service.DevLogin(ctx, "alice", false)
	if err != nil {
		t.Fatalf("second login: %v", err)
	}

	alice, err := service.Authenticate(ctx, first.Token)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	again, err := service.Authenticate(ctx, second.Token)
	if err != nil || again.ID != alice.ID {
		t.Fatalf("both sessions should belong to user %d, got %d (%v)", alice.ID, again.ID, err)
	}
	if storetest.Balance(t, st, alice.ID) != 1000 {
		t.Fatalf("balance = %d, want 1000", storetest.Balance(t, st, alice.ID))
	}
}

func TestLogoutInvalidatesSession(t *testing.T) {
	ctx := context.Background()
	st := storetest.New(t)
	service := auth.NewService(st, nil, metrics.New("test", nil), auth.Config{SessionTTL: time.Hour})

	session, err := service.DevLogin(ctx, "bob", false)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := service.Logout(ctx, session.Token); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := service.Authenticate(ctx, session.Token); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("authenticate after logout: got %v, want ErrUnauthenticated", err)
	}
}
