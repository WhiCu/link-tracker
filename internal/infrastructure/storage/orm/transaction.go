package orm

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
)

type bunTxKey struct{}

func (s *Storage) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		ctxWithTx := context.WithValue(ctx, bunTxKey{}, tx)
		return fn(ctxWithTx)
	}); err != nil {
		return fmt.Errorf("run in transaction: %w", err)
	}
	return nil
}

func (s *Storage) getDB(ctx context.Context) bun.IDB {
	if tx, ok := ctx.Value(bunTxKey{}).(bun.Tx); ok {
		return tx
	}
	return s.db
}
