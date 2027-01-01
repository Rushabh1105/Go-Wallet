package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"uuid"

	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	ledgerModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/model"
	ledgerRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/repository"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/model"
	transactionRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/repository"
	userRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	walletRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
)

type TransactionService interface {
	Transfer(ctx context.Context, senderUserID string, req model.TranferRequest) (*model.Transaction, error)
	GetHistory(ctx context.Context, userID string, params model.PaginationParams) ([]model.Transaction, *model.PaginationMeta, error)
}

type transactionService struct {
	db         *sql.DB
	txRepo     transactionRepository.TransactionRepository
	userRepo   userRepository.UserRepository
	walletRepo walletRepository.WalletRepository
	ledgerRepo ledgerRepository.LedgerRepository
}

func NewTransactionService(
	db *sql.DB,
	txRepo transactionRepository.TransactionRepository,
	userRepo userRepository.UserRepository,
	walletRepo walletRepository.WalletRepository,
	ledgerRepo ledgerRepository.LedgerRepository,
) TransactionService {
	return &transactionService{
		db:         db,
		txRepo:     txRepo,
		userRepo:   userRepo,
		walletRepo: walletRepo,
		ledgerRepo: ledgerRepo,
	}
}

func (service *transactionService) Transfer(ctx context.Context, senderUserID string, req model.TranferRequest) (*model.Transaction, error) {
	// check idempotency key(To avoid reprocessing of same request)
	existingTx, err := service.txRepo.GetByIdempotencyKey(ctx, req.IdempotencyKey)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, customError.ErrInternalServer
	}
	if existingTx != nil {
		return existingTx, nil
	}

	// Look for receiver email
	receiverUser, err := service.userRepo.FindByEmail(ctx, req.ReceiverEmail)
	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"RECEIVER_NOT_FOUND",
			"Receiver not found",
		)
	}

	// start db transaction
	tx, err := service.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, customError.ErrInternalServer
	}
	defer tx.Rollback()

	// look for  sender and receiver wallet
	senderWallet, err := service.walletRepo.GetByUserId(ctx, senderUserID)
	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"SENDER_WALLET_NOT_FOUND",
			"Sender wallet not found",
		)
	}

	receiverWallet, err := service.walletRepo.GetByUserId(ctx, receiverUser.ID)
	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"RECEIVER_WALLET_NOT_FOUND",
			"Receiver wallet not found",
		)
	}

	// check if sender & receiver cannot be the same.
	if senderWallet.ID == receiverWallet.ID {
		return nil, customError.NewAppError(
			http.StatusBadRequest,
			"INVALID_TRANSFER",
			"Cannot transfer to own account",
		)
	}

	// validate sender wallet is enough or not
	if senderWallet.Balance < req.Amount {
		return nil, customError.NewAppError(
			http.StatusBadRequest,
			"INSUFFICIENT_BALANCE",
			"Not sufficient amount to transfer",
		)
	}

	// reduce sender wallet & add receiver wallet with tx and  checking version
	newSenderBalance := senderWallet.Balance - req.Amount
	if err := service.walletRepo.UpdateBalanceTx(
		ctx,
		tx,
		senderWallet.ID,
		newSenderBalance,
		senderWallet.Version,
	); err != nil {
		// if failed because version mismatch, return special error, so client can retry
		return nil, customError.NewAppError(
			http.StatusConflict,
			"CONCURRENCY_CONFLICT",
			"Transaction is busy, Please retry the request",
		)
	}
	newReceiverBalance := receiverWallet.Balance + req.Amount
	if err := service.walletRepo.UpdateBalanceTx(
		ctx,
		tx,
		receiverWallet.ID,
		newReceiverBalance,
		receiverWallet.Version,
	); err != nil {
		return nil, customError.NewAppError(
			http.StatusConflict,
			"CONCURRENCY_CONFLICT",
			"Transaction is busy, Please retry the request",
		)
	}

	// create data transaction record
	transactionID := uuid.New().String()
	transaction := &model.Transaction{
		ID:               transactionID,
		SenderWalletID:   &senderWallet.ID,
		ReceiverWalletID: &receiverWallet.ID,
		Amount:           req.Amount,
		Description:      req.Description,
		IdempotencyKey:   req.IdempotencyKey,
		Status:           "success",
	}
	if err := service.txRepo.CreateTx(ctx, tx, transaction); err != nil {
		return nil, customError.ErrInternalServer
	}

	// create two ledger rows (debit for sender & credit for receiver)
	debitEntry := &ledgerModel.LedgerEntry{
		ID:            uuid.New().String(),
		WalletID:      senderWallet.ID,
		TransactionID: transactionID,
		EntryType:     "debit",
		Amount:        req.Amount,
	}
	if err := service.ledgerRepo.CreateTx(ctx, tx, debitEntry); err != nil {
		return nil, customError.ErrInternalServer
	}
	creditEntry := &ledgerModel.LedgerEntry{
		ID:            uuid.New().String(),
		WalletID:      receiverWallet.ID,
		TransactionID: transactionID,
		EntryType:     "credit",
		Amount:        req.Amount,
	}
	if err := service.ledgerRepo.CreateTx(ctx, tx, creditEntry); err != nil {
		return nil, customError.ErrInternalServer
	}

	// commit the db transaction
	if err := tx.Commit(); err != nil {
		return nil, customError.ErrInternalServer
	}

	return transaction, nil
}

func (service *transactionService) GetHistory(
	ctx context.Context, 
	userID string, 
	params model.PaginationParams,
) ([]model.Transaction, *model.PaginationMeta, error){
	wallet, err := service.walletRepo.GetByUserId(ctx, userID)
	if err != nil {
		return nil, nil, customError.NewAppError(
			http.StatusNotFound,
			"WALLET_NOT_FOUND",
			"Wallet not found for user",
		)
	}

	// max limit
	if params.Limit > 100 {
		params.Limit = 100
	}

	txs, total, err := service.txRepo.GetHistory(ctx, wallet.ID, params)
	if err != nil {
		return nil, nil, customError.ErrInternalServer
	}

	totalPages := int(total / int64(params.Limit))
	if total % int64(params.Limit) != 0 {
		totalPages++
	}

	meta := &model.PaginationMeta{
		Page: params.Page,
		Limit: params.Limit,
		Total: total,
		TotalPage: totalPages,
	}

	return txs, meta, nil
}