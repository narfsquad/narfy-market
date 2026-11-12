// Package storetest provides real SQLite databases for tests. Every call gets
// its own file in a temp directory, so tests are isolated and can run in
// parallel with nothing to set up.
package storetest

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/SoWieMarkus/narfy-market/internal/platform/store"
)

// New opens a fresh, fully migrated database.
func New(t *testing.T) *store.Store {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return store.NewStore(db)
}

// User creates a user with the given balance.
func User(t *testing.T, s *store.Store, name string, admin bool, balance int64) store.User {
	t.Helper()
	ctx := context.Background()
	user, err := s.CreateUser(ctx, store.CreateUserParams{
		DiscordID:   "test:" + name,
		Username:    name,
		DisplayName: name,
		IsAdmin:     admin,
	})
	if err != nil {
		t.Fatalf("create user %s: %v", name, err)
	}
	if balance == 0 {
		return user
	}
	user.Balance, err = s.CreditUser(ctx, store.CreditUserParams{ID: user.ID, Amount: balance})
	if err != nil {
		t.Fatalf("credit user %s: %v", name, err)
	}
	return user
}

// Balance reads the current balance of a user.
func Balance(t *testing.T, s *store.Store, id int64) int64 {
	t.Helper()
	user, err := s.GetUser(context.Background(), id)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	return user.Balance
}
