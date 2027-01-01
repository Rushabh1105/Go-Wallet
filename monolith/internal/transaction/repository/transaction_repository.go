package repository

import (
	"context"
	"database/sql"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/model"
)

type TransactionRepository interface {
	CreateTx(ctx context.Context, tx *sql.Tx, transaction *model.Transaction) error
	GetByIdempotencyKey(ctx context.Context, key string) (*model.Transaction, error)
	GetHistory(ctx context.Context, walletID string, params model.PaginationParams) ([]model.Transaction, int64, error)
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

func (repo *mysqlTransactionRepository) GetHistory(
	ctx context.Context, 
	walletID string, 
	params model.PaginationParams,
) ([]model.Transaction, int64, error) {
	// counting total data for pagination meta
	countQuery := `SELECT COUNT(*) FROM transactions WHERE (sender_wallet_id = ? OR receiver_wallet_id = ?)`
	var total int64
	var err error

	if params.Status != "" {
		countQuery += " AND status = ?"
		err = repo.db.QueryRowContext(ctx, countQuery, walletID, walletID, params.Status).Scan(&total)
	} else {
		err = repo.db.QueryRowContext(ctx, countQuery, walletID, walletID).Scan(&total)
	}

	if err != nil {
		return nil, 0, err
	}

	// get paginated data, use sort and order
	// important, use whitelist for sort and order to prevent sql injection
	sortColumn := "created_at"
	if params.Sort == "amount" {
		sortColumn = "amount"
	}

	sortOrder := "DESC"
	if params.Order == "asc" {
		sortOrder = "ASC"
	}

	query := `SELECT id, sender_wallet_id, receiver_wallet_id, amount, description, idempotency_key, status, created_at
	FROM transactions WHERE (sender_wallet_id = ? OR receiver_wallet_id = ?)`

	var rows *sql.Rows
	if params.Status != "" {
		query += " AND status = ? ORDER BY " + sortColumn + " " + sortOrder + " LIMIT ? OFFSET ?"
		rows, err = repo.db.QueryContext(ctx, query, walletID, walletID, params.Status, params.Limit, params.Offset())
	} else {
		query += " ORDER BY " + sortColumn + " " + sortOrder + " LIMIT ? OFFSET ?"
		rows, err = repo.db.QueryContext(ctx, query, walletID, walletID, params.Limit, params.Offset())
	}

	if err != nil {
		return nil, 0, err
	}

	defer rows.Close()

	var txs []model.Transaction
	for rows.Next() {
		var tx model.Transaction
		var sender sql.NullString
		var description sql.NullString

		if err := rows.Scan(
			&tx.ID,
			&sender,
			&tx.ReceiverWalletID,
			&tx.Amount,
			&description,
			&tx.IdempotencyKey,
			&tx.Status,
			&tx.CreatedAt,
		); err != nil {
			return nil, 0, err
		}

		if sender.Valid {
			tx.SenderWalletID = &sender.String
		}
		if description.Valid {
			tx.Description = description.String
		}

		txs = append(txs, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return txs, total, nil
}