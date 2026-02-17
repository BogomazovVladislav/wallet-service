package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"wallet-service/internal/domain/wallet"
	"wallet-service/internal/pkg/helper"
)

type WalletRepository struct {
	db *pgxpool.Pool
}

func NewWalletRepository(db *pgxpool.Pool) *WalletRepository {
	return &WalletRepository{
		db: db,
	}
}

func (r *WalletRepository) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int64) error {
	const maxRetries = 3

	for i := 0; i < maxRetries; i++ {
		tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
			IsoLevel: pgx.Serializable,
		})
		if err != nil {
			if helper.IsRetryable(err) {
				continue
			}
			return err
		}

		var exists bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1)`, walletID).Scan(&exists)
		if err != nil {
			tx.Rollback(ctx)
			if helper.IsRetryable(err) {
				continue
			}
			return err
		}

		if !exists {
			tx.Rollback(ctx)
			return errors.New("wallet not found")
		}

		commandTag, err := tx.Exec(ctx, `
            UPDATE wallets
            SET balance = balance + $1::bigint
            WHERE id = $2::uuid
            AND balance + $1::bigint >= 0
        `, amount, walletID)

		if err != nil {
			tx.Rollback(ctx)
			if helper.IsRetryable(err) {
				continue
			}
			return err
		}

		if commandTag.RowsAffected() == 0 {
			tx.Rollback(ctx)
			return errors.New("insufficient funds")
		}

		err = tx.Commit(ctx)
		if err != nil {
			if helper.IsRetryable(err) {
				continue
			}
			return err
		}

		return nil
	}

	return errors.New("retry limit exceeded")
}

func (r *WalletRepository) GetBalance(ctx context.Context, walletID uuid.UUID) (*wallet.Wallet, error) {
	var (
		id      uuid.UUID
		balance int64
	)
	err := r.db.QueryRow(
		ctx,
		`SELECT id, balance FROM wallets WHERE id=$1`,
		walletID,
	).Scan(&id, &balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("wallet not found")
		}
		return nil, err
	}

	return wallet.New(id, balance), nil
}
