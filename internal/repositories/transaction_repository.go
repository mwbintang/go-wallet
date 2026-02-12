package repositories

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionRepository interface {
	CreateTransaction(
		ctx context.Context,
		tx *sql.Tx,
		walletID uuid.UUID,
		txType string,
		amount, before, after decimal.Decimal,
	) error
}

type transactionRepository struct{}

func NewTransactionRepository() TransactionRepository {
	return &transactionRepository{}
}

func (r *transactionRepository) CreateTransaction(
	ctx context.Context,
	tx *sql.Tx,
	walletID uuid.UUID,
	txType string,
	amount, before, after decimal.Decimal,
) error {

	_, err := tx.ExecContext(ctx,
		`INSERT INTO transactions 
		(wallet_id, type, amount, balance_before, balance_after) 
		VALUES ($1,$2,$3,$4,$5)`,
		walletID, txType, amount, before, after,
	)

	return err
}
