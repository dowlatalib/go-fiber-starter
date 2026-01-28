package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourusername/go-fiber-starter/internal/database/sqlc"
)

// Store provides all query functions and transaction support
type Store struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

// NewStore creates a new Store
func NewStore(pool *pgxpool.Pool, queries *sqlc.Queries) *Store {
	return &Store{
		pool:    pool,
		queries: queries,
	}
}

// Queries returns the queries instance
func (s *Store) Queries() *sqlc.Queries {
	return s.queries
}

// Pool returns the connection pool
func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// TxFn is a function that runs within a transaction
type TxFn func(queries *sqlc.Queries) error

// WithTx executes a function within a database transaction (Atomic Transaction)
// If the function returns an error, the transaction is rolled back
// Otherwise, the transaction is committed
func (s *Store) WithTx(ctx context.Context, fn TxFn) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Create queries with transaction
	qtx := s.queries.WithTx(tx)

	// Execute the function
	if err := fn(qtx); err != nil {
		// Rollback on error
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx failed: %v, rollback failed: %w", err, rbErr)
		}
		return err
	}

	// Commit on success
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// WithTxResult executes a function within a database transaction and returns a result
func WithTxResult[T any](s *Store, ctx context.Context, fn func(queries *sqlc.Queries) (T, error)) (T, error) {
	var result T

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return result, fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Create queries with transaction
	qtx := s.queries.WithTx(tx)

	// Execute the function
	result, err = fn(qtx)
	if err != nil {
		// Rollback on error
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return result, fmt.Errorf("tx failed: %v, rollback failed: %w", err, rbErr)
		}
		return result, err
	}

	// Commit on success
	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return result, nil
}

// WithTxIsolation executes a function within a database transaction with custom isolation level
func (s *Store) WithTxIsolation(ctx context.Context, isolationLevel pgx.TxIsoLevel, fn TxFn) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: isolationLevel,
	})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	qtx := s.queries.WithTx(tx)

	if err := fn(qtx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx failed: %v, rollback failed: %w", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
