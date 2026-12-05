package port

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// TransactionManager wraps multi-step repository writes in a single SQL transaction.
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error
}
