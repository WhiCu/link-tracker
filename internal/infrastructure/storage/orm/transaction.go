package orm

import (
	"context"

	"github.com/uptrace/bun"
)

type bunTxKey struct{}

func (s *Storage) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		ctxWithTx := context.WithValue(ctx, bunTxKey{}, tx)
		return fn(ctxWithTx)
	})
}

func (s *Storage) getDB(ctx context.Context) bun.IDB {
	if tx, ok := ctx.Value(bunTxKey{}).(bun.Tx); ok {
		return tx
	}
	return s.db
}
