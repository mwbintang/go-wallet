package wallet

import (
	"context"
	"database/sql"
	"errors"

	"go-wallet/internal/repositories"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Service struct {
	db              *sql.DB
	walletRepo      repositories.WalletRepository
	transactionRepo repositories.TransactionRepository
}

func NewService(
	db *sql.DB,
	walletRepo repositories.WalletRepository,
	transactionRepo repositories.TransactionRepository,
) *Service {
	return &Service{
		db:              db,
		walletRepo:      walletRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *Service) Withdraw(
	ctx context.Context,
	userID uuid.UUID,
	amount decimal.Decimal,
) (decimal.Decimal, error) {

	if amount.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, errors.New("Amount must be greater than zero")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return decimal.Zero, err
	}
	defer tx.Rollback()

	// Lock wallet row
	wallet, err := s.walletRepo.GetWalletForUpdate(ctx, tx, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return decimal.Zero, errors.New("Wallet not found")
		}
		return decimal.Zero, err
	}

	if wallet.Balance.LessThan(amount) {
		return decimal.Zero, errors.New("Insufficient balance")
	}

	newBalance := wallet.Balance.Sub(amount)

	// Update balance
	if err := s.walletRepo.UpdateBalance(ctx, tx, wallet.ID, newBalance); err != nil {
		return decimal.Zero, err
	}

	// Insert transaction record
	if err := s.transactionRepo.CreateTransaction(
		ctx,
		tx,
		wallet.ID,
		"withdraw",
		amount,
		wallet.Balance,
		newBalance,
	); err != nil {
		return decimal.Zero, err
	}

	if err := tx.Commit(); err != nil {
		return decimal.Zero, err
	}

	return newBalance, nil
}

func (s *Service) GetBalance(
	ctx context.Context,
	userID uuid.UUID,
) (decimal.Decimal, error) {

	// For read-only, no need transaction
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return decimal.Zero, err
	}
	defer tx.Rollback()

	wallet, err := s.walletRepo.GetWallet(ctx, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return decimal.Zero, errors.New("Wallet not found")
		}
		return decimal.Zero, err
	}

	return wallet.Balance, nil
}
