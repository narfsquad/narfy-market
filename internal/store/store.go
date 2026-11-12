// Package store is the data access layer for SQLite.
//
// The SQL lives in queries/*.sql and migrations/*.sql, sqlc generates the
// typed query methods (*.gen.go) from it. This file adds the hand written
// transaction support on top. Every feature package shares this one store,
// so features never depend on each other just to reach some data.
package store

import (
	"context"
	"database/sql"
	"fmt"
)

// Store bundles the generated queries with the database handle so services
// can run several queries atomically.
type Store struct {
	*Queries
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{Queries: New(db), db: db}
}

// InTx runs fn inside a transaction. The transaction is committed when fn
// returns nil and rolled back otherwise.
//
// The connection is opened with _txlock=immediate, so every transaction takes
// SQLite's write lock up front. Transactions are therefore fully serialized:
// whatever fn reads cannot change before it commits, which is what makes the
// balance and settlement logic race free without row locks.
func (s *Store) InTx(ctx context.Context, fn func(q *Queries) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	// Rollback after a successful commit is a no-op.
	defer tx.Rollback() //nolint:errcheck

	if err := fn(s.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

// Ping verifies the database is reachable.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}
