package repositories

import (
	"context"
	"database/sql"

	"go-wallet/internal/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type WalletRepository interface {
	GetWalletForUpdate(ctx context.Context, tx *sql.Tx, userID uuid.UUID) (*models.Wallet, error)
	UpdateBalance(ctx context.Context, tx *sql.Tx, walletID uuid.UUID, newBalance decimal.Decimal) error
	GetWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error)
}

type walletRepository struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) WalletRepository {
	return &walletRepository{
		db: db,
	}
}

func (r *walletRepository) GetWalletForUpdate(ctx context.Context, tx *sql.Tx, userID uuid.UUID) (*models.Wallet, error) {

	query := `
		SELECT id, user_id, balance, created_at, updated_at
		FROM wallets
		WHERE user_id = $1
		FOR UPDATE
	`

	var wallet models.Wallet
	err := tx.QueryRowContext(ctx, query, userID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.Balance,
			&wallet.CreatedAt, &wallet.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &wallet, nil
}

func (r *walletRepository) GetWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error) {
	query := `
		SELECT id, user_id, balance, created_at, updated_at
		FROM wallets
		WHERE user_id = $1
	`

	var wallet models.Wallet
	err := r.db.QueryRowContext(ctx, query, userID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.Balance,
			&wallet.CreatedAt, &wallet.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &wallet, nil
}

func (r *walletRepository) UpdateBalance(ctx context.Context, tx *sql.Tx,
	walletID uuid.UUID, newBalance decimal.Decimal) error {

	_, err := tx.ExecContext(ctx,
		`UPDATE wallets SET balance=$1, updated_at=NOW() WHERE id=$2`,
		newBalance, walletID,
	)

	return err
}
