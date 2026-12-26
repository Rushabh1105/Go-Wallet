package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
)

type WalletRepository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, wallet *model.Wallet) error
	GetByUserId(ctx context.Context, userId string) (*model.Wallet, error)
}

type mySqlWalletRepository struct {
	db *sql.DB
}

func NewMySQLWalletRepository(db *sql.DB) WalletRepository {
	return &mySqlWalletRepository{db: db}
}

func (repo *mySqlWalletRepository) CreateTx(
	ctx context.Context,
	tx *sql.Tx,
	wallet *model.Wallet,
) error {
	query := "INSERT INTO wallets(id, user_id, balance, currency, status) VALUES (?, ?, ?, ?, ?)"

	_, err := tx.ExecContext(ctx, query, wallet.ID, wallet.UserID, wallet.Balance, wallet.Currency, wallet.Status)
	if err != nil {
		return err
	}
	return nil
}

func (repo *mySqlWalletRepository) GetByUserId(ctx context.Context, userId string) (*model.Wallet, error) {
	query := "SELECT id, user_id, balance, currency, status, version, created_at, updated_at FROM wallets WHERE user_id = ? AND deleted_at IS NULL LIMIT 1"

	var wallet model.Wallet
	err := repo.db.QueryRowContext(ctx, query, userId).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Balance,
		&wallet.Currency,
		&wallet.Status,
		&wallet.Version,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("Wallet not found")
		}
		return nil, err
	}

	return &wallet, nil
}
