package transaction

import (
	"context"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type Manager struct {
	db *postgres.DB
}

func NewTransactionManager(db *postgres.DB) *Manager {
	return &Manager{db: db}
}

func (tm *Manager) WithTransaction(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := tm.db.Begin(ctx)
	if err != nil {
		return domain.ErrBeginTrx
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	if err = fn(ctx, tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
