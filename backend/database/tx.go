package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"plataformaweb/backend/transaction"
)

// WithTx ejecuta una función dentro de una transacción con nivel de aislamiento READ COMMITTED.
// Si fn retorna error, la transacción hace Rollback; si no, ejecuta Commit.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	return transaction.WithTx(ctx, pool, fn)
}
