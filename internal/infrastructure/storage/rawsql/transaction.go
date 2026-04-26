package rawsql

import (
	"context"

	"github.com/jackc/pgx/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/rawsql/pg"
)

type txKey struct{}

func (s *Storage) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.runInTx(ctx, func(ctx context.Context, tx pgx.Tx, _ *pg.Queries) error {
		ctxWithTx := context.WithValue(ctx, txKey{}, tx)
		return fn(ctxWithTx)
	})
}

func (s *Storage) getQueries(ctx context.Context) *pg.Queries {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return s.queries.WithTx(tx)
	}
	return s.queries
}
