package repository

import (
	"context"
	"database/sql"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/model"
)

type TransactionRepository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, transaction *model.Transaction) error
	GetByIdempotencyKey(ctx context.Context, key string) (*model.Transaction, error)
}

type mysqlTransactionRepository struct {
	db *sql.DB
}

func NewMySQLTransactionRepository(db *sql.DB) TransactionRepository {
	return &mysqlTransactionRepository{db: db}

}


func (repo *mysqlTransactionRepository) CreateTx(ctx context.Context, tx *sql.Tx, transaction *model.Transaction) error {
	query := `INSERT INTO transactions (id, sender_wallet_id, receiver_wallet_id, amount, description, idempotency_key, status) VALUES (?, ?, ?, ?, ?, ?, ?) `

	_, err := tx.ExecContext(
		ctx, query,
	transaction.ID, transaction.SenderWalletID, transaction.ReceiverWalletID, transaction.Amount, transaction.Description, transaction.IdempotencyKey, transaction.Status )
	return err
}

func (repo *mysqlTransactionRepository) GetByIdempotencyKey(ctx context.Context, key string) (*model.Transaction, error) {
	query := `SELECT id, sender_wallet_id, receiver_wallet_id, amount, description, idempotency_key, status, created_at FROM transactions WHERE idempotency_key = ?`
	transaction := &model.Transaction{}
	var sender sql.NullString
	var description sql.NullString

	err := repo.db.QueryRowContext(ctx, query, key).Scan(
		&transaction.ID,
		&sender,
		&transaction.ReceiverWalletID,
		&transaction.Amount,
		&description,
		&transaction.IdempotencyKey,
		&transaction.Status,
		&transaction.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	if sender.Valid {
		transaction.SenderWalletID = &sender.String
	}
	if description.Valid {
		transaction.Description = description.String
	}

	return transaction, nil
}